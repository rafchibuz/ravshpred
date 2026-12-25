package httpapi

import (
	"context"
	"errors"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/ravshann/predlozhka/backend/internal/domain"
	"github.com/ravshann/predlozhka/backend/internal/media"
	"github.com/ravshann/predlozhka/backend/internal/store"
)

type uploadStore interface {
	ReserveUpload(context.Context, string, int) error
	SharedVideo(context.Context, string) (domain.RavshTOKItem, error)
	CanPreviewUpload(context.Context, string, string, bool) (bool, error)
}

func (s *Server) uploadRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/uploads", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		writeJSON(w, 200, map[string]bool{"enabled": s.mediaEnabled()})
	})
	mux.HandleFunc("GET /api/owner/uploads", s.manageUploads)
	mux.HandleFunc("PUT /api/owner/uploads/{user}", s.manageUploads)
	mux.HandleFunc("POST /api/uploads/ticket", s.uploadTicket)
	mux.HandleFunc("POST /api/uploads/submit", s.submitUpload)
	mux.HandleFunc("GET /api/uploads/preview/{id}", s.previewUpload)
	mux.HandleFunc("GET /api/shared/{code}", s.sharedVideo)
}

func (s *Server) mediaEnabled() bool {
	return s.cfg.MediaEnabled && len(s.cfg.MediaSecret) >= 32
}

func (s *Server) uploadTicket(w http.ResponseWriter, r *http.Request) {
	actor := s.require(w, r, "submit")
	if actor == nil {
		return
	}
	db, ok := s.store.(uploadStore)
	if !ok || !s.mediaEnabled() {
		writeError(w, 503, "disabled", "Видеосервер ещё не подключён")
		return
	}
	settings, err := s.store.GetSettings(r.Context())
	if err != nil {
		s.internalError(w, err)
		return
	}
	if err = db.ReserveUpload(r.Context(), actor.User.ID, settings.SubmissionDailyLimit); err != nil {
		s.uploadError(w, err)
		return
	}
	token := media.Sign(s.cfg.MediaSecret, media.Grant{Action: "upload", ID: randomToken(16), Owner: actor.User.ID, Expires: time.Now().Add(30 * time.Minute).Unix()})
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, 200, map[string]string{"url": "/video-storage/upload", "token": token})
}

func (s *Server) submitUpload(w http.ResponseWriter, r *http.Request) {
	actor := s.require(w, r, "submit")
	if actor == nil {
		return
	}
	var input struct{ Receipt, Title, Comment string }
	if !decodeJSON(w, r, &input) {
		return
	}
	g, ok := media.Verify(s.cfg.MediaSecret, input.Receipt, "receipt")
	if !s.mediaEnabled() || !ok || g.Owner != actor.User.ID || g.Seconds < 1 || g.Seconds > 180 || g.Bytes <= 0 || g.Bytes > media.MaxBytes {
		writeError(w, 400, "invalid", "Недействительное подтверждение загрузки")
		return
	}
	settings, err := s.store.GetSettings(r.Context())
	if err != nil {
		s.internalError(w, err)
		return
	}
	input.Title = strings.TrimSpace(input.Title)
	if input.Title == "" || len([]rune(input.Title)) > 160 || len([]rune(input.Comment)) > settings.CommentLimit {
		writeError(w, 400, "invalid", "Проверьте название и комментарий")
		return
	}
	categories, err := s.store.ListCategories(r.Context())
	if err != nil {
		s.internalError(w, err)
		return
	}
	for _, category := range categories {
		if category.Slug != "uncategorized" {
			continue
		}
		video, err := s.store.CreateSubmission(r.Context(), store.CreateSubmissionInput{
			AuthorID: actor.User.ID, ContentKind: "video", SourceType: "upload", CategoryID: category.ID,
			Title: input.Title, Comment: input.Comment, ChannelTitle: "Видео зрителя", DailyLimit: settings.SubmissionDailyLimit,
			SourceURL:       "/api/uploads/preview/" + g.ID,
			DurationSeconds: g.Seconds, Upload: &g,
		})
		if err != nil {
			s.uploadError(w, err)
			return
		}
		writeJSON(w, 201, map[string]any{"data": video})
		return
	}
	writeError(w, 503, "category", "Отсутствует системная категория")
}

func (s *Server) playback(id string) string {
	if !s.mediaEnabled() {
		return ""
	}
	// Round expiry for stable browser cache keys across short-lived feed requests.
	expiry := time.Now().Truncate(30 * time.Minute).Add(90 * time.Minute).Unix()
	return "/video-storage/watch?token=" + media.Sign(s.cfg.MediaSecret, media.Grant{Action: "watch", ID: id, Expires: expiry})
}

func (s *Server) previewUpload(w http.ResponseWriter, r *http.Request) {
	db, ok := s.store.(uploadStore)
	if !ok || !s.mediaEnabled() {
		http.NotFound(w, r)
		return
	}
	viewer := ""
	moderator := false
	if actor, err := s.actor(r); err == nil && actor != nil {
		viewer = actor.User.ID
		moderator = domain.Can(actor.User.Role, "moderate")
	}
	id := r.PathValue("id")
	allowed, err := db.CanPreviewUpload(r.Context(), id, viewer, moderator)
	if err != nil {
		s.internalError(w, err)
		return
	}
	if !allowed {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Cache-Control", "private, no-store")
	http.Redirect(w, r, s.playback(id), http.StatusFound)
}

var shareCode = regexp.MustCompile("^[A-Za-z0-9_-]{8}$")

func (s *Server) sharedVideo(w http.ResponseWriter, r *http.Request) {
	db, ok := s.store.(uploadStore)
	code := r.PathValue("code")
	if !ok || !shareCode.MatchString(code) {
		http.NotFound(w, r)
		return
	}
	item, err := db.SharedVideo(r.Context(), code)
	if err != nil {
		s.storeError(w, err)
		return
	}
	if item.Platform == "upload" {
		item.PlaybackURL = s.playback(item.ObjectID)
	}
	if item.PlaybackURL == "" {
		writeError(w, 503, "offline", "Видеосервер недоступен")
		return
	}
	w.Header().Set("Cache-Control", "private, no-store")
	writeJSON(w, 200, map[string]any{"data": map[string]string{"title": item.Title, "author": item.Author.Display, "url": item.PlaybackURL, "platform": item.Platform}})
}

type uploadManager interface {
	UploadHistory(context.Context, int) ([]domain.UploadRecord, error)
	SetUploadBlock(context.Context, string, string, bool) error
}

func (s *Server) manageUploads(w http.ResponseWriter, r *http.Request) {
	actor := s.require(w, r, "manage")
	if actor == nil {
		return
	}
	db, ok := s.store.(uploadManager)
	if !ok {
		w.WriteHeader(503)
		return
	}
	w.Header().Set("Cache-Control", "private, no-store")
	if r.Method == "PUT" {
		var input struct {
			Blocked *bool `json:"blocked"`
		}
		if !decodeJSON(w, r, &input) {
			return
		}
		user := r.PathValue("user")
		if input.Blocked == nil || len(user) != 36 {
			writeError(w, 400, "invalid", "Проверьте параметры")
			return
		}
		if err := db.SetUploadBlock(r.Context(), actor.User.ID, user, *input.Blocked); err != nil {
			s.storeError(w, err)
			return
		}
		w.WriteHeader(204)
		return
	}
	offset, err := strconv.Atoi(r.URL.Query().Get("offset"))
	if r.URL.Query().Get("offset") != "" && (err != nil || offset < 0) {
		writeError(w, 400, "invalid", "Неверная страница")
		return
	}
	items, err := db.UploadHistory(r.Context(), offset)
	if err != nil {
		s.internalError(w, err)
		return
	}
	writeJSON(w, 200, map[string]any{"data": items[:min(30, len(items))], "more": len(items) > 30})
}

func (s *Server) uploadError(w http.ResponseWriter, err error) {
	if errors.Is(err, store.ErrUploadBlocked) {
		writeError(w, 403, "upload_blocked", "Администратор ограничил загрузку файлов для вашей учётной записи")
		return
	}
	s.storeError(w, err)
}
