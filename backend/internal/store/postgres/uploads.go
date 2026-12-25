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
	if err = checkUploadAccess(ctx, tx, user); err != nil {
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

func checkUploadAccess(ctx context.Context, tx pgx.Tx, user string) error {
	var blocked bool
	if err := tx.QueryRow(ctx, "SELECT EXISTS(SELECT 1 FROM upload_blocks WHERE author=$1::uuid)", user).Scan(&blocked); err != nil {
		return err
	}
	if blocked {
		return store.ErrUploadBlocked
	}
	return nil
}

func (s *Store) SetUploadBlock(ctx context.Context, owner, user string, blocked bool) error {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	if _, err = tx.Exec(ctx, "SELECT pg_advisory_xact_lock(hashtext($1))", user); err != nil {
		return err
	}
	var role domain.Role
	if err = tx.QueryRow(ctx, "SELECT role FROM users WHERE id::text=$1 AND deleted_at IS NULL", user).Scan(&role); errors.Is(err, pgx.ErrNoRows) {
		return store.ErrNotFound
	} else if err != nil {
		return err
	}
	if role == domain.RoleOwner || user == owner {
		return store.ErrConflict
	}
	action := "upload_unblock"
	if blocked {
		action = "upload_block"
		_, err = tx.Exec(ctx, "INSERT INTO upload_blocks(author) VALUES($1) ON CONFLICT DO NOTHING", user)
	} else {
		_, err = tx.Exec(ctx, "DELETE FROM upload_blocks WHERE author=$1", user)
	}
	if err != nil {
		return err
	}
	if _, err = tx.Exec(ctx, "INSERT INTO audit_log(actor_id,action,target_type,target_id) VALUES($1,$2,'user',$3)", owner, action, user); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

func (s *Store) UploadHistory(ctx context.Context, offset int) ([]domain.UploadRecord, error) {
	rows, err := s.pool.Query(ctx, `SELECT s.id::text,s.author_id::text,COALESCE(NULLIF(u.twitch_login,''),u.display_name),
 s.title,s.created_at,rm.size_bytes,s.duration_seconds,b.author IS NOT NULL,u.role='owner',
 CASE WHEN s.deleted_at IS NOT NULL OR s.status<>'approved' OR rm.status<>'ready' OR rm.expires_at<=now() THEN '' ELSE rm.share_code END
 FROM submissions s JOIN ravshtok_media rm ON rm.submission_id=s.id JOIN users u ON u.id=s.author_id
 LEFT JOIN upload_blocks b ON b.author=s.author_id WHERE s.source_type='upload'
 ORDER BY s.created_at DESC,s.id DESC LIMIT 31 OFFSET $1`, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	list := []domain.UploadRecord{}
	for rows.Next() {
		var rec domain.UploadRecord
		if err := rows.Scan(&rec.ID, &rec.Author, &rec.Login, &rec.Title, &rec.Created, &rec.Bytes, &rec.Seconds, &rec.Blocked, &rec.Owner, &rec.Code); err != nil {
			return nil, err
		}
		list = append(list, rec)
	}
	return list, rows.Err()
}
