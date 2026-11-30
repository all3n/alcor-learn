package learning

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestBucketByDay(t *testing.T) {
	loc := time.FixedZone("CST", 8*3600)
	from := time.Date(2026, 11, 28, 0, 0, 0, 0, loc)
	entries := []TimeEntry{
		{StudiedAt: time.Date(2026, 11, 28, 9, 0, 0, 0, loc), DurationMinutes: 30},
		// 2026-11-29 17:00 UTC is 2026-11-30 01:00 CST: must land on the 30th.
		{StudiedAt: time.Date(2026, 11, 29, 17, 0, 0, 0, time.UTC), DurationMinutes: 45},
		{StudiedAt: time.Date(2026, 11, 30, 20, 0, 0, 0, loc), DurationMinutes: 15},
	}
	cells := bucketByDay(entries, from, 3, loc)
	assert.Equal(t, []DailyMinutes{
		{Date: "2026-11-28", Minutes: 30, Count: 1},
		{Date: "2026-11-29", Minutes: 0, Count: 0},
		{Date: "2026-11-30", Minutes: 60, Count: 2},
	}, cells)
}

func TestStreak(t *testing.T) {
	c := func(counts ...int) []DailyMinutes {
		out := make([]DailyMinutes, len(counts))
		for i, n := range counts {
			out[i].Count = n
		}
		return out
	}
	assert.Equal(t, 3, streak(c(0, 1, 1, 1)))
	assert.Equal(t, 2, streak(c(1, 0, 1, 1, 0)), "today empty keeps yesterday's streak")
	assert.Equal(t, 0, streak(c(1, 0, 0)))
	assert.Equal(t, 0, streak(nil))
}

func TestDedupe(t *testing.T) {
	assert.Equal(t, []uint64{3, 1}, dedupe([]uint64{3, 0, 1, 3}))
}
