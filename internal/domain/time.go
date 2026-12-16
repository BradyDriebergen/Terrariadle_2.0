package domain

import (
	"fmt"
	"time"
)

// NextResetFunc returns the next reset time after `now`.
type NextResetFunc func(now time.Time) time.Time

func DailyAtMidnight(now time.Time) time.Time {
	return NextMidnight(now)
}

func Every(d time.Duration) NextResetFunc {
	if d <= 0 {
		panic(fmt.Sprintf("Every: non-positive interval %s", d))
	}

	return func(now time.Time) time.Time { return now.Truncate(d).Add(d) }
}

func NextMidnight(t time.Time) time.Time {
	// Midnight at the start of the next day in the same location.
	y, m, d := t.Date()
	loc := t.Location()
	return time.Date(y, m, d+1, 0, 0, 0, 0, loc)
}
