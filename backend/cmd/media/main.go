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
	if len(os.Args) == 2 && os.Args[1] == "-public-key" {
		fmt.Println(media.PublicKey(h.secret))
		return
	}
	if err := h.selfTest(); err != nil {
		log.Fatal("media startup check failed, check /data, ffmpeg and ffprobe: ", err)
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

var owned = regexp.MustCompile(`^[a-f0-9]{32}\.(mp4|part|tmp|used|lock|result)$`)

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
	case strings.HasPrefix(r.URL.Path, "/media/ravshtok/v2/"):
		serveClip(w, r)
	case r.Method == "GET" && r.URL.Path == "/check":
		h.check(w, r)
	case r.Method == "GET" && r.URL.Path == "/health":
		w.WriteHeader(200)
	case (r.Method == "PUT" && r.URL.Path == "/upload") || (r.Method == "GET" && r.URL.Path == "/upload/status"):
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

const chunkBytes = 8 << 20

func (h host) upload(w http.ResponseWriter, r *http.Request) {
	token, bearer := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
	g, ok := media.Verify(h.secret, token, "upload")
	if !bearer || !ok || g.Owner == "" {
		http.Error(w, "Запросите новую загрузку", 403)
		return
	}
	base := filepath.Join(h.dir, g.ID)
	if r.Method == "GET" {
		if result, err := os.ReadFile(base + ".result"); err == nil {
			if len(result) == 0 {
				w.WriteHeader(422)
				return
			}
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(map[string]string{"receipt": string(result)})
		} else if _, err := os.Stat(base + ".used"); err == nil {
			w.WriteHeader(202)
		} else {
			w.WriteHeader(404)
		}
		return
	}
	if r.ContentLength > chunkBytes {
		w.WriteHeader(413)
		return
	}
	part, err := strconv.Atoi(r.URL.Query().Get("part"))
	last := r.URL.Query().Get("last") == "1"
	if err != nil || part < 0 || part >= media.MaxBytes/chunkBytes || (!last && part == media.MaxBytes/chunkBytes-1) {
		w.WriteHeader(400)
		return
	}
	// Serialize writes per ticket, even when two requests arrive together.
	lock, err := os.OpenFile(base+".lock", os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		w.WriteHeader(409)
		return
	}
	lock.Close()
	defer os.Remove(base + ".lock")
	if _, err := os.Stat(base + ".used"); !os.IsNotExist(err) {
		w.WriteHeader(409)
		return
	}
	select {
	case h.slots <- struct{}{}:
	default:
		w.WriteHeader(503)
		return
	}
	processing := false
	defer func() {
		if !processing {
			<-h.slots
		}
	}()
	src := base + ".part"
	input, err := os.OpenFile(src, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0600)
	if err != nil {
		w.WriteHeader(507)
		return
	}
	offset := int64(part) * chunkBytes
	if info, err := input.Stat(); err != nil || info.Size() != offset {
		input.Close()
		w.WriteHeader(409)
		return
	}
	n, err := io.Copy(input, http.MaxBytesReader(w, r.Body, chunkBytes))
	closeErr := input.Close()
	if err != nil || closeErr != nil || n == 0 || (!last && n != chunkBytes) {
		if os.Truncate(src, offset) != nil || closeErr != nil {
			w.WriteHeader(507)
			return
		}
		var tooLarge *http.MaxBytesError
		if errors.As(err, &tooLarge) {
			w.WriteHeader(413)
		} else {
			w.WriteHeader(400)
		}
		return
	}
	if !last {
		w.WriteHeader(204)
		return
	}
	if err := os.Rename(base+".lock", base+".used"); err != nil {
		w.WriteHeader(507)
		return
	}
	processing = true
	go func() {
		defer func() { <-h.slots }()
		receipt, err := h.process(base, g)
		if err != nil {
			log.Print(err)
		}
		// Publish only complete receipts. An empty result means processing failed.
		if err := os.WriteFile(base+".tmp", []byte(receipt), 0600); err != nil || os.Rename(base+".tmp", base+".result") != nil {
			log.Print("failed to publish upload result")
		}
	}()
	w.WriteHeader(202)
}

func (h host) process(base string, g media.Grant) (string, error) {
	src, out := base+".part", base+".tmp"
	defer os.Remove(src)
	defer os.Remove(out)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
	defer cancel()
	if _, err := probe(ctx, src); err != nil {
		return "", errors.New("Нужен корректный видеофайл до 3 минут")
	}
	// Decode and normalize on the media server. Check the actual result as well as input metadata.
	cmd := exec.CommandContext(ctx, "ffmpeg", "-v", "error", "-nostdin", "-filter_threads", "2", "-xerror", "-protocol_whitelist", "file", "-format_whitelist", "mov,matroska,webm", "-threads", "2", "-i", src,
		"-map", "0:V:0", "-map", "0:a:0?", "-map_metadata", "-1", "-map_chapters", "-1", "-t", "181",
		"-vf", "scale=w='min(iw,1280)':h='min(ih,1280)':force_original_aspect_ratio=decrease,scale=trunc(iw/2)*2:trunc(ih/2)*2,fps=30",
		"-c:v", "libx264", "-pix_fmt", "yuv420p", "-threads", "2", "-preset", "veryfast", "-crf", "23", "-maxrate", "5M", "-bufsize", "10M", "-c:a", "aac", "-ac", "2", "-b:a", "128k", "-movflags", "+faststart", "-f", "mp4", out)
	cmd.Env = []string{"PATH=" + os.Getenv("PATH"), "SystemRoot=" + os.Getenv("SystemRoot")}
	if err := cmd.Run(); err != nil {
		return "", errors.New("Не удалось обработать видео")
	}
	duration, err := probe(ctx, out)
	if err != nil {
		return "", errors.New("Видео повреждено или длиннее 3 минут")
	}
	info, err := os.Stat(out)
	if err != nil || info.Size() > media.MaxBytes || os.Rename(out, base+".mp4") != nil {
		return "", errors.New("Ошибка сохранения видео")
	}
	g.Action = "receipt"
	g.Created = info.ModTime().Unix()
	g.Expires = time.Now().Add(30 * time.Minute).Unix()
	g.Seconds = int(math.Ceil(duration))
	g.Bytes = info.Size()
	return media.Sign(h.secret, g), nil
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
