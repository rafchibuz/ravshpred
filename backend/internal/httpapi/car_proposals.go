package httpapi

import (
	"context"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/ravshann/predlozhka/backend/internal/domain"
	"github.com/ravshann/predlozhka/backend/internal/store"
)

type carManager interface {
	CarProposals(context.Context, string, int) ([]domain.CarProposal, error)
	MergeCars(context.Context, string, string, string) error
}

func (s *Server) manageCars(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "private, no-store")
	actor := s.require(w, r, "manage")
	if actor == nil {
		return
	}
	db, ok := s.store.(carManager)
	if !ok {
		w.WriteHeader(503)
		return
	}
	if r.Method == "GET" {
		query := r.URL.Query()
		search := strings.TrimSpace(query.Get("q"))
		offset, err := strconv.Atoi(query.Get("offset"))
		if len(search) > 512 || (query.Get("offset") != "" && err != nil) || offset < 0 || offset > 2147483600 {
			writeError(w, 400, "invalid", "Проверьте параметры поиска")
			return
		}
		rows, err := db.CarProposals(r.Context(), search, offset)
		if err != nil {
			s.internalError(w, err)
			return
		}
		writeJSON(w, 200, map[string]any{"data": rows[:min(30, len(rows))], "more": len(rows) > 30})
		return
	}
	var pair struct {
		From string `json:"from"`
		Keep string `json:"keep"`
	}
	if !decodeJSON(w, r, &pair) {
		return
	}
	if pair.From == pair.Keep || !strings.HasPrefix(pair.From, "car:") || !strings.HasPrefix(pair.Keep, "car:") || len(pair.From) > 180 || len(pair.Keep) > 180 {
		writeError(w, 400, "invalid", "Выберите две разные машины")
		return
	}
	if err := db.MergeCars(r.Context(), actor.User.ID, pair.From, pair.Keep); err != nil {
		if errors.Is(err, store.ErrConflict) {
			writeError(w, 409, "changed", "Список уже изменился. Откройте его заново.")
			return
		}
		s.internalError(w, err)
		return
	}
	b := &s.year.ballots
	b.mu.Lock()
	b.until = time.Time{}
	b.mu.Unlock()
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) suggestCars(w http.ResponseWriter, r *http.Request) {
	actor := s.require(w, r, "vote")
	if actor == nil {
		return
	}
	db, ok := s.store.(interface {
		CarSuggestions(context.Context, string) ([]string, error)
	})
	if !ok || (!s.cfg.NominationsOpen && !domain.Can(actor.User.Role, "manage")) {
		w.WriteHeader(403)
		return
	}
	q := strings.Join(strings.Fields(r.URL.Query().Get("q")), " ")
	if len(q) > 512 {
		w.WriteHeader(400)
		return
	}
	names, err := db.CarSuggestions(r.Context(), q)
	if err != nil {
		s.internalError(w, err)
		return
	}
	w.Header().Set("Cache-Control", "private, no-store")
	writeJSON(w, 200, map[string]any{"data": names})
}
