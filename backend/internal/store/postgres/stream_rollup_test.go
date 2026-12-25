package postgres

import (
	"context"
	"testing"
	"time"

	"github.com/ravshann/predlozhka/backend/internal/domain"
)

func TestRatingRefreshLockAndCalendar(t *testing.T) {
	s := testDatabase(t)
	ctx := context.Background()
	lock, err := s.pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer lock.Rollback(ctx)
	if _, err = lock.Exec(ctx, "SELECT pg_advisory_xact_lock(913572)"); err != nil {
		t.Fatal(err)
	}
	if err = s.refreshRatingSnapshot(ctx, "all", "2026"); err != errSnapshotBusy {
		t.Fatalf("expected busy, got %v", err)
	}
	if err = lock.Rollback(ctx); err != nil {
		t.Fatal(err)
	}
	_, err = s.pool.Exec(ctx, `INSERT INTO twitch_rating_streams(id,channel_login,started_at,observed_live) VALUES
 ('first','ravshann','2026-03-01 22:00:00+00',true),('second','ravshanbtw','2026-03-02 12:00:00+00',true);
 INSERT INTO twitch_rating_messages(id,channel_login,user_id,login,sent_at,stream_id,text_length,is_reply,is_command)
 SELECT n::text,'ravshann','1','before','2026-03-01 23:56:01+00'::timestamptz+n*interval '1 minute','first',5,true,false FROM generate_series(1,5)n;
 INSERT INTO twitch_rating_messages(id,channel_login,user_id,login,sent_at,stream_id,text_length,is_reply,is_command)
 SELECT 'b'||n,'ravshanbtw','1','after','2026-03-02 12:01:00+00'::timestamptz+n*interval '6 minutes','second',10,false,n=4 FROM generate_series(1,4)n;`)
	if err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 2; i++ {
		if err = s.refreshRatingSnapshot(ctx, "all", "2026"); err != nil {
			t.Fatal(err)
		}
		rating, err := s.ReadRatingSnapshot(ctx, "all", "2026", "1")
		if err != nil || rating.Preparing || rating.StreamCount != 2 || rating.Me == nil {
			t.Fatal(rating, err)
		}
		v := rating.Me
		if v.Login != "after" || v.Messages != 8 || v.ActiveStreams != 2 || v.CountedMessages != 8 || v.StreamCoverage != 100 || v.LastActivity == nil || !v.LastActivity.Equal(time.Date(2026, 3, 2, 12, 19, 0, 0, time.UTC)) {
			t.Fatal(v)
		}
	}
	picked, err := s.FindChatters(ctx, "aft", "viewer")
	if err != nil || len(picked) != 1 || picked[0].ID != "1" {
		t.Fatal(picked, err)
	}
}

func TestFiveMinuteCapsKeepReplyAndMessageCountsSeparate(t *testing.T) {
	s := testDatabase(t)
	ctx := context.Background()
	start, _ := domain.RecapWindow()
	_, err := s.pool.Exec(ctx, `INSERT INTO twitch_rating_streams(id,channel_login,started_at) VALUES ('x','ravshann',$1)`, start)
	if err != nil {
		t.Fatal(err)
	}
	_, err = s.pool.Exec(ctx, `INSERT INTO twitch_rating_messages(id,channel_login,user_id,login,sent_at,stream_id,text_length,is_reply)
 SELECT n::text,'ravshann','123','viewer',$1::timestamptz+n*interval '1 second','x',3,n>3 FROM generate_series(1,8)n`, start)
	if err != nil {
		t.Fatal(err)
	}
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback(ctx)
	viewers := map[string]*viewerCount{}
	if err := addRatingStream(ctx, tx, ratingStream{channel: "ravshann", id: "x"}, nil, nil, viewers); err != nil {
		t.Fatal(err)
	}
	if viewers["123"].messages != 8 || viewers["123"].streams != 0 {
		t.Fatal(viewers)
	}
	if _, err = tx.Exec(ctx, `INSERT INTO twitch_rating_messages(id,channel_login,user_id,login,sent_at,stream_id,text_length) VALUES('9','ravshann','123','viewer',$1,'x',5)`, start.Add(5*time.Minute)); err != nil {
		t.Fatal(err)
	}
	viewers = map[string]*viewerCount{}
	if err := addRatingStream(ctx, tx, ratingStream{channel: "ravshann", id: "x"}, nil, nil, viewers); err != nil {
		t.Fatal(err)
	}
	if v := viewers["123"]; v.buckets != 2 || v.replies != 3 || v.counted != 4 || v.streams != 1 {
		t.Fatal(v)
	}
}
