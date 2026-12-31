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

func TestDailyFill(t *testing.T) {
	vs := []*solitaire.Variant{solitaire.Find("freecell"), solitaire.Find("golf")}
	won := map[string][]int{"freecell": {1, 2, 3, 4, 5, 6}, "golf": {10, 20}}
	l := &dailyList{days: map[string]map[string]int{}}
	dates := []string{"2027-01-01", "2027-01-02", "2027-01-03"}
	added, missing := l.fill(dates, vs, won)
	if added != 5 || missing != 1 {
		t.Errorf("%d added, %d missing; want 5 and 1 (golf has two)", added, missing)
	}
	for _, g := range []string{"freecell", "golf"} {
		seen := map[int]bool{}
		for _, d := range dates {
			n := l.days[d][g]
			if n == 0 && g == "golf" && d == "2027-01-03" {
				continue // golf ran out
			}
			if n == 0 || seen[n] {
				t.Errorf("%s on %s: %d, twice or none", g, d, n)
			}
			seen[n] = true
		}
	}
	// What is in the list stays, also with more games won, and a missing
	// game is filled in when there is one.
	before := l.days["2027-01-02"]["freecell"]
	won["freecell"] = append(won["freecell"], 7, 8, 9)
	won["golf"] = append(won["golf"], 30)
	added, missing = l.fill(append(dates, "2027-01-04"), vs, won)
	if added != 2 || missing != 1 || l.days["2027-01-02"]["freecell"] != before || l.days["2027-01-03"]["golf"] != 30 {
		t.Errorf("%d added, %d missing, the day changed from %d to %d", added, missing, before, l.days["2027-01-02"]["freecell"])
	}
}

// A list that is written is read back the same.
func TestReadDaily(t *testing.T) {
	path := filepath.Join(t.TempDir(), "daily.csv")
	l, err := readDaily(path)
	if err != nil || len(l.days) != 0 {
		t.Fatalf("no file: %v %v", l, err)
	}
	vs := []*solitaire.Variant{solitaire.Find("freecell"), solitaire.Find("golf")}
	l.fill([]string{"2027-01-01", "2027-01-02"}, vs, map[string][]int{"freecell": {1, 2}, "golf": {3}})
	f, _ := os.Create(path)
	l.write(f)
	f.Close()
	back, err := readDaily(path)
	if err != nil || !slices.Equal(back.games, l.games) || len(back.days) != 2 || len(back.days["2027-01-01"])+len(back.days["2027-01-02"]) != 3 ||
		back.days["2027-01-02"]["golf"] != l.days["2027-01-02"]["golf"] {
		t.Errorf("%v %v", back, err)
	}
	for _, bad := range []string{"2027-01-01,freecell,1\n", "day,chess\n", "day,freecell\n2027-01-01\n", "day,freecell\n2027-01-01,x\n", "day,freecell\n2027-01-01,0\n"} {
		os.WriteFile(path, []byte(bad), 0o644)
		if _, err := readDaily(path); err == nil {
			t.Errorf("%q is read", bad)
		}
	}
}
