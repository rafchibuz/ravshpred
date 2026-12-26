package httpapi

import (
	"context"
	"net/http"
	"slices"
	"sort"
	"sync"
	"time"

	"github.com/ravshann/predlozhka/backend/internal/domain"
	"github.com/ravshann/predlozhka/backend/internal/twitch"
)

type yearCache struct {
	ballots ballotCache
	mu      sync.RWMutex
	clips   map[string][]twitch.Clip
}

var yearChannels = []string{
	"ravshann", "steel", "renatko", "ravshanbtw", "steelaaga", "renatkobmw", "tadzh", "dedadam", "dankzlv", "vitollo_13", "blslan",
}

func (s *Server) yearRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/owner/year/nominees/{category}", s.manageNominees)
	mux.HandleFunc("POST /api/owner/year/nominees/{category}", s.manageNominees)
	mux.HandleFunc("GET /api/owner/year/cars", s.manageCars)
	mux.HandleFunc("POST /api/owner/year/cars", s.manageCars)
	mux.HandleFunc("POST /api/owner/year/preview/{category}", s.nominations)
	mux.HandleFunc("GET /api/year/cars", s.suggestCars)
	mux.HandleFunc("GET /api/year/chatters", s.findChatters)
	mux.HandleFunc("GET /api/year/streamers", s.streamerSuggestions)
	mux.HandleFunc("GET /api/year/nominations/{category}", s.moreNominees)
	mux.HandleFunc("GET /api/year/nominations", s.nominations)
	mux.HandleFunc("PUT /api/year/nominations/{category}", s.nominations)
	mux.HandleFunc("GET /api/year/rating", s.yearRating)
	mux.HandleFunc("GET /api/year/clips/{channel}", s.yearClips)
}

func (s *Server) yearRating(w http.ResponseWriter, r *http.Request) {
	snapshots, ok := s.store.(ratingSnapshots)
	if !ok {
		writeError(w, 503, "pending", "Рейтинг пока недоступен")
		return
	}
	id := ""
	if actor, err := s.actor(r); err == nil && actor != nil {
		id = actor.User.TwitchID
	}
	result, err := snapshots.ReadRatingSnapshot(r.Context(), "all", "2026", id)
	if err != nil {
		s.internalError(w, err)
		return
	}
	w.Header().Set("Cache-Control", "private, no-store")
	writeJSON(w, 200, map[string]any{"data": result})
}

func rankedClips(items []twitch.Clip) []twitch.Clip {
	start, end := domain.RecapWindow()
	result := make([]twitch.Clip, 0, 100)
	seen := map[string]bool{}
	for _, clip := range items {
		if clip.ID == "" || seen[clip.ID] || clip.CreatedAt.Before(start) || !clip.CreatedAt.Before(end) {
			continue
		}
		seen[clip.ID] = true
		result = append(result, clip)
	}
	sort.SliceStable(result, func(i, j int) bool { return result[i].ViewCount > result[j].ViewCount })
	return result[:min(len(result), 100)]
}

// The HTTP path never contacts Twitch. Keep the last successful list on errors.
func (s *Server) warmYearClips(ctx context.Context) {
	start, end := domain.RecapWindow()
	ticker := time.NewTicker(10 * time.Minute)
	defer ticker.Stop()
	next := map[string]time.Time{}
	for {
		for _, channel := range yearChannels {
			now := time.Now()
			if now.Before(next[channel]) || now.Before(start) {
				continue
			}
			until := end
			if now.Before(end) {
				until = now
			}
			items, err := s.twitch.TopClips(ctx, channel, start, until)
			if err != nil {
				s.logger.Warn("recap clips", "channel", channel, "error", err)
				continue
			}
			top := rankedClips(items)
			s.year.mu.Lock()
			if s.year.clips == nil {
				s.year.clips = map[string][]twitch.Clip{}
			}
			s.year.clips[channel] = top
			s.year.mu.Unlock()
			next[channel] = now.Add(6 * time.Hour)
		}
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}

func (s *Server) yearClips(w http.ResponseWriter, r *http.Request) {
	channel := r.PathValue("channel")
	if !slices.Contains(yearChannels, channel) {
		writeError(w, 400, "channel", "Неизвестный канал")
		return
	}
	s.year.mu.RLock()
	items, ok := s.year.clips[channel]
	s.year.mu.RUnlock()
	if !ok {
		writeError(w, 503, "pending", "Клипы пока недоступны. Попробуйте ещё раз чуть позже.")
		return
	}
	w.Header().Set("Cache-Control", "public, max-age=300")
	writeJSON(w, 200, map[string]any{"data": items})
}
