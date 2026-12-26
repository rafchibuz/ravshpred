package httpapi

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/ravshann/predlozhka/backend/internal/domain"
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
	if c, ok := categoryByKey("fart"); !ok || c.Kind != "clip" || resolve("fart", "clip:Example", "") != "" || resolve("clip", "fart:Example", "") != "" {
		t.Fatal("clip categories must use separate ballots")
	}
	for _, key := range []string{"female-viewer", "nickname", "breakthrough", "outcast", "sycophant"} {
		if c, ok := categoryByKey(key); !ok || c.Kind != "viewer" {
			t.Fatal("expected viewer picker", key)
		}
	}
	if resolve("viewer-telegram", "", " @Chat_Name ") != "viewer-telegram:chat_name" ||
		resolve("viewer-telegram", "", "chat_name") != "viewer-telegram:chat_name" {
		t.Fatal("telegram username normalization")
	}
	for _, invalid := range []string{"@", "@@name", "two words", "https://t.me/example", "@Steel", "ANARABDULLAEV", strings.Repeat("a", 33)} {
		if resolve("viewer-telegram", "", invalid) != "" {
			t.Fatal("invalid telegram nomination", invalid)
		}
	}
	project := resolve("project", "", "Выживание Стаи")
	if !strings.HasPrefix(project, "project:") || project != resolve("project", "", "выживание  стаи") || resolve("project", "meme:other", "") != "" {
		t.Fatal("project ballot must accept project names and reject other categories")
	}
	if resolve("viewer-word", "", "з***") == "" || resolve("viewer-word", "123", "") != "" {
		t.Fatal("viewer word must be a text ballot")
	}
	event := resolve("viewer-event", "", "Бунт в чате")
	if event == "" || event == resolve("drama", "", "Бунт в чате") || resolve("viewer-event", "123", "") != "" || resolve("drama", event, "") != "" {
		t.Fatal("viewer events must be separate from chatters and streamer events")
	}
	moment := "Чат сломал голосование"
	meme := resolve("viewer-meme", "", moment)
	if meme == "" || meme == resolve("meme", "", moment) || meme == resolve("viewer-event", "", moment) ||
		resolve("viewer-meme", "123", "") != "" || resolve("meme", meme, "") != "" {
		t.Fatal("viewer meme must be a separate event ballot")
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

type viewerBallotStub struct {
	nominationStore
}

func (viewerBallotStub) Chatter(_ context.Context, id string) (domain.Nominee, error) {
	return domain.Nominee{ID: id, Login: id, Avatar: "avatar"}, nil
}

func TestViewerBallotRules(t *testing.T) {
	for _, tc := range []struct {
		key, login string
		allowed    bool
	}{
		{"viewer", "Steel", false},
		{"sycophant", "Steel", false},
		{"donor", "ANARABDULLAEV", false},
		{"fail", "Ivathe", false},
		{"viewer", "ivathe", true},
		{"donor", "guest", true},
	} {
		c, ok := categoryByKey(tc.key)
		if !ok || c.Kind != "viewer" {
			t.Fatal(tc.key)
		}
		_, err := (&Server{}).resolveNominee(context.Background(), viewerBallotStub{}, c, tc.login, "")
		if (err == nil) != tc.allowed {
			t.Errorf("%+v: %v", tc, err)
		}
	}
	if _, ok := categoryByKey("vod"); ok {
		t.Fatal("vod is still open")
	}
}

func TestClipYearMoscow(t *testing.T) {
	start := time.Date(2025, 12, 31, 21, 0, 0, 0, time.UTC)
	end := start.AddDate(1, 0, 0)
	if clipInRecap(start.Add(-time.Second)) || !clipInRecap(start) || !clipInRecap(end.Add(-time.Second)) || clipInRecap(end) {
		t.Fatal("incorrect clip year boundary")
	}
}
