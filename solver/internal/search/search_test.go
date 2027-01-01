package search

import (
	"context"
	"testing"
	"time"

	"github.com/maussoft/cards4win/internal/solitaire"
)

// Games that the solver wins fast: the way to win is short, it packs and
// unpacks to the same moves, and the moves win the game again.
func TestSolve(t *testing.T) {
	for name, number := range map[string]int{"freecell": 1, "eight-off": 1, "carpet": 1, "spider-1": 1, "spider-2": 3, "fortress": 2, "klondike-1": 1, "yukon": 1, "bakers-dozen": 1} {
		v := solitaire.Find(name)
		r := Solve(context.Background(), v, number, Options{Nodes: 50000})
		if r.Status != Won {
			t.Errorf("%s %d: %s after %d positions", name, number, r.Status, r.Nodes)
			continue
		}
		moves := PlayerMoves(r.Game)
		data, err := Encode(v, number, moves)
		if err != nil {
			t.Fatalf("%s %d: %v", name, number, err)
		}
		back, err := Decode(v, number, data)
		if err != nil || len(back) != len(moves) {
			t.Fatalf("%s %d: %d moves back of %d (%v)", name, number, len(back), len(moves), err)
		}
		for i := range back {
			if !same(back[i], moves[i]) {
				t.Fatalf("%s %d: move %d is %+v, not %+v", name, number, i+1, back[i], moves[i])
			}
		}
		if g, ok := Play(v, number, back); !ok || !g.Won {
			t.Errorf("%s %d: the moves do not win", name, number)
		}
		if parsed, err := solitaire.Parse(r.Game.String()); err != nil || !parsed.Won {
			t.Errorf("%s %d: cards4win does not read the won game back (%v)", name, number, err)
		}
		t.Logf("%s %d: %d moves in %d bytes, %d positions", name, number, len(moves), len(data), r.Nodes)
	}
}

// A detour, a card from one cell to another and back, is left out.
func TestCutLoops(t *testing.T) {
	v := solitaire.Find("freecell")
	r := Solve(context.Background(), v, 1, Options{Nodes: 50000})
	if r.Status != Won {
		t.Fatal(r.Status)
	}
	moves := PlayerMoves(r.Game)
	for k := range moves {
		g, _ := Play(v, 1, moves[:k])
		full, empty := -1, -1
		for _, i := range g.Of(solitaire.Free) {
			if len(g.Stacks[i].Cards) > 0 {
				full = i
			} else {
				empty = i
			}
		}
		if full < 0 || empty < 0 {
			continue
		}
		detour := []solitaire.Move{
			{Action: solitaire.Drag, Source: full, Amount: 1, Target: empty},
			{Action: solitaire.Drag, Source: empty, Amount: 1, Target: full},
		}
		long := append(append(append([]solitaire.Move(nil), moves[:k]...), detour...), moves[k:]...)
		if g, ok := Play(v, 1, long); !ok || !g.Won {
			t.Fatal("the moves with the detour do not win")
		}
		if got := cutLoops(v, 1, long, time.Time{}); len(got) != len(moves) {
			t.Errorf("%d moves after the cut, want %d", len(got), len(moves))
		}
		return
	}
	t.Fatal("no place for a detour")
}

// Making a way to win shorter stops at the deadline, with a game that is won.
func TestShortenDeadline(t *testing.T) {
	v := solitaire.Find("freecell")
	r := Solve(context.Background(), v, 2, Options{Nodes: 50000, Raw: true})
	if r.Status != Won {
		t.Fatal(r.Status)
	}
	found := len(PlayerMoves(r.Game))
	over := shorten(v, 2, r.Game, time.Now().Add(-time.Second))
	if n := len(PlayerMoves(over)); !over.Won || n != found {
		t.Errorf("after the deadline: won %v in %d moves, not %d", over.Won, n, found)
	}
	full := shorten(v, 2, r.Game, time.Time{})
	if n := len(PlayerMoves(full)); !full.Won || n >= found {
		t.Errorf("without a deadline: won %v in %d moves, found in %d", full.Won, n, found)
	}
}

func TestDecodeRejects(t *testing.T) {
	v := solitaire.Find("freecell")
	for _, data := range [][]byte{nil, {9}, {indexed, 0xff}, {indexed, 120}} {
		if _, err := Decode(v, 1, data); err == nil {
			t.Errorf("% x is read as moves", data)
		}
	}
}

// FreeCell 1941 has no way to win without a run that goes from one card to
// another that it fits on as well, and it takes long without a card that
// goes from a cell to an empty column: the solver must try both.
func TestCells(t *testing.T) {
	v := solitaire.Find("freecell")
	if r := Solve(context.Background(), v, 1941, Options{Nodes: 50000}); r.Status != Won {
		t.Errorf("freecell 1941: %s after %d positions", r.Status, r.Nodes)
	}
}
