package postgres

import (
	"testing"
	"time"

	"github.com/ravshann/predlozhka/backend/internal/domain"
)

func TestRecapRefresh(t *testing.T) {
	start, end := domain.RecapWindow()
	for _, tc := range []struct {
		at, now time.Time
		want    bool
	}{
		{time.Time{}, start, true},
		{start, start.Add(23 * time.Hour), false},
		{start.Add(23 * time.Hour), start.Add(24 * time.Hour), true},
		{end.Add(-time.Hour), end, true},
		{end, end.AddDate(0, 1, 0), false},
	} {
		if recapDue(tc.at, tc.now) != tc.want {
			t.Errorf("%v at %v", tc.at, tc.now)
		}
	}
}
