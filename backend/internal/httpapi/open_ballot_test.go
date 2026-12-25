package httpapi

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/ravshann/predlozhka/backend/internal/config"
	"github.com/ravshann/predlozhka/backend/internal/domain"
)

type openBallot struct {
	previewStore
	picked domain.Nominee
}

func (s *openBallot) Chatter(context.Context, string) (domain.Nominee, error) {
	return domain.Nominee{ID: "42", Login: "chat_user", Avatar: "avatar"}, nil
}
func (s *openBallot) Nominate(_ context.Context, voter, key string, n domain.Nominee, streamer bool) error {
	if !streamer && voter != "" && key == "viewer" {
		s.picked = n
	}
	return nil
}
func (s *openBallot) NominationLeaders(_ context.Context, list []domain.Nomination) error {
	for i, c := range list {
		if c.Key == "viewer" && s.picked.ID != "" {
			list[i].Total = 1
			list[i].Leaders = []domain.Nominee{s.picked}
		}
	}
	return nil
}
func TestOpenViewerVote(t *testing.T) {
	for _, role := range []domain.Role{"", domain.RoleUser} {
		db := &openBallot{}
		db.sessionRole = role
		h := New(config.Config{SessionCookieName: "test_session", NominationsOpen: true}, db, stubYouTube{}, nil).Handler()
		r := httptest.NewRequest("PUT", "/api/year/nominations/viewer", strings.NewReader(`{"id":"42"}`))
		r.Header.Set("Content-Type", "application/json")
		r.Header.Set("X-CSRF-Token", "csrf")
		r.AddCookie(&http.Cookie{Name: "test_session", Value: "session"})
		r.AddCookie(&http.Cookie{Name: "test_session_csrf", Value: "csrf"})
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if role == "" {
			if w.Code != 401 || db.picked.ID != "" {
				t.Fatal(w.Code, w.Body)
			}
		} else if w.Code != 200 || db.picked.ID != "42" || !strings.Contains(w.Body.String(), `"viewer":"42"`) || !strings.Contains(w.Body.String(), `"open":true`) {
			t.Fatal(w.Code, w.Body)
		}
	}
}
