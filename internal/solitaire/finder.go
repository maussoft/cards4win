package solitaire

import (
	"slices"
	"strings"
)

// Looking for moves, for the hints and the demo. A move is found with the
// checks of the rules: it is one that the player could make with the mouse.

// Hint is a move that the player could make, and how good it looks.
type Hint struct {
	Move  Move
	Score int
}

// Key writes down where every card is and whether it is open: two games
// with the same key look the same.
func (g *Game) Key() string {
	var b strings.Builder
	for _, s := range g.Stacks {
		for _, c := range s.Cards {
			b.WriteByte(byte(c.Suit)<<4 | byte(c.Rank)<<1 | map[bool]byte{true: 1}[c.Open])
		}
		b.WriteByte(0xff)
	}
	return b.String()
}

// Hints returns the moves that are of use, the best first. A click on the
// stock comes last.
func (g *Game) Hints() []Hint {
	if g.Won {
		return nil
	}
	var hints []Hint
	for i, s := range g.Stacks {
		if g.ByHand && s.Kind != Deck && len(s.Cards) > 0 && !s.Cards[len(s.Cards)-1].Open {
			hints = append(hints, Hint{Move{Action: Click, Stack: i}, 100})
		}
	}
	for source, s := range g.Stacks {
		for amount := 1; amount <= min(s.MaxDrag, len(s.Cards)); amount++ {
			for target := range g.Stacks {
				if !g.CanMove(source, amount, target) {
					continue
				}
				m := Move{Action: Drag, Source: source, Amount: amount, Target: target}
				if score := g.score(m); score > 0 {
					hints = append(hints, Hint{m, score})
				}
			}
		}
	}
	for _, i := range g.Of(Deck) {
		m := Move{Action: Click, Stack: i}
		if c := g.clone(); c.Do(m) && c.Key() != g.Key() {
			hints = append(hints, Hint{m, 1})
		}
	}
	slices.SortStableFunc(hints, func(a, b Hint) int { return b.Score - a.Score })
	return hints
}

// score tells how good a move looks, or 0 when it is of no use.
func (g *Game) score(m Move) int {
	src, dst := g.Stacks[m.Source], g.Stacks[m.Target]
	rest := len(src.Cards) - m.Amount
	switch {
	case src.Foundation:
		return 0 // taking a card back is never a hint
	case dst.Foundation:
		return 90
	case rest == 0 && len(dst.Cards) == 0:
		return 0 // a whole stack to an empty one
	}
	score := 20
	if rest > 0 && !src.Cards[rest-1].Open {
		score += 50 // a closed card comes free
	} else if rest == 0 && src.Kind != Free && src.Kind != Waste {
		score += 30 // a stack comes free
	}
	if rest > 0 && src.accept != nil {
		// The cards lie on a card that they could lie on anyway.
		under := *src
		under.Cards = src.Cards[:rest]
		if under.accept(&under, src.Cards[rest:]) {
			score -= 40
		}
	}
	switch src.Kind {
	case Waste:
		score += 25
	case Free:
		score += 20
	}
	if dst.Kind == Free {
		score -= 15
	} else if len(dst.Cards) == 0 {
		score -= 10
	}
	return score + min(m.Amount, 12)/2
}

// DemoMove returns the move that the demo makes: the best hint that does
// not lead to a game that looks like one in seen, after the moves that the
// game makes itself.
func (g *Game) DemoMove(seen map[string]bool, mode AutoMode) (Move, bool) {
	for _, h := range g.Hints() {
		c := g.clone()
		if !c.Do(h.Move) {
			continue
		}
		c.finish(mode)
		if !seen[c.Key()] {
			return h.Move, true
		}
	}
	return Move{}, false
}

// finish makes the moves that the game makes itself.
func (g *Game) finish(mode AutoMode) {
	for {
		m, ok := g.Auto(mode)
		if !ok || !g.Do(m) {
			return
		}
	}
}
