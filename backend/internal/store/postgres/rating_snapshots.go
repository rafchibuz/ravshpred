package postgres

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"sort"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/ravshann/predlozhka/backend/internal/domain"
)

// ReadRatingSnapshot never calculates scores or reads the message history.
// Both top-100 and the viewer's own place come from one atomic publication.
func (s *Store) ReadRatingSnapshot(ctx context.Context, channel, period, userID string) (domain.ViewerRating, error) {
	result := domain.ViewerRating{Channel: channel, Period: period, Items: []domain.ViewerRatingEntry{}, Collectors: []domain.ViewerRatingStatus{}}
	var payload, personal, collectors []byte
	err := s.pool.QueryRow(ctx, `SELECT s.payload,e.payload,
		(SELECT COALESCE(jsonb_agg(jsonb_build_object('channel',channel_login,'status',collector_status,
		'collector_user',collector_user,'last_event_at',last_event_at,'last_error',last_error,'updated_at',updated_at)), '[]'::jsonb)
		FROM twitch_rating_state WHERE $3='all' OR channel_login=$3)
		FROM twitch_rating_snapshots s
		LEFT JOIN twitch_rating_snapshot_entries e ON e.snapshot_key=s.key AND e.user_id=$2
		WHERE s.key=$1`, channel+":"+period, userID, channel).Scan(&payload, &personal, &collectors)
	if errors.Is(err, pgx.ErrNoRows) {
		result.Preparing = true
		return result, nil
	}
	if err != nil {
		return result, err
	}
	if err = json.Unmarshal(payload, &result); err != nil {
		return result, err
	}
	if err = json.Unmarshal(collectors, &result.Collectors); err != nil {
		return result, err
	}
	if len(personal) > 0 {
		var me domain.ViewerRatingEntry
		if err = json.Unmarshal(personal, &me); err != nil {
			return result, err
		}
		result.Me = &me
	}
	// Snapshot payloads remain compact and immutable. Merge profile images from
	// the small, separately hydrated top-100 profile cache at read time.
	ids := make([]string, 0, len(result.Items)+1)
	for _, item := range result.Items {
		ids = append(ids, item.TwitchID)
	}
	if result.Me != nil {
		ids = append(ids, result.Me.TwitchID)
	}
	avatars, err := s.ratingAvatarURLs(ctx, ids)
	if err != nil {
		return result, err
	}
	for index := range result.Items {
		if result.Items[index].AvatarURL == "" {
			result.Items[index].AvatarURL = avatars[result.Items[index].TwitchID]
		}
	}
	if result.Me != nil && result.Me.AvatarURL == "" {
		result.Me.AvatarURL = avatars[result.Me.TwitchID]
	}
	if period == "2026" {
		result.Stale = recapDue(result.GeneratedAt, time.Now())
		return result, nil
	}
	sourceUpdatedAt, err := s.ratingSourceUpdatedAt(ctx, channel)
	if err != nil {
		return result, err
	}
	// An old snapshot is still current while the source data is unchanged.
	// Age alone must not make an idle/offline rating look stale.
	result.Stale = sourceUpdatedAt.After(result.GeneratedAt)
	return result, nil
}

// ReadRatingSnapshotByLogin returns an exact place from the full immutable
// snapshot, including viewers outside the public top-100 response.
func (s *Store) ReadRatingSnapshotByLogin(ctx context.Context, channel, period, login string) (*domain.ViewerRatingEntry, error) {
	var payload []byte
	err := s.pool.QueryRow(ctx, `SELECT payload FROM twitch_rating_snapshot_entries
		WHERE snapshot_key=$1 AND lower(payload->>'login')=$2 LIMIT 1`, channel+":"+period, login).Scan(&payload)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var result domain.ViewerRatingEntry
	if err = json.Unmarshal(payload, &result); err != nil {
		return nil, err
	}
	if result.AvatarURL == "" {
		avatars, avatarErr := s.ratingAvatarURLs(ctx, []string{result.TwitchID})
		if avatarErr != nil {
			return nil, avatarErr
		}
		result.AvatarURL = avatars[result.TwitchID]
	}
	return &result, nil
}

// RatingAvatarTargets returns only users that are currently missing a cached
// profile image (or whose image is older than a week). The list is derived
// from published snapshots, so unregistered viewers are included as well.
func (s *Store) RatingAvatarTargets(ctx context.Context, limit int) ([]string, error) {
	if limit <= 0 {
		limit = 100
	}
	rows, err := s.pool.Query(ctx, `
		SELECT DISTINCT item->>'twitch_id'
		FROM twitch_rating_snapshots s
		CROSS JOIN LATERAL jsonb_array_elements(s.payload->'items') AS item
		LEFT JOIN twitch_rating_profiles p ON p.user_id=item->>'twitch_id'
		WHERE (p.user_id IS NULL OR p.avatar_url='' OR p.updated_at < now()-interval '7 days')
		ORDER BY 1
		LIMIT $1`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := make([]string, 0, limit)
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		if id != "" {
			result = append(result, id)
		}
	}
	return result, rows.Err()
}

// SaveRatingAvatars publishes the latest Twitch profile images. It is safe to
// call repeatedly and stores no data for users outside the selected top-100.
func (s *Store) SaveRatingAvatars(ctx context.Context, avatars map[string]string) error {
	if len(avatars) == 0 {
		return nil
	}
	ids := make([]string, 0, len(avatars))
	for id := range avatars {
		if id != "" && avatars[id] != "" {
			ids = append(ids, id)
		}
	}
	sort.Strings(ids)
	if len(ids) == 0 {
		return nil
	}
	urls := make([]string, len(ids))
	for index, id := range ids {
		urls[index] = avatars[id]
	}
	_, err := s.pool.Exec(ctx, `
		INSERT INTO twitch_rating_profiles(user_id, avatar_url, updated_at)
		SELECT user_id, avatar_url, now() FROM unnest($1::text[], $2::text[]) AS v(user_id, avatar_url)
		ON CONFLICT(user_id) DO UPDATE SET avatar_url=excluded.avatar_url, updated_at=now()`, ids, urls)
	return err
}

func (s *Store) ratingAvatarURLs(ctx context.Context, userIDs []string) (map[string]string, error) {
	result := make(map[string]string, len(userIDs))
	if len(userIDs) == 0 {
		return result, nil
	}
	rows, err := s.pool.Query(ctx, `SELECT user_id, avatar_url FROM twitch_rating_profiles WHERE user_id=ANY($1)`, userIDs)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var id, avatar string
		if err := rows.Scan(&id, &avatar); err != nil {
			return nil, err
		}
		if avatar != "" {
			result[id] = avatar
		}
	}
	return result, rows.Err()
}

func (s *Store) publishRatingSnapshot(ctx context.Context, key string, result domain.ViewerRating) error {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	return commitSnapshot(ctx, tx, key, result)
}

func commitSnapshot(ctx context.Context, tx pgx.Tx, key string, result domain.ViewerRating) error {
	entries := result.Items
	if len(result.Items) > 100 {
		result.Items = result.Items[:100]
	}
	result.Me = nil
	if _, err := tx.Exec(ctx, `INSERT INTO twitch_rating_snapshots(key,generated_at,payload) VALUES($1,$2,$3::jsonb)
		ON CONFLICT(key) DO UPDATE SET generated_at=excluded.generated_at,payload=excluded.payload`, key, result.GeneratedAt, mustJSON(result)); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, "DELETE FROM twitch_rating_snapshot_entries WHERE snapshot_key=$1", key); err != nil {
		return err
	}
	_, err := tx.CopyFrom(ctx, pgx.Identifier{"twitch_rating_snapshot_entries"}, []string{"snapshot_key", "user_id", "payload"}, pgx.CopyFromSlice(len(entries), func(i int) ([]any, error) {
		return []any{key, entries[i].TwitchID, json.RawMessage(mustJSON(entries[i]))}, nil
	}))
	if err != nil {
		return err
	}
	return tx.Commit(ctx)
}

var ratingSnapshotPeriods = []string{"last_stream", "1d", "3d", "7d", "30d", "90d", "1y", "all"}
var ratingSnapshotChannels = []string{"all", "ravshann", "ravshanbtw"}

const (
	ratingSnapshotPollInterval = time.Minute
	ratingSnapshotQuietPeriod  = 5 * time.Minute
	ratingSnapshotLiveInterval = 10 * time.Minute
	ratingSnapshotJobPause     = 15 * time.Second
)

type ratingSnapshotJob struct {
	channel string
	period  string
}

// ratingSourceUpdatedAt is a cheap watermark only. It lets readers report that
// a live snapshot is slightly behind and lets the worker notice new messages
// without ever reading the full message history during its polling pass.
func (s *Store) ratingSourceUpdatedAt(ctx context.Context, channel string) (time.Time, error) {
	var result time.Time
	err := s.pool.QueryRow(ctx, `
		SELECT GREATEST(
			COALESCE((SELECT max(started_at) FROM twitch_rating_streams
				WHERE $1='all' OR channel_login=$1), 'epoch'::timestamptz),
			COALESCE((SELECT max(ended_at) FROM twitch_rating_streams
				WHERE $1='all' OR channel_login=$1), 'epoch'::timestamptz),
			COALESCE((SELECT max(last_event_at) FROM twitch_rating_state
				WHERE $1='all' OR channel_login=$1), 'epoch'::timestamptz)
		)`, channel).Scan(&result)
	return result, err
}

type ratingSnapshotRefreshState struct {
	activeStream       bool
	lastLifecycleEvent time.Time
}

// ratingSnapshotState is a cheap guard in front of the expensive scoring SQL.
// A stale open stream older than 48 hours is ignored so an interrupted collector
// cannot disable snapshot publication forever.
func (s *Store) ratingSnapshotState(ctx context.Context) (ratingSnapshotRefreshState, error) {
	var state ratingSnapshotRefreshState
	err := s.pool.QueryRow(ctx, `
		SELECT
			EXISTS (
				SELECT 1 FROM twitch_rating_streams
				WHERE observed_live AND ended_at IS NULL
				  AND started_at > now()-interval '48 hours'
			),
			GREATEST(
				COALESCE(max(started_at), 'epoch'::timestamptz),
				COALESCE(max(ended_at), 'epoch'::timestamptz)
			)
		FROM twitch_rating_streams`).Scan(&state.activeStream, &state.lastLifecycleEvent)
	return state, err
}

func ratingSnapshotRefreshDeferred(state ratingSnapshotRefreshState, now time.Time) (bool, string) {
	if !state.activeStream && state.lastLifecycleEvent.After(now.Add(-ratingSnapshotQuietPeriod)) {
		return true, "post_stream_cooldown"
	}
	return false, ""
}

// RatingAvatarRefreshDeferred keeps Twitch profile hydration out of the live
// path. Already cached avatars remain available; newly ranked users are filled
// on the first minute after the stream closes.
func (s *Store) RatingAvatarRefreshDeferred(ctx context.Context) (bool, error) {
	state, err := s.ratingSnapshotState(ctx)
	return state.activeStream, err
}

func waitForRatingSnapshotWorker(ctx context.Context, duration time.Duration) bool {
	timer := time.NewTimer(duration)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return false
	case <-timer.C:
		return true
	}
}

func ratingSnapshotLivePeriod(period string) bool {
	switch period {
	case "last_stream", "1d", "3d", "7d", "30d", "1y":
		return true
	default:
		return false
	}
}

func ratingSnapshotNeedsRefresh(period string, generatedAt time.Time, exists bool, sourceUpdatedAt, now time.Time, live bool) bool {
	if live {
		// The previous-stream and long historical views cannot materially help
		// the live page enough to justify their extra full-history scans.
		if !ratingSnapshotLivePeriod(period) {
			return false
		}
		if exists && generatedAt.After(now.Add(-ratingSnapshotLiveInterval)) {
			return false
		}
	}
	return !exists || sourceUpdatedAt.After(generatedAt)
}

// Publish once per Moscow calendar day and once more after year's end.
func recapDue(generated, now time.Time) bool {
	start, end := domain.RecapWindow()
	if now.Before(start) || !generated.Before(end) {
		return false
	}
	return !now.Before(end) || generated.In(domain.Moscow).Format(time.DateOnly) != now.In(domain.Moscow).Format(time.DateOnly)
}

// pendingRatingSnapshotJobs compares compact source watermarks with persisted
// snapshots. Live chat invalidates only the shorter visible periods and each one is
// rebuilt at most once per live interval. Offline lifecycle changes still
// produce every final snapshot.
func (s *Store) pendingRatingSnapshotJobs(ctx context.Context, state ratingSnapshotRefreshState, now time.Time) ([]ratingSnapshotJob, error) {
	sourceVersions := make(map[string]time.Time, len(ratingSnapshotChannels))
	for _, channel := range ratingSnapshotChannels {
		version, err := s.ratingSourceUpdatedAt(ctx, channel)
		if err != nil {
			return nil, err
		}
		sourceVersions[channel] = version
	}

	keys := make([]string, 0, len(ratingSnapshotPeriods)*len(ratingSnapshotChannels))
	for _, period := range ratingSnapshotPeriods {
		for _, channel := range ratingSnapshotChannels {
			keys = append(keys, channel+":"+period)
		}
	}
	keys = append(keys, "all:2026")
	generated := make(map[string]time.Time, len(keys))
	rows, err := s.pool.Query(ctx, `SELECT key,generated_at FROM twitch_rating_snapshots WHERE key=ANY($1)`, keys)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var key string
		var at time.Time
		if err := rows.Scan(&key, &at); err != nil {
			return nil, err
		}
		generated[key] = at
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	jobs := make([]ratingSnapshotJob, 0, len(keys))
	if recapDue(generated["all:2026"], now) {
		jobs = append(jobs, ratingSnapshotJob{channel: "all", period: "2026"})
	}
	for _, period := range ratingSnapshotPeriods {
		for _, channel := range ratingSnapshotChannels {
			key := channel + ":" + period
			at, exists := generated[key]
			if ratingSnapshotNeedsRefresh(period, at, exists, sourceVersions[channel], now, state.activeStream) {
				jobs = append(jobs, ratingSnapshotJob{channel: channel, period: period})
			}
		}
	}
	return jobs, nil
}

var errSnapshotBusy = errors.New("another worker is calculating a rating")

// One dedicated connection bounds background work and cannot exhaust the HTTP pool.
// The advisory transaction lock prevents duplicate workers across API instances.
func (s *Store) RunRatingSnapshots(ctx context.Context, logger *slog.Logger) {
	cfg := s.pool.Config()
	cfg.MaxConns = 1
	cfg.MinConns = 0
	cfg.ConnConfig.RuntimeParams["statement_timeout"] = "60000"
	cfg.ConnConfig.RuntimeParams["work_mem"] = "16MB"
	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		logger.Error("rating snapshot worker failed", "error", err)
		return
	}
	defer pool.Close()
	worker := &Store{pool: pool}
	retryAfter := map[ratingSnapshotJob]time.Time{}
	for ctx.Err() == nil {
		state, err := worker.ratingSnapshotState(ctx)
		if err != nil {
			logger.Warn("rating snapshot state check failed", "error", err)
			if !waitForRatingSnapshotWorker(ctx, ratingSnapshotPollInterval) {
				return
			}
			continue
		}
		if deferred, reason := ratingSnapshotRefreshDeferred(state, time.Now()); deferred {
			logger.Debug("rating snapshot refresh deferred", "reason", reason)
			if !waitForRatingSnapshotWorker(ctx, ratingSnapshotPollInterval) {
				return
			}
			continue
		}

		jobs, err := worker.pendingRatingSnapshotJobs(ctx, state, time.Now())
		if err != nil {
			logger.Warn("rating snapshot change check failed", "error", err)
		} else if len(jobs) == 0 {
			logger.Debug("rating snapshots unchanged; refresh skipped")
		}
		for _, job := range jobs {
			if time.Now().Before(retryAfter[job]) {
				continue
			}
			if ctx.Err() != nil {
				return
			}
			state, err := worker.ratingSnapshotState(ctx)
			if err != nil {
				logger.Warn("rating snapshot state recheck failed", "error", err)
				break
			}
			if deferred, reason := ratingSnapshotRefreshDeferred(state, time.Now()); deferred {
				logger.Info("rating snapshot batch paused", "reason", reason)
				break
			}
			if state.activeStream && job.period != "2026" && !ratingSnapshotLivePeriod(job.period) {
				logger.Debug("rating snapshot job skipped after stream started", "channel", job.channel, "period", job.period)
				continue
			}
			started := time.Now()
			jobCtx, cancel := context.WithTimeout(ctx, 10*time.Minute)
			err = worker.refreshRatingSnapshot(jobCtx, job.channel, job.period)
			cancel()
			if errors.Is(err, errSnapshotBusy) {
				logger.Info("rating snapshot skipped: worker busy", "channel", job.channel, "period", job.period)
				break
			}
			if err != nil {
				retryAfter[job] = time.Now().Add(10 * time.Minute)
				logger.Warn("rating snapshot refresh failed", "channel", job.channel, "period", job.period, "duration_ms", time.Since(started).Milliseconds(), "error", err)
			} else {
				logger.Info("rating snapshot refresh completed", "channel", job.channel, "period", job.period, "duration_ms", time.Since(started).Milliseconds())
			}
			if !waitForRatingSnapshotWorker(ctx, ratingSnapshotJobPause) {
				return
			}
		}
		if !waitForRatingSnapshotWorker(ctx, ratingSnapshotPollInterval) {
			return
		}
	}
}

func snapshotSince(period string, now time.Time) *time.Time {
	if period == "1y" {
		value := now.AddDate(-1, 0, 0)
		return &value
	}
	days := map[string]int{"1d": 1, "3d": 3, "7d": 7, "30d": 30, "90d": 90, "1y": 365}[period]
	if days == 0 {
		return nil
	}
	value := now.Add(-time.Duration(days) * 24 * time.Hour)
	return &value
}

func (s *Store) refreshRatingSnapshot(ctx context.Context, channel, period string) error {
	// Keep ownership, source reads and publication on one connection.
	tx, err := s.pool.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.RepeatableRead})
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	var locked bool
	if err = tx.QueryRow(ctx, "SELECT pg_try_advisory_xact_lock(913572)").Scan(&locked); err != nil {
		return err
	}
	if !locked {
		return errSnapshotBusy
	}
	key := channel + ":" + period
	channels := []string{"ravshann", "ravshanbtw"}
	if channel != "all" {
		channels = []string{channel}
	}
	since := snapshotSince(period, time.Now().UTC())
	var until *time.Time
	if period == "2026" {
		start, end := domain.RecapWindow()
		since, until = &start, &end
	}
	result, err := calculateRating(ctx, tx, channels, since, until, period == "last_stream", "", 0)
	if err != nil {
		return fmt.Errorf("calculate snapshot: %w", err)
	}
	result.Channel, result.Period = channel, period
	return commitSnapshot(ctx, tx, key, result)
}
