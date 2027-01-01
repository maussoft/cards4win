package solitaire

import (
	_ "embed"
	"encoding/base64"
	"fmt"
	"math/rand/v2"
	"strconv"
	"strings"
	"sync"
)

// The games that the solver won, a line per variant: the name, how many
// games it covers from game 1, and a bitset of them in base64, in which bit
// i, from the lowest bit of the first byte, is set when game i+1 can be won.
// "solver pack" writes it (see solver/README.md).
//
//go:embed winnable.txt
var winnableText string

// winnableGames are the games that the solver won, of a variant.
type winnableGames struct {
	count int // games 1 to count are covered
	bits  []byte
}

func (w winnableGames) has(number int) bool {
	return number >= 1 && number <= w.count && w.bits[(number-1)/8]&(1<<((number-1)%8)) != 0
}

var winnableLists = sync.OnceValue(func() map[string]winnableGames {
	lists, err := parseWinnable(winnableText)
	if err != nil {
		panic(err) // the tests read the list
	}
	return lists
})

// RandomNumber picks the number of a new game: one that can be won.
func (v *Variant) RandomNumber() int {
	w, ok := winnableLists()[v.Name]
	if !ok {
		return 1 + rand.IntN(MaxNumber)
	}
	for {
		if n := 1 + rand.IntN(w.count); w.has(n) {
			return n
		}
	}
}

// parseWinnable reads the list of the games that can be won.
func parseWinnable(text string) (map[string]winnableGames, error) {
	lists := map[string]winnableGames{}
	for i, line := range strings.Split(strings.TrimSpace(text), "\n") {
		fields := strings.Fields(line)
		if len(fields) != 3 || Find(fields[0]) == nil {
			return nil, fmt.Errorf("winnable.txt:%d: not the games of a variant", i+1)
		}
		w := winnableGames{}
		var err error
		if w.count, err = strconv.Atoi(fields[1]); err != nil || w.count < 1 || w.count > MaxNumber {
			return nil, fmt.Errorf("winnable.txt:%d: not a number of games: %q", i+1, fields[1])
		}
		if w.bits, err = base64.StdEncoding.DecodeString(fields[2]); err != nil || len(w.bits) != (w.count+7)/8 {
			return nil, fmt.Errorf("winnable.txt:%d: not a bitset of %d games", i+1, w.count)
		}
		won := false
		for n := 1; n <= w.count && !won; n++ {
			won = w.has(n)
		}
		if !won {
			return nil, fmt.Errorf("winnable.txt:%d: no game that can be won", i+1)
		}
		lists[fields[0]] = w
	}
	return lists, nil
}
