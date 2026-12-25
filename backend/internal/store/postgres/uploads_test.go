package postgres

import (
	"context"
	"errors"
	"github.com/ravshann/predlozhka/backend/internal/media"
	"github.com/ravshann/predlozhka/backend/internal/store"
	"testing"
	"time"
)

func TestImmediateUploadAndExpiry(t *testing.T) {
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
	g := media.Grant{ID: "0123456789abcdef0123456789abcdef", Created: time.Now().Unix(), Seconds: 100, Bytes: 1234}
	v, err := s.CreateSubmission(ctx, store.CreateSubmissionInput{ContentKind: "video", SourceType: "upload", SourceURL: "https://example.org/file", Title: "Test", CategoryID: category, AuthorID: author.ID, DailyLimit: 1, Upload: &g})
	if err != nil {
		t.Fatal(err)
	}
	if err = s.ReserveUpload(ctx, author.ID, 1); !errors.Is(err, store.ErrDailyLimit) {
		t.Fatal(err)
	}
	if items, _, err := s.ListFeed(ctx, store.FeedParams{}); err != nil || len(items) != 1 || v.ShareCode == "" {
		t.Fatal("file not published immediately", items, err)
	}
	// Simulate an existing upload from the previous release and repeat startup.
	if _, err = s.pool.Exec(ctx, "UPDATE submissions SET source_type='short_video' WHERE id=$1", v.ID); err != nil {
		t.Fatal(err)
	}
	for _, sql := range []string{submissionKindsSchema, ravshTOKSchema, uploadsSchema, submissionKindsSchema, uploadsSchema} {
		if _, err = s.pool.Exec(ctx, sql); err != nil {
			t.Fatal(err)
		}
	}
	var preview string
	if err = s.pool.QueryRow(ctx, "SELECT source_url FROM submissions WHERE id=$1", v.ID).Scan(&preview); err != nil || preview != "/api/uploads/preview/"+g.ID {
		t.Fatal("expected same-site preview after migration", preview, err)
	}
	var code string
	if err = s.pool.QueryRow(ctx, "SELECT share_code FROM ravshtok_media WHERE submission_id=$1", v.ID).Scan(&code); err != nil || len(code) != 8 {
		t.Fatal(code, err)
	}
	owner, err := s.UpsertTwitchUser(ctx, "201", "administrator", "Admin", "")
	if err != nil {
		t.Fatal(err)
	}
	if err = s.SetUploadBlock(ctx, owner.ID, author.ID, true); err != nil {
		t.Fatal(err)
	}
	if err = s.ReserveUpload(ctx, author.ID, 10); !errors.Is(err, store.ErrUploadBlocked) {
		t.Fatal(err)
	}
	history, err := s.UploadHistory(ctx, 0)
	if err != nil || len(history) != 1 || history[0].Code != code || !history[0].Blocked {
		t.Fatal(history, err)
	}
	if _, err = s.CreateSubmission(ctx, store.CreateSubmissionInput{ContentKind: "video", SourceType: "upload", SourceURL: "https://example.org/blocked", Title: "Blocked", CategoryID: category, AuthorID: author.ID, DailyLimit: 10, Upload: &g}); !errors.Is(err, store.ErrUploadBlocked) {
		t.Fatal("pre-issued ticket", err)
	}
	if err = s.SetUploadBlock(ctx, owner.ID, author.ID, false); err != nil {
		t.Fatal(err)
	}
	if err = s.ReserveUpload(ctx, author.ID, 10); err != nil {
		t.Fatal(err)
	}
	if ok, err := s.CanPreviewUpload(ctx, g.ID, "", false); err != nil || !ok {
		t.Fatal("guest preview", err)
	}
	if ok, err := s.CanPreviewUpload(ctx, g.ID, author.ID, false); err != nil || !ok {
		t.Fatal("author preview", err)
	}

	if item, err := s.SharedVideo(ctx, code); err != nil || item.ObjectID != g.ID {
		t.Fatal(item, err)
	}
	feed, err := s.ListRavshTOK(ctx, store.RavshTOKParams{Mode: "all", Platform: "all"})
	if err != nil || len(feed.Items) != 0 {
		t.Fatal(feed, err)
	}
	items, _, err := s.ListFeed(ctx, store.FeedParams{})
	if err != nil || len(items) != 1 || items[0].ShareCode != code || items[0].SourceType != "upload" {
		t.Fatal(items, err)
	}
	if _, err = s.CreateSubmission(ctx, store.CreateSubmissionInput{ContentKind: "video", SourceType: "short_video", SourceURL: "https://www.tiktok.com/@demo/video/123", Title: "TikTok", CategoryID: category, AuthorID: author.ID, DailyLimit: 1}); err != nil {
		t.Fatal("file consumed RavshTOK quota", err)
	}
	if _, err = s.pool.Exec(ctx, "UPDATE ravshtok_media SET expires_at=now() WHERE submission_id=$1", v.ID); err != nil {
		t.Fatal(err)
	}
	if _, err = s.SharedVideo(ctx, code); !errors.Is(err, store.ErrNotFound) {
		t.Fatal("expired is public", err)
	}
	if items, _, err = s.ListFeed(ctx, store.FeedParams{}); err != nil || len(items) != 0 {
		t.Fatal("expired video still in feed", items, err)
	}
}
