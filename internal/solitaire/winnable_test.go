package solitaire

import "testing"

// Every variant has games that can be won, and the games of the day are
// among them.
func TestWinnableList(t *testing.T) {
	lists, err := parseWinnable(winnableText)
	if err != nil {
		t.Fatal(err)
	}
	for _, v := range Variants {
		w, ok := lists[v.Name]
		if !ok {
			t.Errorf("%s is not in the list", v.Name)
			continue
		}
		if w.count < 10000 {
			t.Errorf("%s: only %d games in the list", v.Name, w.count)
		}
	}
	days, err := parseDaily(dailyText)
	if err != nil {
		t.Fatal(err)
	}
	for day, games := range days {
		for name, n := range games {
			if !lists[name].has(n) {
				t.Errorf("%s %d, the Game of the Day on %s, is not in the list", name, n, day)
			}
		}
	}
	if lists["freecell"].has(11982) {
		t.Error("FreeCell 11982 cannot be won")
	}
}

func TestRandomNumber(t *testing.T) {
	for _, v := range Variants {
		seen := map[int]bool{}
		for range 1000 {
			n := v.RandomNumber()
			if !winnableLists()[v.Name].has(n) {
				t.Fatalf("%s %d is not a game that can be won", v.Name, n)
			}
			seen[n] = true
		}
		if len(seen) < 900 {
			t.Errorf("%s: only %d different games in 1000", v.Name, len(seen))
		}
	}
}

func TestParseWinnable(t *testing.T) {
	lists, err := parseWinnable("freecell 9 AQE=\n")
	if w := lists["freecell"]; err != nil || !w.has(1) || w.has(2) || !w.has(9) || w.has(0) || w.has(10) {
		t.Errorf("%v %v", lists, err)
	}
	for _, bad := range []string{"", "poker 8 AQ==", "freecell 8", "freecell x AQ==", "freecell 9 AQ==", "freecell 8 ?", "freecell 8 AA=="} {
		if _, err := parseWinnable(bad); err == nil {
			t.Errorf("%q is read", bad)
		}
	}
}
