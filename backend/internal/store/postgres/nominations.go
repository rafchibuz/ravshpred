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

// Search and validate selections against the complete snapshot, including ranks beyond 100.
const nomineeFields = `SELECT e.user_id,lower(e.payload->>'login'),
 COALESCE(NULLIF(p.avatar_url,''),NULLIF(e.payload->>'avatar_url',''),NULLIF(u.avatar_url,''),n.avatar,'')
 FROM twitch_rating_snapshot_entries e
 LEFT JOIN twitch_rating_profiles p ON p.user_id=e.user_id
 LEFT JOIN users u ON u.twitch_id=e.user_id AND u.deleted_at IS NULL
 LEFT JOIN recap_2026_profiles n ON n.twitch_id=e.user_id
 WHERE e.snapshot_key='all:2026' `

func (s *Store) FindChatters(ctx context.Context, prefix string) ([]domain.Nominee, error) {
	rows, err := s.pool.Query(ctx, nomineeFields+`
 AND lower(e.payload->>'login') COLLATE "C" >= $1 AND lower(e.payload->>'login') COLLATE "C" < $1||'{'
 ORDER BY lower(e.payload->>'login') COLLATE "C",e.user_id LIMIT 8`, prefix)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	list := []domain.Nominee{}
	for rows.Next() {
		var n domain.Nominee
		if err := rows.Scan(&n.ID, &n.Login, &n.Avatar); err != nil {
			return nil, err
		}
		list = append(list, n)
	}
	return list, rows.Err()
}

func (s *Store) Chatter(ctx context.Context, id string) (domain.Nominee, error) {
	var n domain.Nominee
	err := s.pool.QueryRow(ctx, nomineeFields+" AND e.user_id=$1", id).Scan(&n.ID, &n.Login, &n.Avatar)
	if errors.Is(err, pgx.ErrNoRows) {
		return n, nil
	}
	return n, err
}

func (s *Store) Nominate(ctx context.Context, voter, key string, n domain.Nominee, streamer bool) error {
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
 WHERE recap_2026_profiles.updated_at<=now()-interval '24 hours' OR recap_2026_profiles.login<>excluded.login
 OR (recap_2026_profiles.avatar='' AND excluded.avatar<>'')`, n.ID, n.Login, n.Avatar); err != nil {
		return err
	}
	if streamer {
		_, err = tx.Exec(ctx, `INSERT INTO recap_2026_choice(category,voter,candidate) VALUES($1,$2,$3)
 ON CONFLICT(category) DO UPDATE SET candidate=excluded.candidate,voter=excluded.voter`, key, voter, n.ID)
	} else {
		_, err = tx.Exec(ctx, `INSERT INTO recap_2026_votes(voter,category,candidate) VALUES($1,$2,$3)
 ON CONFLICT(voter,category) DO UPDATE SET candidate=excluded.candidate WHERE recap_2026_votes.candidate<>excluded.candidate`, voter, key, n.ID)
	}
	if err != nil {
		return err
	}
	return tx.Commit(ctx)
}

func (s *Store) MyNominations(ctx context.Context, voter string) (map[string]string, error) {
	rows, err := s.pool.Query(ctx, `SELECT category,login FROM recap_2026_votes JOIN recap_2026_profiles ON twitch_id=candidate WHERE voter=$1
 UNION ALL SELECT category,login FROM recap_2026_choice JOIN recap_2026_profiles ON twitch_id=candidate WHERE voter=$1`, voter)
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
 UNION ALL SELECT category,-1,p.twitch_id,p.login,p.avatar,0 FROM recap_2026_choice JOIN recap_2026_profiles p ON p.twitch_id=candidate
 ORDER BY 1,6 DESC,3`)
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
				if total < 0 {
					categories[i].Choice = &n
					break
				}
				categories[i].Total = total
				categories[i].Leaders = append(categories[i].Leaders, n)
			}
		}
	}
	return rows.Err()
}
