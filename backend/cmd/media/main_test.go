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
		r := httptest.NewRequest("PUT", "/upload", bytes.NewReader(data))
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
	data := video("2")
	w := put(token, data, int64(len(data)))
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
	if put(media.Sign(h.secret, grant), data, int64(len(data))).Code != 422 {
		t.Fatal("accepted overlong file")
	}
}
