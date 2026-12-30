package main

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/maussoft/cards4win/internal/solitaire"
)

func TestPackBits(t *testing.T) {
	numbers := []int{1, 2, 3, 8, 9, 500, 999, 1000}
	line := "freecell 1000 " + packBits(numbers, 1000)
	name, back, err := unpackLine(line)
	if err != nil || name != "freecell" || !slices.Equal(back, numbers) {
		t.Errorf("%s: %s %v (%v)", line, name, back, err)
	}
	if got := len(packBits(nil, 1000)); got != 168 {
		t.Errorf("1000 games take %d characters, want 168", got)
	}
	for _, bad := range []string{"", "freecell 1000", "freecell 1000 !!", "freecell 16 AAAA", "freecell 0 "} {
		if _, _, err := unpackLine(bad); err == nil {
			t.Errorf("%q is read", bad)
		}
	}
}

func TestDaily(t *testing.T) {
	day := "2027-03-14"
	v, old := solitaire.Daily(day)
	// Without lists the day keeps the game of cards4win.
	if got, n, won := daily(day, nil); got != v || n != old || won {
		t.Errorf("without lists: %s %d %v, want %s %d", got.Name, n, won, v.Name, old)
	}
	lists := map[string][]int{v.Name: {7, 11, 42}}
	got, n, won := daily(day, lists)
	if got != v || !won || n != lists[v.Name][old%3] {
		t.Errorf("with a list: %s %d %v", got.Name, n, won)
	}
}

// A day that is in the list stays as it is.
func TestReadDaily(t *testing.T) {
	path := filepath.Join(t.TempDir(), "daily.txt")
	if days, err := readDaily(path); err != nil || len(days) != 0 {
		t.Fatalf("no file: %v %v", days, err)
	}
	os.WriteFile(path, []byte("2027-01-02 golf 5\n2027-01-01 freecell 7\n"), 0o644)
	days, err := readDaily(path)
	if err != nil || days["2027-01-01"] != (dailyGame{"freecell", 7}) || days["2027-01-02"] != (dailyGame{"golf", 5}) {
		t.Errorf("%v %v", days, err)
	}
	for _, bad := range []string{"2027-01-01 freecell\n", "2027-13-01 freecell 1\n", "2027-01-01 chess 1\n"} {
		os.WriteFile(path, []byte(bad), 0o644)
		if _, err := readDaily(path); err == nil {
			t.Errorf("%q is read", bad)
		}
	}
}
