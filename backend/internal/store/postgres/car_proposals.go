package postgres

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/ravshann/predlozhka/backend/internal/domain"
	"github.com/ravshann/predlozhka/backend/internal/store"
)

// Called under the same category lock as merges. Keep the original spelling and
// resolve both old ballot IDs and resubmitted aliases to the surviving car.
func recordCar(ctx context.Context, tx pgx.Tx, voter string, n domain.Nominee) (string, error) {
	var id string
	err := tx.QueryRow(ctx, `SELECT coalesce(c.merged_into,c.candidate)
 FROM recap_2026_profiles p JOIN recap_2026_cars c ON p.twitch_id=c.candidate
 WHERE p.twitch_id LIKE 'car:%' AND (p.twitch_id=$1 OR lower(p.login)=lower($2))
 ORDER BY (p.twitch_id=$1) DESC, c.candidate LIMIT 1`, n.ID, n.Login).Scan(&id)
	if err == nil {
		return id, nil
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return "", err
	}
	if _, err = tx.Exec(ctx, `INSERT INTO recap_2026_profiles(twitch_id,login,avatar) VALUES($1,$2,'')`, n.ID, n.Login); err != nil {
		return "", err
	}
	_, err = tx.Exec(ctx, `INSERT INTO recap_2026_cars(candidate,submitted_by) VALUES($1,$2)`, n.ID, voter)
	return n.ID, err
}

func (s *Store) CarProposals(ctx context.Context, search string, offset int) ([]domain.CarProposal, error) {
	rows, err := s.pool.Query(ctx, `SELECT c.candidate,p.login,coalesce(u.twitch_login,''),coalesce(t.votes,0),
 (SELECT count(*) FROM recap_2026_choice WHERE category='car' AND candidate=c.candidate)
 FROM recap_2026_cars c JOIN recap_2026_profiles p ON p.twitch_id=c.candidate
 LEFT JOIN users u ON u.id=c.submitted_by AND u.deleted_at IS NULL
 LEFT JOIN recap_2026_counts t ON t.candidate=c.candidate AND t.category='car'
 WHERE c.merged_into IS NULL AND (strpos(lower(p.login),lower($1))>0 OR strpos(lower(u.twitch_login),lower($1))>0)
 ORDER BY lower(p.login),c.candidate LIMIT 31 OFFSET $2`, search, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return pgx.CollectRows(rows, pgx.RowToStructByPos[domain.CarProposal])
}

func (s *Store) MergeCars(ctx context.Context, owner, from, keep string) error {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	if _, err = tx.Exec(ctx, `SELECT pg_advisory_xact_lock(2026,hashtext('car'))`); err != nil {
		return err
	}
	var count int
	if err = tx.QueryRow(ctx, `SELECT count(*) FROM recap_2026_cars WHERE candidate IN ($1,$2) AND merged_into IS NULL`, from, keep).Scan(&count); err != nil {
		return err
	}
	if count != 2 {
		return store.ErrConflict
	}
	// The existing tally trigger moves each vote without changing the total.
	for _, q := range []string{
		`UPDATE recap_2026_votes SET candidate=$2 WHERE category='car' AND candidate=$1`,
		`UPDATE recap_2026_choice SET candidate=$2 WHERE category='car' AND candidate=$1`,
		`UPDATE recap_2026_cars SET merged_into=$2 WHERE merged_into=$1`,
	} {
		if _, err = tx.Exec(ctx, q, from, keep); err != nil {
			return err
		}
	}
	if _, err = tx.Exec(ctx, `UPDATE recap_2026_cars SET merged_into=$2,merged_by=$3,merged_at=now() WHERE candidate=$1`, from, keep, owner); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

func (s *Store) CarSuggestions(ctx context.Context, query string) ([]string, error) {
	rows, err := s.pool.Query(ctx, `SELECT p.login FROM recap_2026_cars c
 JOIN recap_2026_profiles p ON p.twitch_id=c.candidate
 LEFT JOIN recap_2026_counts t ON t.candidate=c.candidate AND t.category='car'
 WHERE c.merged_into IS NULL AND NOT EXISTS (SELECT FROM recap_2026_moderation WHERE category='car' AND candidate=c.candidate AND hidden) AND strpos(lower(p.login),lower($1))>0
 ORDER BY coalesce(t.votes,0) DESC,p.login LIMIT 8`, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return pgx.CollectRows(rows, pgx.RowTo[string])
}
