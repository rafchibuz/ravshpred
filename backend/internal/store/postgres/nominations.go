package postgres

import (
	"context"
	_ "embed"
	"errors"
	"github.com/jackc/pgx/v5"
	"github.com/ravshann/predlozhka/backend/internal/domain"
)

//go:embed migrations/000021_nominations.sql
var nominationsSchema string

func (s *Store) CachedNominee(ctx context.Context, login string) (domain.Nominee, error) {
	var n domain.Nominee
	err := s.pool.QueryRow(ctx, `SELECT twitch_id,login,avatar FROM recap_2026_profiles
 WHERE login=$1 AND updated_at>now()-interval '24 hours' ORDER BY updated_at DESC LIMIT 1`, login).Scan(&n.ID, &n.Login, &n.Avatar)
	if errors.Is(err, pgx.ErrNoRows) {
		return n, nil
	}
	return n, err
}

func (s *Store) Nominate(ctx context.Context, voter, key string, n domain.Nominee) error {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	// Serialize changes in one category, including swaps of two candidates.
	if _, err = tx.Exec(ctx, `SELECT pg_advisory_xact_lock(2026,hashtext($1))`, key); err != nil {
		return err
	}
	if _, err = tx.Exec(ctx, `INSERT INTO recap_2026_profiles(twitch_id,login,avatar) VALUES($1,$2,$3)
 ON CONFLICT(twitch_id) DO UPDATE SET login=excluded.login,avatar=excluded.avatar,updated_at=now()
 WHERE recap_2026_profiles.updated_at<=now()-interval '24 hours' OR recap_2026_profiles.login<>excluded.login`, n.ID, n.Login, n.Avatar); err != nil {
		return err
	}
	_, err = tx.Exec(ctx, `INSERT INTO recap_2026_votes(voter,category,candidate) VALUES($1,$2,$3)
 ON CONFLICT(voter,category) DO UPDATE SET candidate=excluded.candidate WHERE recap_2026_votes.candidate<>excluded.candidate`, voter, key, n.ID)
	if err != nil {
		return err
	}
	return tx.Commit(ctx)
}

func (s *Store) MyNominations(ctx context.Context, voter string) (map[string]string, error) {
	rows, err := s.pool.Query(ctx, `SELECT category,login FROM recap_2026_votes JOIN recap_2026_profiles ON twitch_id=candidate WHERE voter=$1`, voter)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	mine := map[string]string{}
	for rows.Next() {
		var key, login string
		if err := rows.Scan(&key, &login); err != nil {
			return nil, err
		}
		mine[key] = login
	}
	return mine, rows.Err()
}

func (s *Store) NominationLeaders(ctx context.Context, categories []domain.Nomination) error {
	rows, err := s.pool.Query(ctx, `SELECT t.category,t.total,p.twitch_id,p.login,p.avatar,c.votes FROM recap_2026_totals t
 CROSS JOIN LATERAL (SELECT candidate,votes FROM recap_2026_counts WHERE category=t.category AND votes>0
 ORDER BY votes DESC,candidate LIMIT 4) c JOIN recap_2026_profiles p ON p.twitch_id=c.candidate
 ORDER BY t.category,c.votes DESC,c.candidate`)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var key string
		var total int
		var n domain.Nominee
		if err := rows.Scan(&key, &total, &n.ID, &n.Login, &n.Avatar, &n.Votes); err != nil {
			return err
		}
		for i := range categories {
			if categories[i].Key == key {
				categories[i].Total = total
				categories[i].Leaders = append(categories[i].Leaders, n)
			}
		}
	}
	return rows.Err()
}
