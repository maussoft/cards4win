package main

import (
	"encoding/base64"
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
	to := fs.Int("to", 1000, "how many games, from game 1")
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

// The Game of the Day is a list, a line per day: the day, the game and its
// number, like "2027-01-01 klondike-3 880". Once a day is in the list it
// stays as it is, also when more games are won later: daily only adds the
// days that are not in the file yet.

func dailyCmd(fs *flag.FlagSet) func([]string) error {
	path := dbFlag(fs)
	first := fs.String("first", "2027-01-01", "the first `day`")
	last := fs.String("last", "2030-12-31", "the last `day`")
	from, to := rangeFlags(fs)
	out := fs.String("o", "daily.txt", "the `file` of the list; the days that are in it already stay as they are")
	return func([]string) error {
		start, err1 := time.Parse(time.DateOnly, *first)
		end, err2 := time.Parse(time.DateOnly, *last)
		if err1 != nil || err2 != nil || end.Before(start) {
			return fmt.Errorf("-first %s -last %s: give days like 2027-01-01, the first before the last", *first, *last)
		}
		days, err := readDaily(*out)
		if err != nil {
			return err
		}
		lists, err := winnableLists(*path, solitaire.Variants, *from, *to)
		if err != nil {
			return err
		}
		added, fallback := 0, 0
		for day := start; !day.After(end); day = day.AddDate(0, 0, 1) {
			date := day.Format(time.DateOnly)
			if _, ok := days[date]; ok {
				continue
			}
			v, number, won := daily(date, lists)
			days[date] = dailyGame{v.Name, number}
			added++
			if !won {
				fallback++
			}
		}
		dates := slices.Sorted(maps.Keys(days))
		if err := writeTo(*out, func(w io.Writer) error {
			for _, date := range dates {
				if _, err := fmt.Fprintf(w, "%s %s %d\n", date, days[date].name, days[date].number); err != nil {
					return err
				}
			}
			return nil
		}); err != nil {
			return err
		}
		fmt.Fprintf(os.Stderr, "%s: %d days, %d added, %d of them with a number that is not known to be won\n",
			*out, len(days), added, fallback)
		return nil
	}
}

type dailyGame struct {
	name   string
	number int
}

// readDaily reads a list of daily, or nothing when there is no file yet.
func readDaily(path string) (map[string]dailyGame, error) {
	days := map[string]dailyGame{}
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return days, nil
	}
	if err != nil {
		return nil, err
	}
	for i, line := range strings.Split(strings.TrimSpace(string(data)), "\n") {
		if line == "" {
			continue
		}
		fields := strings.Fields(line)
		var number int
		if len(fields) == 3 {
			number, err = strconv.Atoi(fields[2])
		}
		if _, perr := time.Parse(time.DateOnly, fields[0]); len(fields) != 3 || perr != nil || err != nil || solitaire.Find(fields[1]) == nil {
			return nil, fmt.Errorf("%s:%d: not a day, a game and a number: %q", path, i+1, line)
		}
		days[fields[0]] = dailyGame{fields[1], number}
	}
	return days, nil
}

// daily returns the Game of the Day of a day, and whether it can be won.
// The game is that of solitaire.Daily, so the games take turns as they
// did. The number of solitaire.Daily picks one of the games that can be
// won; when none of that game are known it stays as it is.
func daily(day string, lists map[string][]int) (*solitaire.Variant, int, bool) {
	v, number := solitaire.Daily(day)
	list := lists[v.Name]
	if len(list) == 0 {
		return v, number, false
	}
	return v, list[number%len(list)], true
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
