package postgres

import (
	"context"
	_ "embed"
	"errors"
	"github.com/jackc/pgx/v5"
	"github.com/ravshann/predlozhka/backend/internal/domain"
	"github.com/ravshann/predlozhka/backend/internal/store"
)

//go:embed migrations/000021_nominations.sql
var nominationsSchema string

// Search and validate selections against the complete snapshot, including ranks beyond 100.
// During the first annual build, use only viewers with confirmed activity
// inside the recap window. Autocomplete and voting must agree on eligibility.
const nomineeFields = `WITH candidates AS (
 SELECT user_id,payload FROM twitch_rating_snapshot_entries WHERE snapshot_key='all:2026'
 UNION ALL
 SELECT user_id,payload FROM twitch_rating_snapshot_entries
 WHERE snapshot_key='all:all'
 AND NOT EXISTS (SELECT 1 FROM twitch_rating_snapshot_entries WHERE snapshot_key='all:2026')
 AND (payload->>'last_activity')::timestamptz >= $2
 AND (payload->>'last_activity')::timestamptz < $3
)
 SELECT e.user_id,lower(e.payload->>'login'),
 COALESCE(NULLIF(p.avatar_url,''),NULLIF(e.payload->>'avatar_url',''),NULLIF(u.avatar_url,''),n.avatar,'')
 FROM candidates e
 LEFT JOIN twitch_rating_profiles p ON p.user_id=e.user_id
 LEFT JOIN users u ON u.twitch_id=e.user_id AND u.deleted_at IS NULL
 LEFT JOIN recap_2026_profiles n ON n.twitch_id=e.user_id
 WHERE true `

func (s *Store) FindChatters(ctx context.Context, prefix, category string) ([]domain.Nominee, error) {
	start, end := domain.RecapWindow()
	rows, err := s.pool.Query(ctx, nomineeFields+`
 AND lower(e.payload->>'login') <> ALL($4::text[])
 AND lower(e.payload->>'login') COLLATE "C" >= $1 AND lower(e.payload->>'login') COLLATE "C" < $1||'{'
 ORDER BY lower(e.payload->>'login') COLLATE "C",e.user_id LIMIT 8`, prefix, start, end, domain.ExcludedViewers(category))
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
	start, end := domain.RecapWindow()
	err := s.pool.QueryRow(ctx, nomineeFields+" AND e.user_id=$1", id, start, end).Scan(&n.ID, &n.Login, &n.Avatar)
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
	if key == "car" {
		n.ID, err = recordCar(ctx, tx, voter, n)
		if err != nil {
			return err
		}
	} else if _, err = tx.Exec(ctx, `INSERT INTO recap_2026_profiles(twitch_id,login,avatar,url,channel) VALUES($1,$2,$3,$4,$5)
 ON CONFLICT(twitch_id) DO UPDATE SET login=excluded.login,avatar=excluded.avatar,updated_at=now()
 WHERE recap_2026_profiles.updated_at<=now()-interval '24 hours' OR recap_2026_profiles.login<>excluded.login
 OR (recap_2026_profiles.avatar='' AND excluded.avatar<>'')`, n.ID, n.Login, n.Avatar, n.URL, n.Channel); err != nil {
		return err
	}
	var hidden bool
	if err = tx.QueryRow(ctx, `SELECT EXISTS(SELECT FROM recap_2026_moderation WHERE category=$1 AND candidate=$2 AND hidden)`, key, n.ID).Scan(&hidden); err != nil {
		return err
	}
	if hidden {
		return store.ErrConflict
	}
	other := "recap_2026_choice"
	if streamer {
		other = "recap_2026_votes"
	}
	if _, err = tx.Exec(ctx, "DELETE FROM "+other+" WHERE category=$1 AND voter=$2", key, voter); err != nil {
		return err
	}
	if streamer {
		_, err = tx.Exec(ctx, `INSERT INTO recap_2026_choice(category,voter,candidate) VALUES($1,$2,$3)
 ON CONFLICT(category,voter) DO UPDATE SET candidate=excluded.candidate`, key, voter, n.ID)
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
	rows, err := s.pool.Query(ctx, `SELECT category,candidate FROM recap_2026_votes WHERE voter=$1
 UNION ALL SELECT category,candidate FROM recap_2026_choice WHERE voter=$1`, voter)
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
	return s.nominationRows(ctx, categories, 0, 4)
}

func (s *Store) NominationPage(ctx context.Context, key string, offset int) (domain.Nomination, error) {
	page := []domain.Nomination{{Key: key}}
	err := s.nominationRows(ctx, page, offset, 20)
	return page[0], err
}

func (s *Store) nominationRows(ctx context.Context, categories []domain.Nomination, offset, limit int) error {
	keys := make([]string, len(categories))
	index := map[string]*domain.Nomination{}
	for i := range categories {
		keys[i] = categories[i].Key
		index[keys[i]] = &categories[i]
		categories[i].Leaders = []domain.Nominee{}
	}
	rows, err := s.pool.Query(ctx, `WITH excluded AS (
 SELECT k.category,twitch_id FROM recap_2026_profiles CROSS JOIN unnest($1::text[]) k(category)
 WHERE twitch_id NOT LIKE '%:%' AND lower(login)=ANY($5::text[])
 AND (k.category='fail' OR lower(login)=ANY($6::text[]))
 UNION SELECT category,candidate FROM recap_2026_moderation WHERE hidden
 )
 SELECT k.category,coalesce(t.total,0)-coalesce((
   SELECT sum(x.votes) FROM recap_2026_counts x JOIN excluded e ON e.twitch_id=x.candidate
   WHERE x.category=k.category AND e.category=k.category
 ),0),p.twitch_id,coalesce(nullif(m.label,''),p.login),p.avatar,p.url,p.channel,c.votes,
 CASE WHEN k.category='car' THEN (SELECT count(*) FROM recap_2026_cars WHERE merged_into IS NOT NULL) ELSE 0 END,
 (SELECT json_agg(json_build_object('login',u.twitch_login,'avatar',u.avatar_url) ORDER BY u.twitch_login)
    FROM recap_2026_choice b JOIN users u ON u.id=b.voter
    WHERE b.category=k.category AND b.candidate=c.candidate)
 FROM unnest($1::text[]) k(category)
 LEFT JOIN recap_2026_totals t ON t.category=k.category
 CROSS JOIN LATERAL (
   (SELECT candidate,votes FROM recap_2026_counts WHERE category=k.category AND votes>0
     AND candidate NOT IN (SELECT twitch_id FROM excluded WHERE excluded.category=k.category)
     ORDER BY votes DESC,candidate LIMIT $2)
   UNION ALL
   (SELECT DISTINCT candidate,0 FROM recap_2026_choice b WHERE category=k.category
    AND candidate NOT IN (SELECT twitch_id FROM excluded WHERE excluded.category=k.category) AND NOT EXISTS
    (SELECT 1 FROM recap_2026_counts x WHERE x.category=b.category AND x.candidate=b.candidate AND votes>0))
   ORDER BY votes DESC,candidate LIMIT $3 OFFSET $4
 ) c JOIN recap_2026_profiles p ON p.twitch_id=c.candidate
 LEFT JOIN recap_2026_moderation m ON m.category=k.category AND m.candidate=c.candidate
 ORDER BY k.category,c.votes DESC,c.candidate`, keys, offset+limit+1, limit+1, offset, domain.ExcludedViewers("fail"), domain.ExcludedViewers(""))
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var key string
		var total, merges int
		var n domain.Nominee
		if err := rows.Scan(&key, &total, &n.ID, &n.Login, &n.Avatar, &n.URL, &n.Channel, &n.Votes, &merges, &n.Streamers); err != nil {
			return err
		}
		c := index[key]
		c.Total = total
		c.Merges = merges
		if len(c.Leaders) < limit {
			c.Leaders = append(c.Leaders, n)
		} else {
			c.More = true
		}
	}
	return rows.Err()
}

func (s *Store) NominationProfile(ctx context.Context, id string) (domain.Nominee, error) {
	var n domain.Nominee
	err := s.pool.QueryRow(ctx, `SELECT twitch_id,login,avatar,url,channel FROM recap_2026_profiles WHERE twitch_id=$1`, id).Scan(&n.ID, &n.Login, &n.Avatar, &n.URL, &n.Channel)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Nominee{}, nil
	}
	return n, err
}

func (s *Store) StreamerSuggestions(ctx context.Context, prefix string) ([]string, error) {
	rows, err := s.pool.Query(ctx, `SELECT login FROM recap_2026_profiles WHERE twitch_id LIKE 'streamer:%'
 AND starts_with(login,$1) ORDER BY login LIMIT 24`, prefix)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return pgx.CollectRows(rows, pgx.RowTo[string])
}
