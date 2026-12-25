package postgres

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/ravshann/predlozhka/backend/internal/domain"
	"github.com/ravshann/predlozhka/backend/internal/store"
)

const ballotCandidates = `
 SELECT candidate FROM recap_2026_counts WHERE category=$1 AND votes>0
 UNION SELECT candidate FROM recap_2026_choice WHERE category=$1
 UNION SELECT candidate FROM recap_2026_moderation WHERE category=$1 AND hidden`

func (s *Store) ManagedNominees(ctx context.Context, key, search string, offset int) ([]domain.ManagedNominee, error) {
	rows, err := s.pool.Query(ctx, `WITH candidates AS (`+ballotCandidates+`)
 SELECT c.candidate,p.login,coalesce(m.label,''),coalesce(m.hidden,false),coalesce(t.votes,0)
 FROM candidates c JOIN recap_2026_profiles p ON p.twitch_id=c.candidate
 LEFT JOIN recap_2026_moderation m ON m.category=$1 AND m.candidate=c.candidate
 LEFT JOIN recap_2026_counts t ON t.category=$1 AND t.candidate=c.candidate
 WHERE strpos(lower(p.login),lower($2))>0 OR strpos(lower(m.label),lower($2))>0
 ORDER BY coalesce(t.votes,0) DESC,c.candidate LIMIT 21 OFFSET $3`, key, search, offset)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[domain.ManagedNominee])
}

func (s *Store) ModerateNominee(ctx context.Context, key, id, label string, hidden bool) error {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	if _, err = tx.Exec(ctx, `SELECT pg_advisory_xact_lock(2026,hashtext($1))`, key); err != nil {
		return err
	}
	tag, err := tx.Exec(ctx, `WITH candidates AS (`+ballotCandidates+`)
 INSERT INTO recap_2026_moderation(category,candidate,label,hidden)
 SELECT $1,candidate,$3,$4 FROM candidates WHERE candidate=$2
 ON CONFLICT(category,candidate) DO UPDATE SET label=excluded.label,hidden=excluded.hidden`, key, id, label, hidden)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return store.ErrConflict
	}
	return tx.Commit(ctx)
}
