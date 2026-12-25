package httpapi

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/ravshann/predlozhka/backend/internal/domain"
)

type carAdminStub struct {
	stubStore
	calls int
}

func (s *carAdminStub) CarProposals(context.Context, string, int) ([]domain.CarProposal, error) {
	s.calls++
	return []domain.CarProposal{{Name: "Lada", Author: "private_user"}}, nil
}
func (s *carAdminStub) MergeCars(context.Context, string, string, string) error {
	s.calls++
	return nil
}

func TestCarAdmin(t *testing.T) {
	const pair = `{"from":"car:a","keep":"car:b"}`
	for _, tc := range []struct {
		role         domain.Role
		method, body string
		csrf         bool
		status       int
	}{
		{"", "GET", "", false, 401},
		{domain.RoleModerator, "GET", "", false, 403},
		{domain.RoleUser, "POST", pair, true, 403},
		{domain.RoleOwner, "POST", pair, false, 403},
		{domain.RoleOwner, "POST", `{"from":"car:a","keep":"car:a"}`, true, 400},
		{domain.RoleOwner, "POST", `{"from":"car:a","keep":"meme:b"}`, true, 400},
		{domain.RoleOwner, "POST", pair, true, 204},
		{domain.RoleOwner, "GET", "", false, 200},
	} {
		db := &carAdminStub{stubStore: stubStore{sessionRole: tc.role}}
		r := httptest.NewRequest(tc.method, "/api/owner/year/cars", strings.NewReader(tc.body))
		r.Header.Set("Content-Type", "application/json")
		r.AddCookie(&http.Cookie{Name: "test_session", Value: "session"})
		if tc.csrf {
			r.Header.Set("X-CSRF-Token", "csrf")
			r.AddCookie(&http.Cookie{Name: "test_session_csrf", Value: "csrf"})
		}
		w := httptest.NewRecorder()
		testServer(db).ServeHTTP(w, r)
		if w.Code != tc.status || (db.calls == 1) != (tc.status < 300) || (strings.Contains(w.Body.String(), "private_user") != (tc.status == 200)) {
			t.Fatalf("%+v code=%d body=%s", tc, w.Code, w.Body.String())
		}
	}
}
