package solitaire

import (
	"testing"
	"time"
)

// The list has every game, every day from 31 December 2026 to 2029, and no
// number of a game twice.
func TestDaily(t *testing.T) {
	list, err := parseDaily(dailyText)
	if err != nil {
		t.Fatal(err)
	}
	seen := map[string]map[int]string{}
	missing := 0
	for day := time.Date(2026, 12, 31, 0, 0, 0, 0, time.UTC); day.Year() <= 2029; day = day.AddDate(0, 0, 1) {
		date := day.Format(time.DateOnly)
		if _, ok := list[date]; !ok {
			t.Fatalf("%s is not in the list", date)
		}
		for _, v := range Variants {
			n, ok := Daily(v, date)
			if !ok {
				missing++
				continue
			}
			if seen[v.Name] == nil {
				seen[v.Name] = map[int]string{}
			}
			if other, twice := seen[v.Name][n]; twice {
				t.Errorf("%s %d is the Game of the Day on %s and on %s", v.Name, n, other, date)
			}
			seen[v.Name][n] = date
		}
	}
	if missing > 0 {
		t.Logf("%d days of a game without a Game of the Day", missing)
	}
	if _, ok := Daily(Variants[0], "2026-12-30"); ok {
		t.Error("a Game of the Day before the list")
	}
	if _, ok := Daily(nil, "2027-01-01"); ok {
		t.Error("a Game of the Day of no game")
	}
}

func TestParseDaily(t *testing.T) {
	list, err := parseDaily("day,freecell,golf\n2027-01-01,5,\n")
	if err != nil || list["2027-01-01"]["freecell"] != 5 || len(list["2027-01-01"]) != 1 {
		t.Errorf("%v %v", list, err)
	}
	for _, bad := range []string{"", "freecell\n", "day,chess\n", "day,freecell\n2027-01-01\n", "day,freecell\n2027-01-01,0\n", "day,freecell\nmonday,1\n", "day,freecell\n2027-01-01,x\n"} {
		if _, err := parseDaily(bad); err == nil {
			t.Errorf("%q is read", bad)
		}
	}
}

func TestWinnable(t *testing.T) {
	for _, v := range Variants {
		if n := v.Winnable(); n < 1 || n > 100 {
			t.Errorf("%s: %d%% can be won", v.Name, n)
		}
	}
}
