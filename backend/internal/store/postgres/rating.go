package postgres

import (
	"context"
	"slices"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/ravshann/predlozhka/backend/internal/domain"
)

func (s *Store) ViewerRating(ctx context.Context, channels []string, since *time.Time, lastStream bool, meTwitchID string, limit int) (domain.ViewerRating, error) {
	return s.viewerRatingBetween(ctx, channels, since, nil, lastStream, meTwitchID, limit)
}

func (s *Store) viewerRatingBetween(ctx context.Context, channels []string, since, until *time.Time, lastStream bool, meTwitchID string, limit int) (domain.ViewerRating, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return domain.ViewerRating{}, err
	}
	defer tx.Rollback(ctx)
	return calculateRating(ctx, tx, channels, since, until, lastStream, meTwitchID, limit)
}

type streamCount struct {
	buckets                    map[int64]bucketCount
	days                       []int32
	messages, counted, replies int
}
type bucketCount struct{ messages, replies uint8 }
type viewerCount struct {
	id, login, display, avatar, role             string
	last                                         time.Time
	messages, streams, buckets, counted, replies int
	days, weeks                                  map[int32]struct{}
}

type ratingStream struct {
	channel, id string
	start       time.Time
	week        int32
}

// One indexed scan per broadcast. Release the bucket map before starting
// the next one, instead of sorting the entire chat history on disk.
func addRatingStream(ctx context.Context, tx pgx.Tx, stream ratingStream, since, until *time.Time, viewers map[string]*viewerCount) error {
	rows, err := tx.Query(ctx, `SELECT user_id,login,display_name,avatar_url,role,sent_at,is_reply,
 sent_at::date - DATE '2000-01-03'
 FROM twitch_rating_messages
 WHERE channel_login=$1 AND stream_id=$2
 AND sent_at >= coalesce($3::timestamptz,'-infinity'::timestamptz)
 AND sent_at < coalesce($4::timestamptz,'infinity'::timestamptz)
 AND NOT is_command AND NOT is_duplicate AND (text_length>=2 OR is_emote_only)`, stream.channel, stream.id, since, until)
	if err != nil {
		return err
	}
	defer rows.Close()
	counts := make(map[string]*streamCount)
	for rows.Next() {
		var id, login, display, avatar, role string
		var sent time.Time
		var reply bool
		var day int32
		if err := rows.Scan(&id, &login, &display, &avatar, &role, &sent, &reply, &day); err != nil {
			return err
		}
		v := viewers[id]
		if v == nil {
			v = &viewerCount{id: id}
			viewers[id] = v
		}
		if sent.After(v.last) {
			v.login, v.display, v.avatar, v.role, v.last = login, display, avatar, role, sent
		}
		v.messages++
		entry := counts[id]
		if entry == nil {
			entry = &streamCount{buckets: make(map[int64]bucketCount)}
			counts[id] = entry
		}
		entry.messages++
		bucket := sent.Unix() / 300
		b := entry.buckets[bucket]
		if b.messages < 3 {
			entry.counted++
			b.messages++
		}
		if reply && b.replies < 3 {
			entry.replies++
			b.replies++
		}
		entry.buckets[bucket] = b
		if !slices.Contains(entry.days, day) {
			entry.days = append(entry.days, day)
		}
	}
	if err := rows.Err(); err != nil {
		return err
	}
	for id, c := range counts {
		if c.messages < 3 || len(c.buckets) < 2 {
			continue
		}
		v := viewers[id]
		v.streams++
		v.buckets += len(c.buckets)
		v.counted += c.counted
		v.replies += c.replies
		if v.days == nil {
			v.days = make(map[int32]struct{})
			v.weeks = make(map[int32]struct{})
		}
		for _, day := range c.days {
			v.days[day] = struct{}{}
			// The anchor is Monday in PostgreSQL's calendar, matching date_trunc('week').
			v.weeks[day/7] = struct{}{}
		}
	}
	return nil
}

func calculateRating(ctx context.Context, tx pgx.Tx, channels []string, since, until *time.Time, lastStream bool, meTwitchID string, limit int) (domain.ViewerRating, error) {
	if limit < 0 {
		limit = 100
	}
	result := domain.ViewerRating{GeneratedAt: time.Now().UTC(), Channel: "all", Items: []domain.ViewerRatingEntry{}, Collectors: []domain.ViewerRatingStatus{}}
	if len(channels) == 1 {
		result.Channel = channels[0]
	}
	streams, err := tx.Query(ctx, `WITH target_stream AS (
 SELECT channel_login,id FROM twitch_rating_streams WHERE channel_login=ANY($1) AND observed_live
 AND (ended_at IS NOT NULL OR started_at>now()-interval '48 hours')
 ORDER BY (ended_at IS NULL) DESC, coalesce(ended_at,started_at) DESC,started_at DESC LIMIT 1
 )
 SELECT channel_login,id,started_at,date_trunc('week',started_at)::date - DATE '2000-01-03'
 FROM twitch_rating_streams s
 WHERE channel_login=ANY($1) AND observed_live
 AND started_at>=coalesce($2::timestamptz,'-infinity'::timestamptz)
 AND started_at<coalesce($4::timestamptz,'infinity'::timestamptz)
 AND (NOT $3 OR (s.channel_login,s.id) IN (SELECT channel_login,id FROM target_stream))
 ORDER BY started_at`, channels, since, lastStream, until)
	if err != nil {
		return domain.ViewerRating{}, err
	}
	selected, err := pgx.CollectRows(streams, func(row pgx.CollectableRow) (ratingStream, error) {
		var s ratingStream
		err := row.Scan(&s.channel, &s.id, &s.start, &s.week)
		return s, err
	})
	if err != nil {
		return domain.ViewerRating{}, err
	}
	result.StreamCount = len(selected)
	if len(selected) > 0 {
		result.CollectionStartedAt = &selected[0].start
	}
	weeks := map[int32]struct{}{}
	viewers := make(map[string]*viewerCount)
	for _, s := range selected {
		weeks[s.week] = struct{}{}
		if err := addRatingStream(ctx, tx, s, since, until, viewers); err != nil {
			return domain.ViewerRating{}, err
		}
	}
	// Preserve numeric scoring, rounding and login collation in PostgreSQL.
	// Only one compact row per viewer reaches the final ranking query.
	_, err = tx.Exec(ctx, `CREATE TEMP TABLE rating_rollup (
 user_id text, login text, display_name text, avatar_url text, role text,
 messages int, counted_messages int, active_streams int, active_days int, active_weeks int,
 last_activity timestamptz,active_buckets int, replies int) ON COMMIT DROP`)
	if err != nil {
		return domain.ViewerRating{}, err
	}
	totals := make([]*viewerCount, 0, len(viewers))
	for _, v := range viewers {
		totals = append(totals, v)
	}
	_, err = tx.CopyFrom(ctx, pgx.Identifier{"rating_rollup"}, []string{"user_id", "login", "display_name", "avatar_url", "role", "messages", "counted_messages", "active_streams", "active_days", "active_weeks", "last_activity", "active_buckets", "replies"}, pgx.CopyFromSlice(len(totals), func(i int) ([]any, error) {
		v := totals[i]
		return []any{v.id, v.login, v.display, v.avatar, v.role, v.messages, v.counted, v.streams, len(v.days), len(v.weeks), v.last, v.buckets, v.replies}, nil
	}))
	if err != nil {
		return domain.ViewerRating{}, err
	}
	const ratingSQL = `
 WITH constants AS (SELECT $1::int::numeric AS streams,$2::int::numeric AS stream_weeks), scored AS (
			SELECT u.user_id, u.login, COALESCE(NULLIF(u.display_name, ''), u.login) AS display_name,
			       u.avatar_url, u.role, u.messages, u.counted_messages, u.active_streams, u.active_days, u.active_weeks,
			       u.last_activity,
			       CASE WHEN c.streams = 0 THEN 0 ELSE round(u.active_streams::numeric / c.streams * 100) END::int AS coverage,
			       round(least(100, greatest(0,
				 (CASE WHEN c.streams = 0 THEN 0 ELSE u.active_streams::numeric / c.streams * 100 END) * .30 +
				 (CASE WHEN u.active_streams = 0 THEN 0 ELSE sqrt(least(1, u.counted_messages::numeric / u.active_streams / 30)) * 100 END) * .30 +
				 (CASE WHEN u.active_streams = 0 THEN 0 ELSE least(1, u.active_buckets::numeric / u.active_streams / 8) * 100 END) * .20 +
				 (u.active_weeks::numeric / c.stream_weeks * 100) * .15 +
				 (CASE WHEN u.counted_messages = 0 THEN 0 ELSE least(1, u.replies::numeric / u.counted_messages / .2) * 100 END) * .05
			 )))::int AS score,
			 c.streams::int AS stream_count
			FROM rating_rollup u CROSS JOIN constants c
		), ranked AS (
			SELECT *, row_number() OVER (ORDER BY score DESC, active_streams DESC, counted_messages DESC, messages DESC, login)::int AS rank
			FROM scored
		)
		SELECT rank, user_id, login, display_name, avatar_url, role, score, messages, counted_messages, active_streams,
		       coverage, active_days, active_weeks, last_activity, stream_count
		FROM ranked ORDER BY rank
	`
	rows, err := tx.Query(ctx, ratingSQL, len(selected), max(1, len(weeks)))
	if err != nil {
		return domain.ViewerRating{}, err
	}
	defer rows.Close()
	for rows.Next() {
		var item domain.ViewerRatingEntry
		var streamCount int
		if err := rows.Scan(&item.Rank, &item.TwitchID, &item.Login, &item.DisplayName, &item.AvatarURL, &item.Role,
			&item.Score, &item.Messages, &item.CountedMessages, &item.ActiveStreams, &item.StreamCoverage, &item.ActiveDays,
			&item.ActiveWeeks, &item.LastActivity, &streamCount); err != nil {
			return domain.ViewerRating{}, err
		}
		if streamCount < 8 || result.CollectionStartedAt == nil || time.Since(*result.CollectionStartedAt) < 30*24*time.Hour {
			item.Confidence = "low"
		} else if streamCount < 15 || time.Since(*result.CollectionStartedAt) < 60*24*time.Hour {
			item.Confidence = "medium"
		} else {
			item.Confidence = "high"
		}
		result.ParticipantCount++
		if limit == 0 || item.Rank <= limit {
			result.Items = append(result.Items, item)
		}
		if meTwitchID != "" && item.TwitchID == meTwitchID {
			copy := item
			result.Me = &copy
		}
	}
	if err := rows.Err(); err != nil {
		return domain.ViewerRating{}, err
	}

	statusRows, err := tx.Query(ctx, `
		SELECT channel_login, collector_status, collector_user, last_event_at, last_error, updated_at
		FROM twitch_rating_state WHERE channel_login = ANY($1) ORDER BY channel_login`, channels)
	if err != nil {
		return domain.ViewerRating{}, err
	}
	defer statusRows.Close()
	for statusRows.Next() {
		var item domain.ViewerRatingStatus
		if err := statusRows.Scan(&item.Channel, &item.Status, &item.CollectorUser, &item.LastEventAt, &item.LastError, &item.UpdatedAt); err != nil {
			return domain.ViewerRating{}, err
		}
		result.Collectors = append(result.Collectors, item)
	}
	return result, statusRows.Err()
}
