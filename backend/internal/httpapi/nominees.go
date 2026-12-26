package httpapi

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/ravshann/predlozhka/backend/internal/domain"
)

var streamerPool = domain.StreamerPool
var transferPool = []string{"steel", "dedadam", "tengoone", "tadzh"}

func isPool(login string) bool { return slices.Contains(streamerPool, strings.ToLower(login)) }
func categoryByKey(key string) (domain.Nomination, bool) {
	for _, c := range categories2026 {
		if c.Key == key {
			return c, true
		}
	}
	return domain.Nomination{}, false
}

var platePattern = regexp.MustCompile("^[АВЕКМНОРСТУХ][0-9]{3}[АВЕКМНОРСТУХ]{2}([0-9]{2}|[1-9][0-9]{2})$")
var plateReplace = strings.NewReplacer("A", "А", "B", "В", "E", "Е", "K", "К", "M", "М", "H", "Н", "O", "О", "P", "Р", "C", "С", "T", "Т", "Y", "У", "X", "Х", " ", "", "-", "")

func plate(value string) string {
	p := plateReplace.Replace(strings.ToUpper(value))
	if !platePattern.MatchString(p) || strings.HasSuffix(p, "00") || strings.Contains(p, "000") {
		return ""
	}
	return p
}

var telegramUsername = regexp.MustCompile("^[a-z0-9_]{1,32}$")
var slug = regexp.MustCompile("^[a-zA-Z0-9_-]{1,120}$")
var vodID = regexp.MustCompile("^[1-9][0-9]{0,19}$")

func twitchReference(kind, raw string) string {
	u, err := url.Parse(raw)
	if err != nil || u.Scheme != "https" || u.User != nil || u.Port() != "" {
		return ""
	}
	host := strings.ToLower(u.Hostname())
	path := strings.Split(strings.TrimSuffix(strings.TrimPrefix(u.Path, "/"), "/"), "/")
	if kind == "clip" && host == "clips.twitch.tv" && len(path) == 1 && path[0] != "embed" && slug.MatchString(path[0]) {
		return path[0]
	}
	if host != "twitch.tv" && host != "www.twitch.tv" && host != "m.twitch.tv" {
		return ""
	}
	if kind == "clip" && len(path) == 3 && nomineeLogin.MatchString(strings.ToLower(path[0])) && path[1] == "clip" && slug.MatchString(path[2]) {
		return path[2]
	}
	if kind == "vod" && len(path) == 2 && path[0] == "videos" && vodID.MatchString(path[1]) {
		return path[1]
	}
	return ""
}

func clipInRecap(created time.Time) bool {
	start, end := domain.RecapWindow()
	return !created.Before(start) && created.Before(end)
}

func (s *Server) resolveNominee(ctx context.Context, db nominationStore, c domain.Nomination, id, value string) (domain.Nominee, error) {
	var empty domain.Nominee
	invalid := errors.New("Выберите вариант из списка")
	unavailable := errors.New("Не удалось загрузить данные, попробуйте позже")
	value = strings.Join(strings.Fields(value), " ")
	if c.Kind == "viewer" {
		if id == "" {
			return empty, invalid
		}
		n, err := db.Chatter(ctx, id)
		if err != nil {
			return empty, unavailable
		}
		if n.ID == "" {
			return empty, invalid
		}
		if slices.Contains(domain.ExcludedViewers(c.Key), strings.ToLower(n.Login)) {
			return empty, errors.New("За этого участника нельзя голосовать в данной номинации")
		}
		if n.Avatar == "" {
			if u, err := s.twitch.UserByLogin(ctx, n.Login); err == nil && u.ID == n.ID {
				n.Avatar = u.AvatarURL
			}
		}
		return n, nil
	}
	if c.Kind == "streamer" || c.Kind == "fixed" {
		if id != "" {
			if !strings.HasPrefix(id, "streamer:") {
				return empty, invalid
			}
			value = strings.TrimPrefix(id, "streamer:")
		}
		login := strings.ToLower(strings.TrimPrefix(value, "@"))
		if !nomineeLogin.MatchString(login) || c.Kind == "fixed" && !slices.Contains(transferPool, login) {
			return empty, invalid
		}
		key := "streamer:" + login
		n, err := db.NominationProfile(ctx, key)
		if err != nil {
			return empty, unavailable
		}
		if n.ID != "" {
			return n, nil
		}
		u, err := s.twitch.UserByLogin(ctx, login)
		if err != nil {
			return empty, unavailable
		}
		if u.ID == "" || !strings.EqualFold(u.Login, login) {
			return empty, errors.New("Twitch-канал не найден")
		}
		return domain.Nominee{ID: key, Login: login, Avatar: u.AvatarURL}, nil
	}
	prefix := c.Key + ":"
	if id != "" && c.Kind != "clip" {
		if !strings.HasPrefix(id, prefix) {
			return empty, invalid
		}
		n, err := db.NominationProfile(ctx, id)
		if err != nil {
			return empty, unavailable
		}
		if n.ID == "" {
			return empty, invalid
		}
		return n, nil
	}
	switch c.Kind {
	case "telegram":
		login := strings.TrimPrefix(strings.ToLower(value), "@")
		if !telegramUsername.MatchString(login) {
			return empty, errors.New("Введите ник в Телеграме в формате @username без ссылок и пробелов")
		}
		if slices.Contains(domain.ExcludedViewers(c.Key), login) {
			return empty, errors.New("За этого участника нельзя голосовать в данной номинации")
		}
		return domain.Nominee{ID: prefix + login, Login: "@" + login}, nil
	case "plate":
		p := plate(value)
		if p == "" {
			return empty, errors.New("Введите номер в формате Х123ХХ77 или Х123ХХ777")
		}
		return domain.Nominee{ID: prefix + p, Login: p}, nil
	case "text", "car":
		count := utf8.RuneCountInString(value)
		if count < 2 || count > 120 || strings.Contains(value, "://") || strings.ContainsFunc(value, func(r rune) bool { return unicode.IsControl(r) || unicode.In(r, unicode.Cf) }) {
			if c.Kind == "car" {
				return empty, errors.New("Укажите машину в 2–120 символах без ссылок")
			}
			return empty, errors.New("Опишите событие в 2–120 символах без ссылок")
		}
		return domain.Nominee{ID: fmt.Sprintf("%s%x", prefix, sha256.Sum256([]byte(strings.ToLower(value)))), Login: value}, nil
	case "clip":
		ref := twitchReference("clip", value)
		if id != "" {
			var ok bool
			ref, ok = strings.CutPrefix(id, prefix)
			if !ok || !slug.MatchString(ref) {
				return empty, invalid
			}
			n, err := db.NominationProfile(ctx, id)
			if err != nil {
				return empty, unavailable
			}
			if n.ID == "" {
				return empty, invalid
			}
		}
		if ref == "" {
			return empty, errors.New("Нужна ссылка на клип Twitch")
		}
		clip, err := s.twitch.ClipByID(ctx, ref)
		if err != nil || clip.CreatedAt.IsZero() {
			return empty, errors.New("Не удалось проверить дату создания клипа на Twitch. Проверьте ссылку или попробуйте позже")
		}
		if !clipInRecap(clip.CreatedAt) {
			return empty, fmt.Errorf("В номинации «%s» принимаются только клипы, созданные в 2026 году по московскому времени", c.Title)
		}
		return domain.Nominee{ID: prefix + ref, Login: clip.Title, Avatar: clip.ThumbnailURL, URL: "https://clips.twitch.tv/" + ref, Channel: clip.BroadcasterName}, nil
	}
	return empty, invalid
}

func (s *Server) moreNominees(w http.ResponseWriter, r *http.Request) {
	c, valid := categoryByKey(r.PathValue("category"))
	offset, err := strconv.Atoi(r.URL.Query().Get("offset"))
	if !valid || err != nil || offset < 4 || offset > 2147483600 {
		w.WriteHeader(400)
		return
	}
	db, ok := s.store.(nominationStore)
	if !ok {
		w.WriteHeader(503)
		return
	}
	page, err := db.NominationPage(r.Context(), c.Key, offset)
	if err != nil {
		s.internalError(w, err)
		return
	}
	w.Header().Set("Cache-Control", "private, no-store")
	writeJSON(w, 200, page)
}

func (s *Server) streamerSuggestions(w http.ResponseWriter, r *http.Request) {
	actor := s.require(w, r, "vote")
	if actor == nil {
		return
	}
	db, ok := s.store.(nominationStore)
	if !ok || (!s.cfg.NominationsOpen && !domain.Can(actor.User.Role, "manage")) {
		w.WriteHeader(403)
		return
	}
	q := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("q")))
	if q != "" && !nomineeLogin.MatchString(q) {
		w.WriteHeader(400)
		return
	}
	items, err := db.StreamerSuggestions(r.Context(), q)
	if err != nil {
		s.internalError(w, err)
		return
	}
	w.Header().Set("Cache-Control", "private, no-store")
	writeJSON(w, 200, map[string]any{"data": items})
}
