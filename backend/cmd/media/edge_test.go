package main

import (
	"net/http/httptest"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/ravshann/predlozhka/backend/internal/media"
)

// The only substituted network hop is the VPC binding, mapped to a loopback server.
func TestWorkerAndUploader(t *testing.T) {
	for _, app := range []string{"node", "ffmpeg", "ffprobe"} {
		if _, err := exec.LookPath(app); err != nil {
			t.Skip(app + " unavailable")
		}
	}
	h := host{t.TempDir(), "https://ravshan.tv", strings.Repeat("x", 64), make(chan struct{}, 2)}
	srv := httptest.NewServer(h)
	defer srv.Close()
	ticket := func(action string) string {
		return media.Sign(h.secret, media.Grant{Action: action, ID: strings.Repeat("a", 32), Owner: "test", Expires: time.Now().Unix() + 120})
	}
	sample := filepath.Join(h.dir, "sample.mp4")
	if output, err := exec.Command("ffmpeg", "-v", "error", "-f", "lavfi", "-i", "color=size=64x96:rate=1:duration=2", "-c:v", "libx264", sample).CombinedOutput(); err != nil {
		t.Fatal(err, string(output))
	}
	script := filepath.Join("..", "..", "..", "tests", "media-integration.mjs")
	cmd := exec.Command("node", script, srv.URL, media.PublicKey(h.secret), ticket("upload"), ticket("watch"), ticket("check"), sample)
	if output, err := cmd.CombinedOutput(); err != nil {
		t.Fatal(err, string(output))
	}
}
