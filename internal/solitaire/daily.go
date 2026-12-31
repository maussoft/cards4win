package solitaire

import (
	_ "embed"
	"encoding/csv"
	"fmt"
	"strconv"
	"strings"
	"sync"
	"time"
)

// The Game of the Day is a list with a number for every game on every day,
// made by the solver (see solver/README.md): a game that can be won, and
// for a game no number twice. It is CSV: a row with "day" and the names of
// the games comes first, then a row per day with the day and a number for
// each game, or nothing when that game has none that day.
//
//go:embed daily.csv
var dailyText string

var (
	dailyOnce sync.Once
	dailyList map[string]map[string]int // by day, by game
)

// Daily returns the number of the Game of the Day of a game on a day,
// written like "2027-01-01", and whether there is one.
func Daily(v *Variant, day string) (int, bool) {
	dailyOnce.Do(func() {
		var err error
		if dailyList, err = parseDaily(dailyText); err != nil {
			panic(err) // the tests read the list
		}
	})
	if v == nil {
		return 0, false
	}
	n, ok := dailyList[day][v.Name]
	return n, ok
}

// parseDaily reads the list of the Game of the Day.
func parseDaily(text string) (map[string]map[string]int, error) {
	rows, err := csv.NewReader(strings.NewReader(text)).ReadAll()
	if err != nil {
		return nil, fmt.Errorf("daily.csv: %w", err)
	}
	if len(rows) == 0 || len(rows[0]) < 2 || rows[0][0] != "day" {
		return nil, fmt.Errorf("daily.csv:1: not the names of the games")
	}
	head := rows[0]
	for _, name := range head[1:] {
		if Find(name) == nil {
			return nil, fmt.Errorf("daily.csv:1: unknown game %q", name)
		}
	}
	list := map[string]map[string]int{}
	for i, row := range rows[1:] {
		if _, err := time.Parse(time.DateOnly, row[0]); err != nil {
			return nil, fmt.Errorf("daily.csv:%d: not a day: %q", i+2, row[0])
		}
		games := map[string]int{}
		for j, name := range head[1:] {
			if row[j+1] == "" {
				continue
			}
			n, err := strconv.Atoi(row[j+1])
			if err != nil || n < 1 || n > MaxNumber {
				return nil, fmt.Errorf("daily.csv:%d: not a game number: %q", i+2, row[j+1])
			}
			games[name] = n
		}
		list[row[0]] = games
	}
	return list, nil
}
