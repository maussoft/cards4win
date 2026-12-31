package main

import (
	"encoding/base64"
	"encoding/csv"
	"errors"
	"flag"
	"fmt"
	"io"
	"maps"
	"os"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/maussoft/cards4win/internal/solitaire"
)

// ---- pack ----

// A packed list of winnable games is a line per game: the name, how many
// games it covers from game 1, and a bitset of them in base64 (standard,
// with padding):
//
//	klondike-1 1000 <base64>
//
// Bit i, counted from the lowest bit of the first byte, is set when game
// i+1 can be won.

func packCmd(fs *flag.FlagSet) func([]string) error {
	path, games := dbFlag(fs), gamesFlag(fs)
	to := fs.Int("to", 2000, "how many games, from game 1")
	out := fs.String("o", "-", "the `file` to write, - is the standard output")
	return func([]string) error {
		vs, err := variants(*games)
		if err != nil {
			return err
		}
		if err := checkRange(1, *to); err != nil {
			return err
		}
		lists, err := winnableLists(*path, vs, 1, *to)
		if err != nil {
			return err
		}
		return writeTo(*out, func(w io.Writer) error {
			for _, v := range vs {
				if _, err := fmt.Fprintf(w, "%s %d %s\n", v.Name, *to, packBits(lists[v.Name], *to)); err != nil {
					return err
				}
			}
			return nil
		})
	}
}

// packBits writes sorted numbers from 1 to count as a bitset in base64.
func packBits(numbers []int, count int) string {
	bits := make([]byte, (count+7)/8)
	for _, n := range numbers {
		if n >= 1 && n <= count {
			bits[(n-1)/8] |= 1 << ((n - 1) % 8)
		}
	}
	return base64.StdEncoding.EncodeToString(bits)
}

// unpackLine reads a line of pack back: the name and the numbers.
func unpackLine(line string) (string, []int, error) {
	fields := strings.Fields(line)
	if len(fields) != 3 {
		return "", nil, fmt.Errorf("not a packed line: %q", line)
	}
	count, err1 := strconv.Atoi(fields[1])
	bits, err2 := base64.StdEncoding.DecodeString(fields[2])
	if err1 != nil || err2 != nil || count < 1 || len(bits) != (count+7)/8 {
		return "", nil, fmt.Errorf("not a packed line: %q", line)
	}
	var numbers []int
	for i := range count {
		if bits[i/8]&(1<<(i%8)) != 0 {
			numbers = append(numbers, i+1)
		}
	}
	return fields[0], numbers, nil
}

// winnableLists returns the numbers of the games that were won, by variant.
func winnableLists(path string, vs []*solitaire.Variant, from, to int) (map[string][]int, error) {
	d, err := openDB(path)
	if err != nil {
		return nil, err
	}
	defer d.Close()
	rows, err := d.games(names(vs), from, to, true)
	if err != nil {
		return nil, err
	}
	lists := map[string][]int{}
	for _, r := range rows {
		lists[r.Variant] = append(lists[r.Variant], r.Number)
	}
	return lists, nil
}

// ---- daily ----

// The Game of the Day is a list with a game for every day and every kind
// of game, as CSV: a row with "day" and the names of the games, and then a
// row per day with the day and a number for each of them:
//
//	day,klondike-1,klondike-3,pas-seul,...
//	2027-01-01,412,77,1630,...
//
// The number of a game is one that can be won, and no number of a game
// comes back on another day. When no game is left that can be won the day
// has nothing for that game: there is no Game of the Day then, and the
// calendar does not offer the day. Once a number is in the list it stays
// as it is, also when more games are won later: daily only fills in what
// is missing, the empty fields as well.

func dailyCmd(fs *flag.FlagSet) func([]string) error {
	path := dbFlag(fs)
	first := fs.String("first", "", "the first `day`; by default the first day in the list, or today")
	last := fs.String("last", "", "the last `day`; by default the last day in the list")
	to := fs.Int("to", solitaire.MaxNumber, "pick from the games won up to this `number`")
	out := fs.String("o", "../internal/solitaire/daily.csv", "the `file` of the list; what is in it already stays as it is")
	return func([]string) error {
		list, err := readDaily(*out)
		if err != nil {
			return err
		}
		days := slices.Sorted(maps.Keys(list.days))
		if *first == "" {
			*first = time.Now().Format(time.DateOnly)
			if len(days) > 0 {
				*first = days[0]
			}
		}
		if *last == "" && len(days) > 0 {
			*last = days[len(days)-1]
		}
		start, err1 := time.Parse(time.DateOnly, *first)
		end, err2 := time.Parse(time.DateOnly, *last)
		if err1 != nil || err2 != nil || end.Before(start) {
			return fmt.Errorf("-first %q -last %q: give days like %s, the first before the last", *first, *last, time.Now().Format(time.DateOnly))
		}
		won, err := winnableLists(*path, solitaire.Variants, 1, *to)
		if err != nil {
			return err
		}
		var dates []string
		for day := start; !day.After(end); day = day.AddDate(0, 0, 1) {
			dates = append(dates, day.Format(time.DateOnly))
		}
		added, missing := list.fill(dates, solitaire.Variants, won)
		if err := writeTo(*out, list.write); err != nil {
			return err
		}
		fmt.Fprintf(os.Stderr, "%s: %d days, %d games added, %d missing (no game left that can be won)\n",
			*out, len(list.days), added, missing)
		return nil
	}
}

// dailyList is the Game of the Day: by day, by game, a number. A game
// that is not in the map of a day has none that day.
type dailyList struct {
	games []string
	days  map[string]map[string]int
}

// fill gives every game a number on every day that has none: one that can
// be won and is not on another day, picked by a hash of the day and the
// game. When no game is left that can be won, the day stays without one.
// It returns how many numbers were added, and how many are missing.
func (l *dailyList) fill(dates []string, vs []*solitaire.Variant, won map[string][]int) (added, missing int) {
	for _, v := range vs {
		if !slices.Contains(l.games, v.Name) {
			l.games = append(l.games, v.Name)
		}
	}
	for _, v := range vs {
		used := map[int]bool{}
		for _, games := range l.days {
			if n := games[v.Name]; n > 0 {
				used[n] = true
			}
		}
		var free []int // the games that can be won and are on no day yet
		for _, n := range won[v.Name] {
			if !used[n] {
				free = append(free, n)
			}
		}
		for _, date := range dates {
			games := l.days[date]
			if games == nil {
				games = map[string]int{}
				l.days[date] = games
			}
			if games[v.Name] > 0 {
				continue
			}
			if len(free) == 0 {
				missing++
				continue
			}
			i := int(dayHash(date, v.Name) % uint32(len(free)))
			games[v.Name] = free[i]
			free = slices.Delete(free, i, i+1)
			added++
		}
	}
	return added, missing
}

// dayHash is FNV-1a of the day and the name of a game.
func dayHash(date, game string) uint32 {
	h := uint32(2166136261)
	for _, b := range []byte(date + " " + game) {
		h = (h ^ uint32(b)) * 16777619
	}
	return h
}

func (l *dailyList) write(w io.Writer) error {
	c := csv.NewWriter(w)
	c.Write(append([]string{"day"}, l.games...))
	for _, date := range slices.Sorted(maps.Keys(l.days)) {
		row := []string{date}
		for _, g := range l.games {
			if n := l.days[date][g]; n > 0 {
				row = append(row, strconv.Itoa(n))
			} else {
				row = append(row, "")
			}
		}
		c.Write(row)
	}
	c.Flush()
	return c.Error()
}

// readDaily reads a list of daily, or an empty one when there is no file.
func readDaily(path string) (*dailyList, error) {
	l := &dailyList{days: map[string]map[string]int{}}
	f, err := os.Open(path)
	if errors.Is(err, os.ErrNotExist) {
		return l, nil
	}
	if err != nil {
		return nil, err
	}
	defer f.Close()
	rows, err := csv.NewReader(f).ReadAll()
	if err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	if len(rows) == 0 || len(rows[0]) < 2 || rows[0][0] != "day" {
		return nil, fmt.Errorf("%s:1: not the names of the games", path)
	}
	for _, g := range rows[0][1:] {
		if solitaire.Find(g) == nil {
			return nil, fmt.Errorf("%s:1: unknown game %q", path, g)
		}
	}
	l.games = rows[0][1:]
	for i, row := range rows[1:] {
		if _, err := time.Parse(time.DateOnly, row[0]); err != nil {
			return nil, fmt.Errorf("%s:%d: not a day: %q", path, i+2, row[0])
		}
		games := map[string]int{}
		for j, g := range l.games {
			if row[j+1] == "" {
				continue // no game that day
			}
			n, err := strconv.Atoi(row[j+1])
			if err != nil || n < 1 || n > solitaire.MaxNumber {
				return nil, fmt.Errorf("%s:%d: not a game number: %q", path, i+2, row[j+1])
			}
			games[g] = n
		}
		l.days[row[0]] = games
	}
	return l, nil
}

// writeTo writes to a file, or to the standard output for "-".
func writeTo(path string, write func(io.Writer) error) error {
	if path == "-" {
		w := bufferedStdout()
		if err := write(w); err != nil {
			return err
		}
		return w.Flush()
	}
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	if err := write(f); err != nil {
		f.Close()
		return err
	}
	return errors.Join(f.Close())
}
