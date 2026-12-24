package postgres

import (
	"context"
	"errors"
	"github.com/ravshann/predlozhka/backend/internal/media"
	"github.com/ravshann/predlozhka/backend/internal/store"
	"testing"
	"time"
)

func TestUploadModerationAndExpiry(t *testing.T) {
	s := testDatabase(t)
	ctx := context.Background()
	if _, err := s.pool.Exec(ctx, uploadsSchema); err != nil {
		t.Fatal(err)
	}
	author, err := s.UpsertTwitchUser(ctx, "200", "tester", "Tester", "")
	if err != nil {
		t.Fatal(err)
	}
	var category string
	if err = s.pool.QueryRow(ctx, "SELECT id::text FROM categories WHERE slug='uncategorized'").Scan(&category); err != nil {
		t.Fatal(err)
	}
	if err = s.ReserveUpload(ctx, author.ID, 1); err != nil {
		t.Fatal(err)
	}
	g := media.Grant{ID: "test", Created: time.Now().Unix(), Seconds: 100, Bytes: 1234}
	v, err := s.CreateSubmission(ctx, store.CreateSubmissionInput{ContentKind: "video", SourceType: "short_video", SourceURL: "https://example.org/file", Title: "Test", CategoryID: category, AuthorID: author.ID, DailyLimit: 1, Upload: &g})
	if err != nil {
		t.Fatal(err)
	}
	if err = s.ReserveUpload(ctx, author.ID, 1); !errors.Is(err, store.ErrDailyLimit) {
		t.Fatal(err)
	}
	var code string
	if err = s.pool.QueryRow(ctx, "SELECT share_code FROM ravshtok_media WHERE submission_id=$1", v.ID).Scan(&code); err != nil || len(code) != 8 {
		t.Fatal(code, err)
	}
	if _, err = s.SharedVideo(ctx, code); !errors.Is(err, store.ErrNotFound) {
		t.Fatal("pending is public", err)
	}
	if ok, err := s.CanPreviewUpload(ctx, "test", "", false); err != nil || ok {
		t.Fatal("guest preview", err)
	}
	if ok, err := s.CanPreviewUpload(ctx, "test", author.ID, false); err != nil || !ok {
		t.Fatal("author preview", err)
	}
	if _, err = s.pool.Exec(ctx, "UPDATE submissions SET status='approved' WHERE id=$1", v.ID); err != nil {
		t.Fatal(err)
	}
	if item, err := s.SharedVideo(ctx, code); err != nil || item.ObjectID != "test" {
		t.Fatal(item, err)
	}
	feed, err := s.ListRavshTOK(ctx, store.RavshTOKParams{Mode: "all", Platform: "upload"})
	if err != nil || len(feed.Items) != 1 || feed.Items[0].ShareCode != code {
		t.Fatal(feed, err)
	}
	if _, err = s.pool.Exec(ctx, "UPDATE ravshtok_media SET expires_at=now() WHERE submission_id=$1", v.ID); err != nil {
		t.Fatal(err)
	}
	if _, err = s.SharedVideo(ctx, code); !errors.Is(err, store.ErrNotFound) {
		t.Fatal("expired is public", err)
	}
}
