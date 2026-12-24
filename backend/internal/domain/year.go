package domain

import "time"

var Moscow = time.FixedZone("MSK", 3*3600)

func RecapWindow() (time.Time, time.Time) {
	start := time.Date(2026, 1, 1, 0, 0, 0, 0, Moscow)
	return start, start.AddDate(1, 0, 0)
}
