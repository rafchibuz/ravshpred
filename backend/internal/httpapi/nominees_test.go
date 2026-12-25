package httpapi

import (
	"context"
	"strings"
	"testing"
)

func TestRecapInputs(t *testing.T) {
	for raw, want := range map[string]string{"x123xx01": "Х123ХХ01", "х 123 хх 05": "Х123ХХ05", "X123XX777": "Х123ХХ777", "А001ОО77": "А001ОО77", "А000ОО77": "", "А111ОО00": "", "А111ОО077": "", "А111ОО7": "", "Ж123ВВ77": "", "X123XX7777": ""} {
		if got := plate(raw); got != want {
			t.Errorf("%s -> %s", raw, got)
		}
	}
	for raw, want := range map[string]string{"https://clips.twitch.tv/Slug-123?tt=1": "Slug-123", "https://www.twitch.tv/steel/clip/Test_12": "Test_12", "https://www.twitch.tv/videos/12": "", "https://example.org/clip/Test": "", "https://clips.twitch.tv.example.org/Test": "", "https://clips.twitch.tv/embed?clip=test": ""} {
		if got := twitchReference("clip", raw); got != want {
			t.Errorf("%s -> %s", raw, got)
		}
	}
	if twitchReference("vod", "https://www.twitch.tv/videos/123?t=20s") != "123" {
		t.Fatal("vod")
	}
	if len(streamerPool) != 11 || len(transferPool) != 4 || isPool("other") {
		t.Fatal("pool")
	}
	seen := map[string]bool{}
	for _, c := range categories2026 {
		if c.Hint == "" || seen[c.Key] || c.Kind == "" {
			t.Fatal(c)
		}
		seen[c.Key] = true
	}
	resolve := func(key, id, value string) string {
		c, _ := categoryByKey(key)
		n, err := (&Server{}).resolveNominee(context.Background(), nil, c, id, value)
		if err != nil {
			return ""
		}
		return n.ID
	}
	if resolve("transfer", "", "ravshann") != "" || resolve("transfer", "streamer:renatko", "") != "" || resolve("meme", "drama:other", "") != "" {
		t.Fatal("cross-category vote")
	}
	if resolve("drama", "", "один   день") != resolve("drama", "", "Один день") || resolve("drama", "", "Один день") == "" || resolve("drama", "", strings.Repeat("x", 121)) != "" {
		t.Fatal("text normalization")
	}
	car := resolve("car", "", "  Honda   NSX — Стил ")
	if car == "" || car != resolve("car", "", "honda nsx — стил") || car == resolve("car", "", "Honda NSX — Равшан") {
		t.Fatal("car suggestion normalization")
	}
	for _, bad := range []string{"  ", "x", "https://example.com", strings.Repeat("x", 121), "a\u200bb"} {
		if resolve("car", "", bad) != "" {
			t.Fatal("invalid car accepted", bad)
		}
	}
	if resolve("car", "meme:other", "") != "" {
		t.Fatal("cross-category car vote")
	}
}
