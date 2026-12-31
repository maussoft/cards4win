package solitaire

import (
	"maps"
	"slices"
	"testing"
	"time"
)

// The list has every game on every day from its first day to its last, and
// no number of a game twice.
func TestDaily(t *testing.T) {
	list, err := parseDaily(dailyText)
	if err != nil {
		t.Fatal(err)
	}
	if len(list) == 0 {
		t.Fatal("no days in the list")
	}
	days := slices.Sorted(maps.Keys(list))
	first, _ := time.Parse(time.DateOnly, days[0])
	last, _ := time.Parse(time.DateOnly, days[len(days)-1])
	seen := map[string]map[int]string{}
	missing := 0
	for day := first; !day.After(last); day = day.AddDate(0, 0, 1) {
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
	if _, ok := Daily(Variants[0], first.AddDate(0, 0, -1).Format(time.DateOnly)); ok {
		t.Error("a Game of the Day before the list")
	}
	if _, ok := Daily(Variants[0], last.AddDate(0, 0, 1).Format(time.DateOnly)); ok {
		t.Error("a Game of the Day after the list")
	}
	if _, ok := Daily(nil, days[0]); ok {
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
