package httpapi

import (
	"fmt"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/ravshann/predlozhka/backend/internal/domain"
	"github.com/ravshann/predlozhka/backend/internal/twitch"
)

func TestRankedClips(t *testing.T) {
	start, end := domain.RecapWindow()
	items := []twitch.Clip{{ID: "old", CreatedAt: start.Add(-time.Second), ViewCount: 900}, {ID: "future", CreatedAt: end, ViewCount: 800}, {ID: "first", CreatedAt: start, ViewCount: 500}}
	items = append(items, items[2])
	for i := 0; i < 120; i++ {
		items = append(items, twitch.Clip{ID: fmt.Sprint(i), CreatedAt: end.Add(-time.Second), ViewCount: i})
	}
	got := rankedClips(items)
	if len(got) != 100 || got[0].ID != "first" || got[1].ViewCount != 119 || got[99].ViewCount != 21 {
		t.Fatal("wrong top 100")
	}
}

func TestYearClipChannels(t *testing.T) {
	s := &Server{}
	s.year.clips = map[string][]twitch.Clip{}
	for _, channel := range yearChannels {
		if _, exists := s.year.clips[channel]; exists {
			t.Fatal("duplicate", channel)
		}
		s.year.clips[channel] = []twitch.Clip{}
	}
	for _, channel := range append([]string{"unknown"}, yearChannels...) {
		r := httptest.NewRequest("GET", "/api/year/clips/"+channel, nil)
		r.SetPathValue("channel", channel)
		w := httptest.NewRecorder()
		s.yearClips(w, r)
		want := 200
		if channel == "unknown" {
			want = 400
		}
		if w.Code != want {
			t.Fatal(channel, w.Code)
		}
	}
}
