package daemon

import "time"

func nextDaily(now time.Time, clock string) time.Duration {
	v, _ := time.Parse("15:04", clock)
	today := now.UTC()
	next := time.Date(today.Year(), today.Month(), today.Day(), v.Hour(), v.Minute(), 0, 0, time.UTC)
	if !next.After(now) {
		next = next.Add(24 * time.Hour)
	}
	return next.Sub(now)
}
