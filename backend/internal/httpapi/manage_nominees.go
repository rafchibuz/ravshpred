package httpapi

import (
	"context"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/ravshann/predlozhka/backend/internal/domain"
	"github.com/ravshann/predlozhka/backend/internal/store"
)

type nomineeManager interface {
	ManagedNominees(context.Context, string, string, int) ([]domain.ManagedNominee, error)
	ModerateNominee(context.Context, string, string, string, bool) error
}

func (s *Server) manageNominees(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "private, no-store")
	if s.require(w, r, "manage") == nil {
		return
	}
	c, ok := categoryByKey(r.PathValue("category"))
	if !ok {
		writeError(w, 400, "invalid", "Нет такой номинации")
		return
	}
	db, ok := s.store.(nomineeManager)
	if !ok {
		w.WriteHeader(503)
		return
	}
	if r.Method == "GET" {
		q := r.URL.Query()
		offset, err := strconv.Atoi(q.Get("offset"))
		search := strings.TrimSpace(q.Get("q"))
		if (q.Get("offset") != "" && err != nil) || offset < 0 || offset > 2147483600 || len(search) > 512 {
			writeError(w, 400, "invalid", "Проверьте параметры поиска")
			return
		}
		rows, err := db.ManagedNominees(r.Context(), c.Key, search, offset)
		if err != nil {
			s.internalError(w, err)
			return
		}
		writeJSON(w, 200, map[string]any{"data": rows[:min(20, len(rows))], "more": len(rows) > 20})
		return
	}
	var change struct {
		ID     string  `json:"id"`
		Label  *string `json:"label"`
		Hidden *bool   `json:"hidden"`
	}
	if !decodeJSON(w, r, &change) {
		return
	}
	if change.ID == "" || len(change.ID) > 180 || change.Label == nil || change.Hidden == nil {
		writeError(w, 400, "invalid", "Проверьте данные номинанта")
		return
	}
	label := strings.Join(strings.Fields(*change.Label), " ")
	if utf8.RuneCountInString(label) > 120 || strings.Contains(label, "://") || strings.ContainsFunc(label, func(r rune) bool { return unicode.IsControl(r) || unicode.In(r, unicode.Cf) }) {
		writeError(w, 400, "invalid", "Укажите подпись до 120 символов без ссылок")
		return
	}
	if err := db.ModerateNominee(r.Context(), c.Key, change.ID, label, *change.Hidden); err != nil {
		if errors.Is(err, store.ErrConflict) {
			writeError(w, 409, "changed", "Номинант уже недоступен. Обновите список.")
			return
		}
		s.internalError(w, err)
		return
	}
	b := &s.year.ballots
	b.mu.Lock()
	b.data = nil
	b.until = time.Time{}
	b.mu.Unlock()
	w.WriteHeader(http.StatusNoContent)
}
