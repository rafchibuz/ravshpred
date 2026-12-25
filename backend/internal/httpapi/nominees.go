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
	"unicode"
	"unicode/utf8"

	"github.com/ravshann/predlozhka/backend/internal/domain"
)

var streamerPool = []string{"ravshann", "steel", "renatko", "tadzh", "dedadam", "beton011", "murobenzoo", "dankzlv", "vitollo_13", "blslan", "tengoone"}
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

func carOptions() []string {
	names := make([]string, 0, len(recapCars))
	for k := range recapCars {
		names = append(names, k)
	}
	slices.Sort(names)
	return names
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
	if id != "" {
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
	case "car":
		link, ok := recapCars[value]
		if !ok {
			return empty, invalid
		}
		return domain.Nominee{ID: prefix + value, Login: value, URL: link}, nil
	case "plate":
		p := plate(value)
		if p == "" {
			return empty, errors.New("Введите номер в формате Х123ХХ77 или Х123ХХ777")
		}
		return domain.Nominee{ID: prefix + p, Login: p}, nil
	case "text":
		count := utf8.RuneCountInString(value)
		if count < 2 || count > 120 || strings.Contains(value, "://") || strings.ContainsFunc(value, func(r rune) bool { return unicode.IsControl(r) || unicode.In(r, unicode.Cf) }) {
			return empty, errors.New("Опишите событие в 2–120 символах без ссылок")
		}
		return domain.Nominee{ID: fmt.Sprintf("%s%x", prefix, sha256.Sum256([]byte(strings.ToLower(value)))), Login: value}, nil
	case "clip", "vod":
		ref := twitchReference(c.Kind, value)
		if ref == "" {
			return empty, errors.New("Нужна ссылка на клип или запись Twitch из этой номинации")
		}
		n, err := db.NominationProfile(ctx, prefix+ref)
		if err != nil {
			return empty, unavailable
		}
		if n.ID != "" {
			return n, nil
		}
		start, end := domain.RecapWindow()
		wrongYear := errors.New("Выберите клип или запись эфира за 2026 год")
		if c.Kind == "clip" {
			clip, err := s.twitch.ClipByID(ctx, ref)
			if err != nil {
				return empty, errors.New("Twitch не вернул клип, проверьте ссылку")
			}
			if clip.CreatedAt.Before(start) || !clip.CreatedAt.Before(end) {
				return empty, wrongYear
			}
			return domain.Nominee{ID: prefix + ref, Login: clip.Title, Avatar: clip.ThumbnailURL, URL: "https://clips.twitch.tv/" + ref, Channel: clip.BroadcasterName}, nil
		}
		v, err := s.twitch.VideoByID(ctx, ref)
		if err != nil || v.ID != ref {
			return empty, errors.New("Twitch не вернул запись, проверьте ссылку")
		}
		if v.Type != "archive" || v.CreatedAt.Before(start) || !v.CreatedAt.Before(end) {
			return empty, wrongYear
		}
		thumb := strings.NewReplacer("%{width}", "320", "%{height}", "180").Replace(v.ThumbnailURL)
		return domain.Nominee{ID: prefix + ref, Login: v.Title, Avatar: thumb, URL: "https://www.twitch.tv/videos/" + ref, Channel: v.UserName}, nil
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
	w.Header().Set("Cache-Control", "public, max-age=10")
	writeJSON(w, 200, page)
}

func (s *Server) streamerSuggestions(w http.ResponseWriter, r *http.Request) {
	if s.require(w, r, "vote") == nil {
		return
	}
	db, ok := s.store.(nominationStore)
	if !ok || !s.cfg.NominationsOpen {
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
