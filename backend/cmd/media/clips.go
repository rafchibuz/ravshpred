package main

import (
	"net/http"
	"os"
	"regexp"
	"strings"
)

// Public RavshTOK files live on a separate read-only mount. No directory
// listings, redirects or user-provided filesystem paths.
var clipPath = regexp.MustCompile(`^/media/ravshtok/v2/([a-f0-9]{32}\.(mp4|webp))$`)

func serveClip(w http.ResponseWriter, r *http.Request) {
	m := clipPath.FindStringSubmatch(r.URL.Path)
	dir := os.Getenv("RAVSHTOK_CLIPS")
	if dir == "" || m == nil || (r.Method != "GET" && r.Method != "HEAD") {
		http.NotFound(w, r)
		return
	}
	file, err := os.OpenInRoot(dir, m[1])
	if err != nil {
		http.NotFound(w, r)
		return
	}
	defer file.Close()
	info, err := file.Stat()
	if err != nil || !info.Mode().IsRegular() {
		http.NotFound(w, r)
		return
	}
	if strings.HasSuffix(m[1], ".webp") {
		w.Header().Set("Content-Type", "image/webp")
	} else {
		w.Header().Set("Content-Type", "video/mp4")
	}
	w.Header().Set("Cache-Control", "public, max-age=60")
	http.ServeContent(w, r, m[1], info.ModTime(), file)
}
