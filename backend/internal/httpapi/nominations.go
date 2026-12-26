package httpapi

import (
	"context"
	"errors"
	"net/http"
	"regexp"
	"strings"
	"sync"
	"time"

	"github.com/ravshann/predlozhka/backend/internal/domain"
	"github.com/ravshann/predlozhka/backend/internal/store"
)

var categories2026 = []domain.Nomination{
	{Key: "viewer", Title: "Зритель года", Hint: "Кого без подсказки узнают и чат, и Равшан?", Kind: "viewer"},
	{Key: "female-viewer", Title: "ЗРИТЕЛЬНИЦА ГОДА", Hint: "Без какой зрительницы трудно представить чат Равшана в 2026 году?", Kind: "viewer"},
	{Key: "viewer-event", Title: "ХИПИШ года", Hint: "Какое событие в чате наделало больше всего шума? Опишите его или проголосуйте за уже предложенное.", Kind: "text"},
	{Key: "viewer-meme", Title: "Мем года", Hint: "Какое событие стало мемом чата? Опишите, что произошло, или проголосуйте за уже предложенный момент.", Kind: "text"},
	{Key: "viewer-word", Title: "ЗАПРЕТКА ГОДА", Hint: "Какое запрещённое на Twitch слово запомнилось в 2026 году? Напишите его с цензурой или поддержите предложенный вариант.", Kind: "text"},
	{Key: "nickname", Title: "Никнейм года", Hint: "Чей ник в чате достаточно прочитать один раз, чтобы запомнить навсегда?", Kind: "viewer"},
	{Key: "breakthrough", Title: "Прорыв года", Hint: "Кого в начале года мало кто знал, а теперь узнаёт весь чат?", Kind: "viewer"},
	{Key: "viewer-telegram", Title: "Чаттер года в Телеграме", Hint: "Кто оживлял чат в Телеграме весь год? Укажите его @username.", Kind: "telegram"},
	{Key: "outcast", Title: "Изгой года", Hint: "Кто умудрялся спорить со всем чатом сразу и всё равно стоял на своём?", Kind: "viewer"},
	{Key: "sycophant", Title: "Жополиз года", Hint: "Кто уже писал «Равшан прав», пока Равшан ещё не договорил?", Kind: "viewer"},
	{Key: "donor", Title: "Донатер года", Hint: "Чьи донаты запомнились чату больше всего?", Kind: "viewer"},
	{Key: "air", Title: "Воздух года", Hint: "Кто больше всего воздуханил в чате?", Kind: "viewer"},
	{Key: "stories", Title: "Пиздабол года", Hint: "У кого каждая история правдивее предыдущей, пока не открыли логи?", Kind: "viewer"},
	{Key: "fail", Title: "Даун года", Hint: "Просто самый даун из чата.", Kind: "viewer"},
	{Key: "spam", Title: "Спаммер года", Hint: "Кто в одиночку может заполнить весь экран чата?", Kind: "viewer"},
	{Key: "favorite", Title: "Любимчик года", Hint: "Кому Равшан прощает даже самый лютый вброс?", Kind: "viewer"},
	{Key: "vip", Title: "Випер года", Hint: "Кто носил ромбик с особым шиком?", Kind: "viewer"},
	{Key: "mod", Title: "Модератор года", Hint: "Кто спасал чат, когда остальные уже сдались?", Kind: "viewer"},
	{Key: "annoyance", Title: "Заёба года", Hint: "Кто добился ответа, задав один вопрос сотню раз?", Kind: "viewer"},
	{Key: "whiner", Title: "Нытик года", Hint: "Кому весь год были не те игры, звук и время стрима?", Kind: "viewer"},
	{Key: "pzr", Title: "ПЗР года", Hint: "Кого можно встретить в чате у каждой стримерши на Twitch?", Kind: "viewer"},
	{Key: "comeback", Title: "Камбэк года", Hint: "Кто вернулся после долгой паузы так, будто и не уходил?", Kind: "viewer"},
	{Key: "context", Title: "Контекст года", Hint: "Кто помнит, откуда пошёл любой локальный мем?", Kind: "viewer"},
	{Key: "night", Title: "Ночной дозор", Hint: "Кто досиживал до конца даже на самых долгих стримах?", Kind: "viewer"},
	{Key: "memes", Title: "Мемолог года", Hint: "Кто превращал случайные фразы Равшана в мемы?", Kind: "viewer"},
	{Key: "clips", Title: "Клипмейкер года", Hint: "Кто успевал вырезать лучшее за секунду до конца эфира?", Kind: "viewer"},
	{Key: "tiktoker", Title: "ТИКТОКЕР года", Hint: "Кто из чата делал лучшие тиктоки со стримов Равшана?", Kind: "viewer"},
	{Key: "football", Title: "Футбольный аналитик года", Hint: "Кто из чата лучше всех разбирал матчи и предсказывал счёт?", Kind: "viewer"},
	{Key: "chat", Title: "Душа чата", Hint: "Кто поднимал настроение всем, даже когда стрим зависал?", Kind: "viewer"},
	{Key: "clip", Title: "Клип года", Hint: "Пришлите клип Twitch за 2026 год или лайкните уже предложенный.", Kind: "clip"},
	{Key: "project", Title: "ПРОЕКТ ГОДА", Hint: "Какой проект «Стаи» был самым крутым в 2026 году? Предложите свой вариант или поддержите его лайком.", Kind: "text"},
	{Key: "fart", Title: "Пердёж года", Hint: "Кто громче всех дал газу на стриме? Пришлите Twitch-клип за 2026 год или лайкните предложенный.", Kind: "clip"},
	{Key: "car", Title: "Самая красивая машина года", Hint: "Укажите модель и владельца или поддержите предложенную машину лайком.", Kind: "car"},
	{Key: "gta", Title: "ГТАШЕР года", Hint: "Кто устроил самые запоминающиеся приключения в GTA?", Kind: "streamer"},
	{Key: "multi", Title: "Мультигеймер года", Hint: "Кто умеет увлечь зрителей любой игрой?", Kind: "streamer"},
	{Key: "stream-air", Title: "Воздух года", Hint: "Кто громче всех анонсировал то, чего мы так и не увидели?", Kind: "streamer"},
	{Key: "transfer", Title: "Пересадка года", Hint: "Чья пересадка из этой четвёрки осталась в памяти на весь год?", Kind: "fixed"},
	{Key: "drama", Title: "Хипиш года", Hint: "Опишите движ, о котором потом спорили всем чатом.", Kind: "text"},
	{Key: "meme", Title: "Мем года", Hint: "Вспомните мем, фразу или человека из «Стаи», из-за которого рождаются мемы.", Kind: "text"},
	{Key: "plate", Title: "Номера года", Hint: "За какой автомобильный номер из эфиров вы бы поборолись?", Kind: "plate"},
	{Key: "duo", Title: "Дуэт года", Hint: "Какая пара стримеров могла рассмешить вас одним появлением в кадре?", Kind: "text"},
	{Key: "irl", Title: "IRL года", Hint: "Кто превратил обычную поездку в незабываемый эфир?", Kind: "streamer"},
	{Key: "mechanic", Title: "Механик года", Hint: "Кому вы бы доверили машину после всех ремонтов в прямом эфире?", Kind: "streamer"},
}
var nomineeLogin = regexp.MustCompile("^[a-z0-9_]{1,25}$")

type nominationStore interface {
	NominationProfile(context.Context, string) (domain.Nominee, error)
	NominationPage(context.Context, string, int) (domain.Nomination, error)
	StreamerSuggestions(context.Context, string) ([]string, error)
	FindChatters(context.Context, string, string) ([]domain.Nominee, error)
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
	preview := r.Method == "POST"
	voting := r.Method == "PUT" || preview
	var mine map[string]string
	if voting {
		permission := "vote"
		if preview {
			permission = "manage"
		}
		actor := s.require(w, r, permission)
		if actor == nil {
			return
		}
		if !preview && !s.cfg.NominationsOpen {
			writeError(w, 403, "closed", "Голосование закрыто")
			return
		}
		var input struct {
			ID    string `json:"id"`
			Value string `json:"value"`
		}
		if !decodeJSON(w, r, &input) {
			return
		}
		key := r.PathValue("category")
		c, valid := categoryByKey(key)
		if !valid || len(input.ID) > 180 || len(input.Value) > 1024 || (input.ID == "") == (strings.TrimSpace(input.Value) == "") {
			writeError(w, 400, "invalid", "Проверьте вариант ответа")
			return
		}
		voterKey := actor.User.ID
		if preview {
			voterKey = "preview:" + voterKey
		}
		if !s.year.ballots.allow(voterKey) {
			writeError(w, 429, "wait", "Подождите пару секунд перед следующим голосом")
			return
		}
		n, err := s.resolveNominee(r.Context(), db, c, input.ID, input.Value)
		if err != nil {
			writeError(w, 400, "invalid", err.Error())
			return
		}
		if preview {
			// Validate like a real submission, but never publish profiles or votes.
			writeJSON(w, 200, map[string]any{"data": n})
			return
		}
		streamer := isPool(actor.User.Login)
		if streamer {
			channel, err := s.twitch.UserByLogin(r.Context(), actor.User.Login)
			if err != nil || channel.ID == "" || actor.User.TwitchID != channel.ID {
				writeError(w, 503, "identity", "Не удалось подтвердить канал стримера")
				return
			}
		}
		if err = db.Nominate(r.Context(), actor.User.ID, key, n, streamer); err != nil {
			if errors.Is(err, store.ErrConflict) {
				writeError(w, 409, "hidden", "Этот вариант снят с голосования")
				return
			}
			s.internalError(w, err)
			return
		}
		mine = map[string]string{key: n.ID}
		if key == "car" {
			// Merged proposals can resolve to a different candidate.
			choices, err := db.MyNominations(r.Context(), actor.User.ID)
			if err != nil {
				s.internalError(w, err)
				return
			}
			mine[key] = choices[key]
		}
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
	writeJSON(w, 200, map[string]any{"data": data, "mine": mine, "open": s.cfg.NominationsOpen, "streamers": streamerPool, "fixed": transferPool})
}

func (s *Server) findChatters(w http.ResponseWriter, r *http.Request) {
	actor := s.require(w, r, "vote")
	if actor == nil {
		return
	}
	db, ok := s.store.(nominationStore)
	if !ok || (!s.cfg.NominationsOpen && !domain.Can(actor.User.Role, "manage")) {
		writeError(w, 403, "closed", "Голосование закрыто")
		return
	}
	prefix := strings.TrimPrefix(strings.ToLower(strings.TrimSpace(r.URL.Query().Get("q"))), "@")
	if !nomineeLogin.MatchString(prefix) {
		writeError(w, 400, "invalid", "Введите Twitch-ник")
		return
	}
	items, err := db.FindChatters(r.Context(), prefix, r.URL.Query().Get("category"))
	if err != nil {
		s.internalError(w, err)
		return
	}
	w.Header().Set("Cache-Control", "private, max-age=120")
	writeJSON(w, 200, map[string]any{"data": items})
}
