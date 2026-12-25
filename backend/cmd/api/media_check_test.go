package main

import (
	"net/http"
	"strings"
	"testing"

	"github.com/ravshann/predlozhka/backend/internal/media"
)

type checkTransport func(*http.Request) (*http.Response, error)

func (f checkTransport) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestCheckMedia(t *testing.T) {
	secret := strings.Repeat("x", 64)
	var previous string
	for _, mode := range []string{"ok", "stale", "unsigned", "redirect", "offline"} {
		calls := 0
		err := checkMedia(secret, checkTransport(func(r *http.Request) (*http.Response, error) {
			calls++
			g, valid := media.Verify(secret, strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer "), "check")
			if !valid || r.URL.String() != "https://ravshan.tv/video-storage/check" || r.Method != "GET" {
				t.Fatal("unexpected challenge")
			}
			res := &http.Response{StatusCode: 204, Header: make(http.Header)}
			switch mode {
			case "ok":
				g.Action = "ready"
				previous = media.Sign(secret, g)
				res.Header.Set("X-Media-Ready", previous)
			case "stale":
				res.Header.Set("X-Media-Ready", previous)
			case "redirect":
				res.StatusCode = 302
				res.Header.Set("Location", "https://example.invalid/")
			case "offline":
				res.StatusCode = 503
			}
			return res, nil
		}))
		if calls != 1 || (err == nil) != (mode == "ok") {
			t.Fatalf("%s: calls=%d err=%v", mode, calls, err)
		}
	}
}
