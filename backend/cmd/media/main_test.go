package main

import (
	"bytes"
	"encoding/json"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/ravshann/predlozhka/backend/internal/media"
)

func TestUploadAndRange(t *testing.T) {
	h := host{t.TempDir(), "https://ravshan.tv", strings.Repeat("x", 32), make(chan struct{}, 1)}
	grant := media.Grant{Action: "upload", Owner: "viewer", ID: strings.Repeat("a", 32), Expires: time.Now().Unix() + 60}
	token := media.Sign(h.secret, grant)
	put := func(token string, data []byte, size int64) *httptest.ResponseRecorder {
		r := httptest.NewRequest("PUT", "/upload?part=0&last=1", bytes.NewReader(data))
		r.ContentLength = size
		r.Header.Set("Authorization", "Bearer "+token)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		return w
	}
	if put(token, nil, media.MaxBytes+1).Code != 413 || put("invalid", nil, 2).Code != 403 {
		t.Fatal("request limits")
	}
	for _, app := range []string{"ffmpeg", "ffprobe"} {
		if _, err := exec.LookPath(app); err != nil {
			t.Skip(app + " unavailable")
		}
	}
	video := func(duration string) []byte {
		src := filepath.Join(t.TempDir(), "in.mp4")
		if output, err := exec.Command("ffmpeg", "-v", "error", "-f", "lavfi", "-i", "color=size=64x96:rate=1:duration="+duration, "-c:v", "libx264", src).CombinedOutput(); err != nil {
			t.Fatal(err, string(output))
		}
		data, err := os.ReadFile(src)
		if err != nil {
			t.Fatal(err)
		}
		return data
	}
	wait := func(token string) *httptest.ResponseRecorder {
		for deadline := time.Now().Add(20 * time.Second); time.Now().Before(deadline); {
			r := httptest.NewRequest("GET", "/upload/status", nil)
			r.Header.Set("Authorization", "Bearer "+token)
			w := httptest.NewRecorder()
			h.ServeHTTP(w, r)
			if w.Code != 202 {
				return w
			}
			time.Sleep(25 * time.Millisecond)
		}
		t.Fatal("processing timeout")
		return nil
	}
	data := video("2")
	w := put(token, data, int64(len(data)))
	if w.Code != 202 {
		t.Fatal(w.Code)
	}
	w = wait(token)
	if w.Code != 200 {
		t.Fatal(w.Code, w.Body.String())
	}
	if put(token, data, int64(len(data))).Code != 409 {
		t.Fatal("reused upload ticket")
	}
	var response struct{ Receipt string }
	json.Unmarshal(w.Body.Bytes(), &response)
	receipt, ok := media.Verify(h.secret, response.Receipt, "receipt")
	if !ok || receipt.Seconds != 2 || receipt.Owner != "viewer" {
		t.Fatal(receipt)
	}
	receipt.Action = "watch"
	watch := func() int {
		r := httptest.NewRequest("GET", "/watch?token="+media.Sign(h.secret, receipt), nil)
		r.Header.Set("Range", "bytes=0-9")
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		return w.Code
	}
	if watch() != 206 {
		t.Fatal("range missing")
	}
	path := filepath.Join(h.dir, grant.ID+".mp4")
	expired := time.Now().Add(-media.Retention)
	if err := os.Chtimes(path, expired, expired); err != nil {
		t.Fatal(err)
	}
	if watch() != 410 {
		t.Fatal("expired file accessible")
	}
	h.clean()
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatal("cleanup failed")
	}
	data = video("181")
	grant.ID = strings.Repeat("b", 32)
	token = media.Sign(h.secret, grant)
	if put(token, data, int64(len(data))).Code != 202 || wait(token).Code != 422 {
		t.Fatal("accepted overlong file")
	}
}

func TestChunkBoundaries(t *testing.T) {
	h := host{t.TempDir(), "https://ravshan.tv", strings.Repeat("x", 32), make(chan struct{}, 1)}
	g := media.Grant{Action: "upload", Owner: "viewer", ID: strings.Repeat("b", 32), Expires: time.Now().Unix() + 60}
	put := func(query string, n int) int {
		r := httptest.NewRequest("PUT", "/upload?"+query, bytes.NewReader(make([]byte, n)))
		r.ContentLength = -1
		r.Header.Set("Authorization", "Bearer "+media.Sign(h.secret, g))
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		return w.Code
	}
	if put("part=25&last=1", 1) != 400 || put("part=24", 1) != 400 || put("part=1", 1) != 409 || put("part=0", 1) != 400 || put("part=0", chunkBytes+1) != 413 {
		t.Fatal("accepted invalid chunk")
	}
	if put("part=0", chunkBytes) != 204 || put("part=0", chunkBytes) != 409 || put("part=1", chunkBytes) != 204 {
		t.Fatal("failed sequential upload")
	}
	path := filepath.Join(h.dir, g.ID+".part")
	if info, err := os.Stat(path); err != nil || info.Size() != 2*chunkBytes {
		t.Fatal("bad file length")
	}
	old := time.Now().Add(-2 * time.Hour)
	if err := os.Chtimes(path, old, old); err != nil {
		t.Fatal(err)
	}
	h.clean()
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatal("abandoned upload not cleaned")
	}
}
