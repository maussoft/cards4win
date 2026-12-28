package solitaire

import (
	"container/heap"
	"testing"
)

// A player that looks for the moves that win a game, to test that games can
// be won from the first card to the last with the moves of the rules.

// spot is a game that the player has reached, and how good it looks.
type spot struct {
	moves []Move
	score int
}

type spots []spot

func (s spots) Len() int           { return len(s) }
func (s spots) Less(i, j int) bool { return s[i].score > s[j].score }
func (s spots) Swap(i, j int)      { s[i], s[j] = s[j], s[i] }
func (s *spots) Push(x any)        { *s = append(*s, x.(spot)) }
func (s *spots) Pop() any {
	old := *s
	x := old[len(old)-1]
	*s = old[:len(old)-1]
	return x
}

// looks is the key of a game for the player: games that look the same are
// the same to it, also when the cards came there another way.
func looks(g *Game) string {
	var b []byte
	for _, s := range g.Stacks {
		for _, c := range s.Cards {
			v := byte(c.Rank)<<3 | byte(c.Suit)<<1
			if c.Open {
				v |= 1
			}
			b = append(b, v)
		}
		b = append(b, 0xFF)
	}
	return string(b)
}

// score tells how good a game looks: cards that are done and columns that
// are empty are good, closed cards and cells in use are bad, and so is a
// long way to get there.
func score(g *Game) int {
	n := -len(g.Moves)
	for _, s := range g.Stacks {
		switch {
		case s.Foundation:
			n += 100 * len(s.Cards)
		case s.Kind == Free:
			n -= 8 * len(s.Cards)
		case s.Kind == Deck || s.Kind == Waste:
			n -= 2 * len(s.Cards)
		case len(s.Cards) == 0:
			n += 15
		}
		if s.Kind == Deck || s.Foundation {
			continue
		}
		for i, c := range s.Cards {
			if !c.Open {
				n -= 25
			} else if i > 0 && s.Cards[i-1].Open && s.Cards[i-1].Rank == c.Rank+1 {
				n += 3
				if s.Cards[i-1].Suit == c.Suit && g.Variant.Decks == 2 {
					n += 6 // a run of a suit, which Spider asks for
				}
			}
		}
	}
	return n
}

// choices returns the moves that the player thinks of: a click on the
// stock, and cards from a stack to another. It leaves out what only moves
// cards about: a whole stack to an empty one, and cards off a foundation.
func choices(g *Game) []Move {
	var moves []Move
	for i, s := range g.Stacks {
		if s.Kind == Deck {
			moves = append(moves, Move{Action: Click, Stack: i})
			continue
		}
		if s.Foundation {
			continue
		}
		for amount := 1; amount <= len(s.Cards) && s.CanDrag(len(s.Cards)-amount); amount++ {
			empty := false // one empty stack is as good as another
			for j, t := range g.Stacks {
				if j == i || t.Kind == Deck {
					continue
				}
				if len(t.Cards) == 0 && !t.Foundation {
					if empty || amount == len(s.Cards) && (t.Kind == s.Kind || s.Kind == Free) {
						continue
					}
				}
				if g.CanMove(i, amount, j) {
					moves = append(moves, Move{Action: Drag, Source: i, Amount: amount, Target: j})
					empty = empty || len(t.Cards) == 0 && !t.Foundation
				}
			}
		}
	}
	return moves
}

// solve looks for a way to win a game, the games that look best first. It
// gives up after it has looked at limit games.
func solve(v *Variant, number, limit int) *Game {
	seen := map[string]bool{}
	todo := &spots{{}}
	for looked := 0; todo.Len() > 0 && looked < limit; looked++ {
		at := heap.Pop(todo).(spot)
		g := Replay(v, number, at.moves)
		for _, m := range choices(g) {
			next := Replay(v, number, at.moves)
			if !next.Do(m) {
				continue
			}
			for {
				auto, ok := next.Auto(AutoSafe)
				if !ok || !next.Do(auto) {
					break
				}
			}
			if next.Won {
				return next
			}
			if key := looks(next); !seen[key] {
				seen[key] = true
				heap.Push(todo, spot{append([]Move(nil), next.Moves...), score(next)})
			}
		}
	}
	return nil
}

// TestWin wins a game of every kind, and plays the moves again from the
// text of the game. The games are ones that the player wins fast. Spider
// with two and four suits is left out: there the player does not get far
// enough, and the rules are those of one suit. Pas Seul and Golf are left
// out as well: few of their games can be won, and the player finds none of
// them fast.
func TestWin(t *testing.T) {
	games := map[string]int{"klondike-1": 4, "klondike-3": 1, "freecell": 1, "spider-1": 4,
		"yukon": 2, "eight-off": 3, "bakers-dozen": 1, "fortress": 15, "carpet": 3}
	for _, v := range Variants {
		number, ok := games[v.Name]
		if !ok {
			continue
		}
		won := solve(v, number, 4000)
		if won == nil {
			t.Errorf("%s: game %d was not won", v.Name, number)
			continue
		}
		check(t, won)
		for _, s := range won.Stacks {
			if !s.Foundation && len(s.Cards) > 0 {
				t.Errorf("%s: cards are left on a stack of a game that is won", won)
			}
		}
		back, err := Parse(won.String())
		if err != nil || !back.Won || state(back) != state(won) {
			t.Errorf("%s: the text is not the game that was won (%v)", won, err)
		}
		if won.Do(Move{Action: Click, Stack: 0}) {
			t.Errorf("%s: a move after the game was won", won)
		}
		if u := won.Undo(); u == nil || u.Won {
			t.Errorf("%s: the last move is not taken back", won)
		}
		t.Logf("game %d of %s is won in %d moves: %s", won.Number, v.Name, won.Count(), won)
	}
}
