package httpapi

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/ravshann/predlozhka/backend/internal/domain"
)

type nomineeAdminStub struct {
	stubStore
	calls int
}

func (s *nomineeAdminStub) ManagedNominees(context.Context, string, string, int) ([]domain.ManagedNominee, error) {
	s.calls++
	return []domain.ManagedNominee{}, nil
}
func (s *nomineeAdminStub) ModerateNominee(context.Context, string, string, string, bool) error {
	s.calls++
	return nil
}

func TestManageNominees(t *testing.T) {
	const change = `{"id":"42","label":"New","hidden":true}`
	for _, tc := range []struct {
		role         domain.Role
		method, body string
		csrf         bool
		status       int
	}{
		{"", "GET", "", false, 401},
		{domain.RoleModerator, "GET", "", false, 403},
		{domain.RoleModerator, "POST", change, true, 403},
		{domain.RoleUser, "POST", change, true, 403},
		{domain.RoleOwner, "POST", change, false, 403},
		{domain.RoleOwner, "POST", `{"id":"42"}`, true, 400},
		{domain.RoleOwner, "POST", change, true, 204},
		{domain.RoleOwner, "GET", "", false, 200},
	} {
		db := &nomineeAdminStub{stubStore: stubStore{sessionRole: tc.role}}
		r := httptest.NewRequest(tc.method, "/api/owner/year/nominees/viewer", strings.NewReader(tc.body))
		r.Header.Set("Content-Type", "application/json")
		r.AddCookie(&http.Cookie{Name: "test_session", Value: "session"})
		if tc.csrf {
			r.Header.Set("X-CSRF-Token", "csrf")
			r.AddCookie(&http.Cookie{Name: "test_session_csrf", Value: "csrf"})
		}
		w := httptest.NewRecorder()
		testServer(db).ServeHTTP(w, r)
		if w.Code != tc.status || (db.calls == 1) != (tc.status < 300) {
			t.Fatalf("%+v code=%d body=%s", tc, w.Code, w.Body.String())
		}
	}
}
