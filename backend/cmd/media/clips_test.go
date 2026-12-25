package main

import (
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSocialReadOnlyMount(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("RAVSHTOK_CLIPS", dir)
	id := strings.Repeat("a", 32)
	if err := os.WriteFile(filepath.Join(dir, id+".mp4"), []byte("video"), 0600); err != nil {
		t.Fatal(err)
	}
	for _, test := range []struct {
		method, path string
		status       int
	}{
		{"GET", id + ".mp4", 206}, {"HEAD", id + ".mp4", 206}, {"PUT", id + ".mp4", 404},
		{"GET", "", 404}, {"GET", id + ".part", 404}, {"GET", "../" + id + ".mp4", 404},
	} {
		r := httptest.NewRequest(test.method, "/media/ravshtok/v2/"+test.path, nil)
		r.Header.Set("Range", "bytes=1-3")
		w := httptest.NewRecorder()
		host{}.ServeHTTP(w, r)
		if w.Code != test.status || w.Header().Get("Location") != "" || (test.method == "GET" && test.status == 206 && w.Body.String() != "ide") {
			t.Fatal(test, w)
		}
	}
}
