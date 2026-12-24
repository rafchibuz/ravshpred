package httpapi

import (
	"fmt"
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
