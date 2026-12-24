package httpapi

import (
	"context"
	"net/http"
	"regexp"
	"strings"
	"sync"
	"time"

	"github.com/ravshann/predlozhka/backend/internal/domain"
)

var categories2026 = []domain.Nomination{
	{Key: "viewer", Title: "Зритель года"},
	{Key: "air", Title: "Воздух года", Hint: "Обещал зайти на пять минут и пропал до следующего года."},
	{Key: "stories", Title: "Пиздабол года"},
	{Key: "fail", Title: "Даун года"},
	{Key: "spam", Title: "Спаммер года"},
	{Key: "favorite", Title: "Любимчик года"},
	{Key: "vip", Title: "Випер года"},
	{Key: "mod", Title: "Модератор года"},
	{Key: "annoyance", Title: "Заёба года"},
	{Key: "whiner", Title: "Нытик года"},
	{Key: "pzr", Title: "ПЗР года", Hint: "Пизда затмила разум. Его встречали в чате у каждой стримерши на Twitch."},
	{Key: "comeback", Title: "Камбэк года", Hint: "Вернулся после долгой паузы, и чат сразу его узнал."},
	{Key: "context", Title: "Контекст года", Hint: "Помнит, откуда пошёл любой локальный мем."},
	{Key: "night", Title: "Ночной дозор", Hint: "Досидел до конца даже на самых долгих стримах."},
	{Key: "memes", Title: "Мемолог года"},
	{Key: "clips", Title: "Клипмейкер года"},
	{Key: "chat", Title: "Душа чата"},
}
var nomineeLogin = regexp.MustCompile("^[a-z0-9_]{1,25}$")

type nominationStore interface {
	FindChatters(context.Context, string) ([]domain.Nominee, error)
	Chatter(context.Context, string) (domain.Nominee, error)
	Nominate(context.Context, string, string, domain.Nominee, bool) error
	MyNominations(context.Context, string) (map[string]string, error)
	NominationLeaders(context.Context, []domain.Nomination) error
}

type ballotCache struct {
	mu     sync.Mutex
	data   []domain.Nomination
	until  time.Time
	recent map[string]time.Time
}

func (b *ballotCache) allow(voter string) bool {
	b.mu.Lock()
	defer b.mu.Unlock()
	now := time.Now()
	if now.Before(b.recent[voter]) {
		return false
	}
	if b.recent == nil {
		b.recent = map[string]time.Time{}
	}
	if len(b.recent) >= 2000 {
		for k, until := range b.recent {
			if now.After(until) {
				delete(b.recent, k)
			}
		}
		if len(b.recent) >= 2000 {
			return false
		}
	}
	b.recent[voter] = now.Add(2 * time.Second)
	return true
}

func (b *ballotCache) results(ctx context.Context, db nominationStore, refresh bool) ([]domain.Nomination, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if !refresh && time.Now().Before(b.until) {
		return b.data, nil
	}
	b.until = time.Time{}
	data := append([]domain.Nomination(nil), categories2026...)
	if err := db.NominationLeaders(ctx, data); err != nil {
		return nil, err
	}
	b.data = data
	b.until = time.Now().Add(15 * time.Second)
	return data, nil
}

func (s *Server) nominations(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "private, no-store")
	db, ok := s.store.(nominationStore)
	if !ok {
		writeError(w, 503, "unavailable", "Номинации пока недоступны")
		return
	}
	voting := r.Method == "PUT"
	var mine map[string]string
	if voting {
		actor := s.require(w, r, "vote")
		if actor == nil {
			return
		}
		if !s.cfg.NominationsOpen {
			writeError(w, 403, "closed", "Голосование закрыто")
			return
		}
		var input struct {
			ID string `json:"id"`
		}
		if !decodeJSON(w, r, &input) {
			return
		}

		key := r.PathValue("category")
		valid := false
		for _, c := range categories2026 {
			if c.Key == key {
				valid = true
			}
		}
		if !valid || input.ID == "" || len(input.ID) > 32 {
			writeError(w, 400, "invalid", "Проверьте номинацию и Twitch-ник")
			return
		}
		if !s.year.ballots.allow(actor.User.ID) {
			writeError(w, 429, "wait", "Подождите пару секунд перед следующим голосом")
			return
		}
		n, err := db.Chatter(r.Context(), input.ID)
		if err != nil {
			s.internalError(w, err)
			return
		}
		if n.ID == "" {
			writeError(w, 400, "unknown", "Выберите зрителя из списка")
			return
		}
		streamer := false
		if strings.EqualFold(actor.User.Login, "ravshann") {
			channel, err := s.twitch.UserByLogin(r.Context(), "ravshann")
			if err != nil || channel.ID == "" || actor.User.TwitchID != channel.ID {
				writeError(w, 503, "identity", "Не удалось подтвердить канал Равшана")
				return
			}
			streamer = true
		}
		if n.Avatar == "" {
			if u, err := s.twitch.UserByLogin(r.Context(), n.Login); err == nil && u.ID == n.ID {
				n.Avatar = u.AvatarURL
			}
		}
		if err = db.Nominate(r.Context(), actor.User.ID, key, n, streamer); err != nil {
			s.internalError(w, err)
			return
		}
		mine = map[string]string{key: n.Login}
	} else if r.URL.Query().Get("mine") == "1" {
		if actor, err := s.actor(r); err == nil && actor != nil {
			mine, err = db.MyNominations(r.Context(), actor.User.ID)
			if err != nil {
				s.internalError(w, err)
				return
			}
		}
	}
	data, err := s.year.ballots.results(r.Context(), db, voting)
	if err != nil {
		s.internalError(w, err)
		return
	}
	writeJSON(w, 200, map[string]any{"data": data, "mine": mine, "open": s.cfg.NominationsOpen})
}

func (s *Server) findChatters(w http.ResponseWriter, r *http.Request) {
	if s.require(w, r, "vote") == nil {
		return
	}
	db, ok := s.store.(nominationStore)
	if !ok || !s.cfg.NominationsOpen {
		writeError(w, 403, "closed", "Голосование закрыто")
		return
	}
	prefix := strings.TrimPrefix(strings.ToLower(strings.TrimSpace(r.URL.Query().Get("q"))), "@")
	if !nomineeLogin.MatchString(prefix) {
		writeError(w, 400, "invalid", "Введите Twitch-ник")
		return
	}
	items, err := db.FindChatters(r.Context(), prefix)
	if err != nil {
		s.internalError(w, err)
		return
	}
	w.Header().Set("Cache-Control", "private, max-age=120")
	writeJSON(w, 200, map[string]any{"data": items})
}
