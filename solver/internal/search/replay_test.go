package search

import (
	"bufio"
	"fmt"
	"os"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/maussoft/cards4win/internal/solitaire"
)

// TestReplayFC plays a way to win a deal of FreeCell that Freecell Solver
// found in our game, with our automatic moves, and tells for every move
// whether our rules allow it and whether the solver would think of it. With
// TRACE set it also tells the score of the game after every move, which
// shows where the score sends a search the wrong way. FCSOL is the output
// of "fc-solve -m" for the deal in DEAL; the deals have the numbers of
// Microsoft FreeCell in both. It is skipped unless FCSOL is set:
//
//	FCSOL=2788.txt DEAL=2788 TRACE=1 go test ./internal/search -run ReplayFC -v
func TestReplayFC(t *testing.T) {
	path := os.Getenv("FCSOL")
	if path == "" {
		t.Skip()
	}
	number, _ := strconv.Atoi(os.Getenv("DEAL"))
	v := solitaire.Find("freecell")
	g := solitaire.New(v, number)
	cols, cells := g.Of(solitaire.FreeKing), g.Of(solitaire.Free)
	// the state of fc-solve: card IDs
	var fcCol [8][]int
	var fcCell [4]int
	for i := range fcCell {
		fcCell[i] = -1
	}
	for i, c := range cols {
		for _, card := range g.Stacks[c].Cards {
			fcCol[i] = append(fcCol[i], card.ID)
		}
	}
	finish(g)
	where := func(id int) (stack, depth int) { // depth from the top, 0 is the top
		for i, s := range g.Stacks {
			for j, c := range s.Cards {
				if c.ID == id {
					return i, len(s.Cards) - 1 - j
				}
			}
		}
		return -1, 0
	}
	name := func(id int) string {
		for _, s := range g.Stacks {
			for _, c := range s.Cards {
				if c.ID == id {
					return fmt.Sprintf("%d%c", c.Rank, "CDHS"[c.Suit])
				}
			}
		}
		return "?"
	}
	re := regexp.MustCompile(`^Move (a|\d+) cards? from (stack|freecell) (\d+) to (the foundations|stack \d+|freecell \d+)`)
	f, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	n, illegal, unthought, skipped := 0, 0, 0, 0
	ply := 0
	fmt.Printf("  0 score %5d\n", score(g, 0, weights))
	for sc.Scan() {
		m := re.FindStringSubmatch(sc.Text())
		if m == nil {
			continue
		}
		n++
		amount := 1
		if m[1] != "a" {
			amount, _ = strconv.Atoi(m[1])
		}
		src, _ := strconv.Atoi(m[3])
		var ids []int
		if m[2] == "stack" {
			k := len(fcCol[src]) - amount
			ids = append(ids, fcCol[src][k:]...)
			fcCol[src] = fcCol[src][:k]
		} else {
			ids = []int{fcCell[src]}
			fcCell[src] = -1
		}
		target := -1 // our stack
		switch {
		case m[4] == "the foundations":
		case strings.HasPrefix(m[4], "stack "):
			j, _ := strconv.Atoi(m[4][6:])
			fcCol[j] = append(fcCol[j], ids...)
			target = cols[j]
		default:
			j, _ := strconv.Atoi(m[4][9:])
			fcCell[j] = ids[0]
			for _, c := range cells {
				if len(g.Stacks[c].Cards) == 0 {
					target = c
					break
				}
			}
		}
		// the cards that are not up yet in our game
		var left []int
		for _, id := range ids {
			if s, _ := where(id); !g.Stacks[s].Foundation {
				left = append(left, id)
			}
		}
		if len(left) == 0 {
			skipped++
			continue
		}
		source, depth := where(left[0])
		if depth != len(left)-1 {
			t.Fatalf("move %d: %s is not where it should be", n, name(left[0]))
		}
		if m[4] == "the foundations" {
			for _, a := range g.Of(solitaire.Ace) {
				if g.CanMove(source, 1, a) {
					target = a
				}
			}
		}
		if target < 0 || !g.CanMove(source, len(left), target) {
			illegal++
			fmt.Printf("move %3d: %-55s NOT ALLOWED by our rules (%d cards from %s)\n", n, sc.Text(), len(left), name(left[0]))
			t.FailNow()
		}
		want := solitaire.Move{Action: solitaire.Drag, Source: source, Amount: len(left), Target: target}
		found := false
		for _, c := range choices(g, false) {
			if c.Source == want.Source && c.Amount == want.Amount && (c.Target == want.Target || len(g.Stacks[c.Target].Cards) == 0 && len(g.Stacks[want.Target].Cards) == 0 && g.Stacks[c.Target].Kind == g.Stacks[want.Target].Kind) {
				found = true
			}
		}
		if !found {
			unthought++
			fmt.Printf("move %3d: %-55s allowed, but NOT a move the solver tries (%d cards from %s)\n", n, sc.Text(), len(left), name(left[0]))
		}
		g.Do(want)
		finish(g)
		if os.Getenv("TRACE") != "" {
			up, inCells, empty := 0, 0, 0
			for _, a := range g.Of(solitaire.Ace) {
				up += len(g.Stacks[a].Cards)
			}
			for _, c := range cells {
				inCells += len(g.Stacks[c].Cards)
			}
			for _, c := range cols {
				if len(g.Stacks[c].Cards) == 0 {
					empty++
				}
			}
			ply++
			fmt.Printf("%3d score %5d  up %2d cells %d empty %d  %s\n", ply, score(g, ply, weights), up, inCells, empty, sc.Text())
		}
	}
	fmt.Printf("deal %d: %d moves of fc-solve, %d already made by our automatic moves, %d not allowed, %d not tried by the solver, won=%v\n", number, n, skipped, illegal, unthought, g.Won)
}
