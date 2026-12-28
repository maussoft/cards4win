package solitaire

import "testing"

func TestDaily(t *testing.T) {
	for _, name := range dailyGames {
		if Find(name) == nil {
			t.Errorf("no game %q", name)
		}
	}
	// As acecardgames deals them.
	for day, want := range map[string]struct {
		name   string
		number int
	}{
		"2026-12-28": {"klondike-3", 214388},
		"2027-01-01": {"klondike-3", 535683},
		"2025-03-09": {"spider-1", 601224},
	} {
		v, n := Daily(day)
		if v == nil || v.Name != want.name || n != want.number {
			t.Errorf("%s: %v %d, want %v", day, v, n, want)
		}
	}
}
