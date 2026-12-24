package postgres

import (
	"context"
	"testing"
	"time"

	"github.com/ravshann/predlozhka/backend/internal/domain"
)

func TestRecapRefresh(t *testing.T) {
	start, end := domain.RecapWindow()
	for _, tc := range []struct {
		at, now time.Time
		want    bool
	}{
		{time.Time{}, start, true},
		{start, start.Add(23 * time.Hour), false},
		{start.Add(23 * time.Hour), start.Add(24 * time.Hour), true},
		{end.Add(-time.Hour), end, true},
		{end, end.AddDate(0, 1, 0), false},
	} {
		if recapDue(tc.at, tc.now) != tc.want {
			t.Errorf("%v at %v", tc.at, tc.now)
		}
	}
}

func TestRecapExcludesOtherYears(t *testing.T) {
	s := testDatabase(t)
	ctx := context.Background()
	start, end := domain.RecapWindow()
	_, err := s.pool.Exec(ctx, `INSERT INTO twitch_rating_streams(id,channel_login,started_at,observed_live) VALUES
 ('old','ravshann',$1,true),('this','ravshann',$2,true),('new','ravshann',$3,true)`, start.Add(-time.Hour), start, end)
	if err != nil {
		t.Fatal(err)
	}
	_, err = s.pool.Exec(ctx, `INSERT INTO twitch_rating_messages(id,channel_login,user_id,login,display_name,sent_at,stream_id,text_length) VALUES
 ('1','ravshann','1','viewer','Viewer',$1,'this',10),('2','ravshann','1','viewer','Viewer',$2,'this',10)`, start, end)
	if err != nil {
		t.Fatal(err)
	}
	got, err := s.viewerRatingBetween(ctx, []string{"ravshann"}, &start, &end, false, "", 0)
	if err != nil || got.StreamCount != 1 || len(got.Items) != 1 || got.Items[0].Messages != 1 {
		t.Fatal(got, err)
	}
}
