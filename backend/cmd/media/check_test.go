package main

import (
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/ravshann/predlozhka/backend/internal/media"
)

func TestMediaReadiness(t *testing.T) {
	h := host{t.TempDir(), "https://ravshan.tv", strings.Repeat("x", 64), make(chan struct{}, 2)}
	g := media.Grant{Action: "check", ID: strings.Repeat("a", 32), Expires: time.Now().Unix() + 60}
	check := func(h host, token string) *httptest.ResponseRecorder {
		r := httptest.NewRequest("GET", "/check", nil)
		r.Header.Set("Authorization", "Bearer "+token)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		return w
	}
	token := media.Sign(h.secret, g)
	w := check(h, token)
	ack, ok := media.Verify(h.secret, w.Header().Get("X-Media-Ready"), "ready")
	if !ok || ack.ID != g.ID || w.Code != 204 || w.Body.Len() != 0 || check(h, "").Code != 403 {
		t.Fatal("readiness acknowledgement")
	}
	missing := h
	missing.dir = filepath.Join(h.dir, "missing")
	if missing.selfTest() == nil {
		t.Fatal("unexpected directory creation")
	}
	if check(missing, token).Code != 507 {
		t.Fatal("missing storage accepted")
	}
	for _, app := range []string{"ffmpeg", "ffprobe"} {
		if _, err := exec.LookPath(app); err != nil {
			t.Skip(app + " unavailable")
		}
	}
	if err := h.selfTest(); err != nil {
		t.Fatal(err)
	}
	if files, err := os.ReadDir(h.dir); err != nil || len(files) != 0 {
		t.Fatal("unexpected files after checks")
	}
}
