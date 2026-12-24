// The media host receives files directly. It has no database credentials.
package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"math"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/ravshann/predlozhka/backend/internal/media"
)

type host struct {
	dir, origin, secret string
	slots               chan struct{}
}

func main() {
	h := host{os.Getenv("MEDIA_ROOT"), os.Getenv("FRONTEND_URL"), os.Getenv("MEDIA_SECRET"), make(chan struct{}, 2)}
	if len(h.secret) < 32 || h.origin == "" || h.dir == "" {
		log.Fatal("Configure MEDIA_ROOT, FRONTEND_URL and MEDIA_SECRET")
	}
	if err := os.MkdirAll(h.dir, 0700); err != nil {
		log.Fatal(err)
	}
	h.clean()
	go func() {
		for range time.Tick(time.Hour) {
			h.clean()
		}
	}()
	srv := http.Server{Addr: ":8090", Handler: h, ReadHeaderTimeout: 10 * time.Second, ReadTimeout: 12 * time.Minute, WriteTimeout: 25 * time.Minute, IdleTimeout: 60 * time.Second, MaxHeaderBytes: 16384}
	log.Fatal(srv.ListenAndServe())
}

var owned = regexp.MustCompile(`^[a-f0-9]{32}\.(mp4|part|tmp|used)$`)

func (h host) clean() {
	entries, err := os.ReadDir(h.dir)
	if err != nil {
		log.Print(err)
		return
	}
	for _, entry := range entries {
		if !owned.MatchString(entry.Name()) || !entry.Type().IsRegular() {
			continue
		}
		ttl := time.Hour
		if strings.HasSuffix(entry.Name(), ".mp4") {
			ttl = media.Retention
		}
		if info, err := entry.Info(); err == nil && time.Since(info.ModTime()) >= ttl {
			if err := os.Remove(filepath.Join(h.dir, entry.Name())); err != nil {
				log.Print(err)
			}
		}
	}
}

func (h host) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Cache-Control", "no-store")
	if origin := r.Header.Get("Origin"); origin != "" {
		if origin != h.origin {
			http.Error(w, "Origin", 403)
			return
		}
		w.Header().Set("Access-Control-Allow-Origin", h.origin)
		w.Header().Set("Vary", "Origin")
		w.Header().Set("Access-Control-Allow-Headers", "Authorization, Content-Type")
		w.Header().Set("Access-Control-Allow-Methods", "PUT, GET, HEAD, OPTIONS")
		if r.Method == "OPTIONS" {
			w.WriteHeader(204)
			return
		}
	}
	switch {
	case r.Method == "GET" && r.URL.Path == "/health":
		w.WriteHeader(200)
	case r.Method == "PUT" && r.URL.Path == "/upload":
		h.upload(w, r)
	case (r.Method == "HEAD" || r.Method == "GET") && r.URL.Path == "/watch":
		g, ok := media.Verify(h.secret, r.URL.Query().Get("token"), "watch")
		if !ok {
			http.Error(w, "Expired", 403)
			return
		}
		file, err := os.Open(filepath.Join(h.dir, g.ID+".mp4"))
		if err != nil {
			http.NotFound(w, r)
			return
		}
		defer file.Close()
		info, err := file.Stat()
		if err != nil || time.Since(info.ModTime()) >= media.Retention {
			w.WriteHeader(410)
			return
		}
		left := min(g.Expires-time.Now().Unix(), int64(time.Until(info.ModTime().Add(media.Retention)).Seconds()), 3600)
		w.Header().Set("Cache-Control", fmt.Sprintf("private, max-age=%d", max(left, 0)))
		w.Header().Set("Content-Type", "video/mp4")
		http.ServeContent(w, r, "video.mp4", info.ModTime(), file)
	default:
		http.NotFound(w, r)
	}
}

func (h host) upload(w http.ResponseWriter, r *http.Request) {
	g, ok := media.Verify(h.secret, strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer "), "upload")
	if !ok || g.Owner == "" {
		http.Error(w, "Запросите новую загрузку", 403)
		return
	}
	if r.ContentLength > media.MaxBytes {
		http.Error(w, "Максимум 200 МБ", 413)
		return
	}
	select {
	case h.slots <- struct{}{}:
		defer func() { <-h.slots }()
	default:
		http.Error(w, "Сервер занят. Повторите позже", 503)
		return
	}
	base := filepath.Join(h.dir, g.ID)
	f, err := os.OpenFile(base+".used", os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		http.Error(w, "Загрузка уже использована", 409)
		return
	}
	f.Close()
	src, out := base+".part", base+".tmp"
	defer os.Remove(src)
	defer os.Remove(out)
	input, err := os.OpenFile(src, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		http.Error(w, "Ошибка хранилища", 507)
		return
	}
	n, err := io.Copy(input, http.MaxBytesReader(w, r.Body, media.MaxBytes))
	closeErr := input.Close()
	var tooLarge *http.MaxBytesError
	if errors.As(err, &tooLarge) {
		http.Error(w, "Максимум 200 МБ", 413)
		return
	}
	if err != nil || closeErr != nil || n == 0 {
		http.Error(w, "Файл не получен целиком", 400)
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Minute)
	defer cancel()
	if _, err := probe(ctx, src); err != nil {
		http.Error(w, "Нужен корректный видеофайл до 3 минут", 422)
		return
	}
	// Decode and normalize on the media server. Check the actual result as well as input metadata.
	cmd := exec.CommandContext(ctx, "ffmpeg", "-v", "error", "-nostdin", "-xerror", "-protocol_whitelist", "file", "-format_whitelist", "mov,matroska,webm", "-threads", "2", "-i", src,
		"-map", "0:V:0", "-map", "0:a:0?", "-map_metadata", "-1", "-map_chapters", "-1", "-t", "181",
		"-vf", "scale=w='min(iw,1280)':h='min(ih,1280)':force_original_aspect_ratio=decrease,scale=trunc(iw/2)*2:trunc(ih/2)*2,fps=30",
		"-c:v", "libx264", "-pix_fmt", "yuv420p", "-threads", "2", "-preset", "veryfast", "-crf", "23", "-maxrate", "5M", "-bufsize", "10M", "-c:a", "aac", "-ac", "2", "-b:a", "128k", "-movflags", "+faststart", "-f", "mp4", out)
	cmd.Env = []string{"PATH=" + os.Getenv("PATH"), "SystemRoot=" + os.Getenv("SystemRoot")}
	if err := cmd.Run(); err != nil {
		http.Error(w, "Не удалось обработать видео", 422)
		return
	}
	duration, err := probe(ctx, out)
	if err != nil {
		http.Error(w, "Видео повреждено или длиннее 3 минут", 422)
		return
	}
	info, err := os.Stat(out)
	if err != nil || info.Size() > media.MaxBytes || os.Rename(out, base+".mp4") != nil {
		http.Error(w, "Ошибка сохранения видео", 507)
		return
	}
	g.Action = "receipt"
	g.Created = info.ModTime().Unix()
	g.Expires = time.Now().Add(30 * time.Minute).Unix()
	g.Seconds = int(math.Ceil(duration))
	g.Bytes = info.Size()
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"receipt": media.Sign(h.secret, g)})
}

func probe(ctx context.Context, path string) (float64, error) {
	var data struct {
		Streams []struct{ Width, Height int }
		Format  struct{ Duration string }
	}
	cmd := exec.CommandContext(ctx, "ffprobe", "-v", "error", "-protocol_whitelist", "file", "-format_whitelist", "mov,matroska,webm",
		"-select_streams", "V:0", "-show_entries", "stream=width,height:format=duration", "-of", "json", path)
	cmd.Env = []string{"PATH=" + os.Getenv("PATH"), "SystemRoot=" + os.Getenv("SystemRoot")}
	output, err := cmd.Output()
	if err != nil || json.Unmarshal(output, &data) != nil || len(data.Streams) != 1 {
		return 0, errors.New("bad video")
	}
	stream := data.Streams[0]
	seconds, err := strconv.ParseFloat(data.Format.Duration, 64)
	if err != nil || !(seconds > 0 && seconds <= 180) || stream.Width < 2 || stream.Height < 2 || stream.Width > 4096 || stream.Height > 4096 {
		return 0, errors.New("video out of bounds")
	}
	return seconds, nil
}
