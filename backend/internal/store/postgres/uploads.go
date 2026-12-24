package postgres

import (
	"context"
	_ "embed"
	"errors"
	"github.com/jackc/pgx/v5"
	"github.com/ravshann/predlozhka/backend/internal/domain"
	"github.com/ravshann/predlozhka/backend/internal/store"
)

//go:embed migrations/000022_uploads.sql
var uploadsSchema string

func (s *Store) ReserveUpload(ctx context.Context, user string, limit int) error {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	if _, err = tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtext($1))`, user); err != nil {
		return err
	}
	if _, err = tx.Exec(ctx, `DELETE FROM ravshtok_upload_tickets WHERE issued_at<now()-interval '24 hours'`); err != nil {
		return err
	}
	tag, err := tx.Exec(ctx, `INSERT INTO ravshtok_upload_tickets(author) SELECT $1::uuid
 WHERE (SELECT count(*) FROM ravshtok_upload_tickets WHERE author=$1::uuid)<$2
 AND (SELECT count(*) FROM submissions WHERE author_id=$1::uuid AND source_type<>'short_video'
 AND created_at>=now()-interval '24 hours' AND deleted_at IS NULL)<$3`, user, limit*2, limit)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return store.ErrDailyLimit
	}
	return tx.Commit(ctx)
}

func (s *Store) SharedVideo(ctx context.Context, code string) (domain.RavshTOKItem, error) {
	var item domain.RavshTOKItem
	var path string
	err := s.pool.QueryRow(ctx, `SELECT s.id::text,s.title,u.display_name,rm.platform,rm.media_path,rm.external_id
 FROM ravshtok_media rm JOIN submissions s ON s.id=rm.submission_id JOIN users u ON u.id=s.author_id
 WHERE rm.share_code=$1 AND s.status='approved' AND s.deleted_at IS NULL AND rm.status='ready'
 AND (rm.expires_at IS NULL OR rm.expires_at>now())`, code).Scan(&item.ID, &item.Title, &item.Author.Display, &item.Platform, &path, &item.ObjectID)
	if errors.Is(err, pgx.ErrNoRows) {
		return item, store.ErrNotFound
	}
	if item.Platform != "upload" {
		item.PlaybackURL = "/media/" + path
	}
	item.ShareCode = code
	return item, err
}

func (s *Store) CanPreviewUpload(ctx context.Context, id, viewer string, moderator bool) (bool, error) {
	var allowed bool
	err := s.pool.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM ravshtok_media rm JOIN submissions s ON s.id=rm.submission_id
 WHERE rm.external_id=$1 AND rm.platform='upload' AND s.deleted_at IS NULL AND rm.status='ready'
 AND rm.expires_at>now() AND ($2 OR s.author_id::text=$3 OR s.status='approved'))`, id, moderator, viewer).Scan(&allowed)
	return allowed, err
}
