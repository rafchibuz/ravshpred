package httpapi

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/ravshann/predlozhka/backend/internal/config"
	"github.com/ravshann/predlozhka/backend/internal/domain"
	"github.com/ravshann/predlozhka/backend/internal/media"
)

type uploadStub struct{ stubStore }

func (*uploadStub) ReserveUpload(context.Context, string, int) error { return nil }
func (*uploadStub) SharedVideo(context.Context, string) (domain.RavshTOKItem, error) {
	return domain.RavshTOKItem{}, nil
}
func (*uploadStub) CanPreviewUpload(context.Context, string, string, bool) (bool, error) {
	return false, nil
}

func TestUploadReceipt(t *testing.T) {
	db := &uploadStub{stubStore{sessionRole: domain.RoleUser, categories: []domain.Category{{ID: "default", Slug: "uncategorized"}}}}
	cfg := config.Config{SessionCookieName: "test_session", MediaSecret: strings.Repeat("x", 32), MediaURL: "https://media.example.org", BaseURL: "https://example.org"}
	h := New(cfg, db, stubYouTube{}, nil).Handler()
	call := func(path, body string, authenticated bool) *httptest.ResponseRecorder {
		r := httptest.NewRequest("POST", "/api/uploads/"+path, strings.NewReader(body))
		if authenticated {
			r.Header.Set("X-CSRF-Token", "csrf")
			r.AddCookie(&http.Cookie{Name: "test_session", Value: "test"})
			r.AddCookie(&http.Cookie{Name: "test_session_csrf", Value: "csrf"})
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		return w
	}
	if call("ticket", "", false).Code != 401 {
		t.Fatal("guest ticket")
	}
	w := call("ticket", "", true)
	var result struct{ Token, URL string }
	if json.Unmarshal(w.Body.Bytes(), &result) != nil || result.URL != cfg.MediaURL+"/upload" {
		t.Fatal(w.Code)
	}
	g, ok := media.Verify(cfg.MediaSecret, result.Token, "upload")
	if !ok {
		t.Fatal("bad grant")
	}
	submit := func(g media.Grant) int {
		return call("submit", fmt.Sprintf(`{"receipt":"%s","comment":"","title":"test"}`, media.Sign(cfg.MediaSecret, g)), true).Code
	}
	if submit(g) != 400 {
		t.Fatal("ticket accepted as receipt")
	}
	g.Action = "receipt"
	g.Created = time.Now().Unix()
	g.Bytes = media.MaxBytes
	g.Seconds = 180
	other := g
	other.Owner = "other"
	if submit(other) != 400 || db.createdInput != nil {
		t.Fatal("wrong owner")
	}
	if submit(g) != 201 || db.createdInput.Upload.ID != g.ID || db.createdInput.SourceType != "upload" || db.createdInput.DailyLimit != 5 {
		t.Fatal("valid upload rejected")
	}
}
