package main

import (
	"context"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/ravshann/predlozhka/backend/internal/media"
)

// Exercise the same probe, encode and rename steps as viewer uploads before listening.
func (h host) selfTest() error {
	dir, err := os.MkdirTemp(h.dir, ".media-check-")
	if err != nil {
		return err
	}
	defer os.Remove(dir)
	base := filepath.Join(dir, "sample")
	defer os.Remove(base + ".part")
	defer os.Remove(base + ".mp4")
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	if err := exec.CommandContext(ctx, "ffmpeg", "-v", "error", "-nostdin", "-f", "lavfi", "-i", "color=size=64x96:rate=1:duration=1", "-threads", "1", "-c:v", "libx264", "-f", "mp4", base+".part").Run(); err != nil {
		return err
	}
	_, err = h.process(base, media.Grant{})
	return err
}

func (h host) check(w http.ResponseWriter, r *http.Request) {
	token, bearer := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
	g, ok := media.Verify(h.secret, token, "check")
	if !bearer || !ok {
		w.WriteHeader(403)
		return
	}
	file, err := os.CreateTemp(h.dir, ".write-check-")
	if err != nil {
		w.WriteHeader(507)
		return
	}
	_, writeErr := file.WriteString(g.ID)
	closeErr := file.Close()
	removeErr := os.Remove(file.Name())
	if writeErr != nil || closeErr != nil || removeErr != nil {
		w.WriteHeader(507)
		return
	}
	g.Action = "ready"
	w.Header().Set("X-Media-Ready", media.Sign(h.secret, g))
	w.WriteHeader(204)
}
