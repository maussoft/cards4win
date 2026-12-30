package search

import (
	"testing"

	"github.com/maussoft/cards4win/internal/solitaire"
)

// A six on a column of Golf is dead when all fives and sevens are on the
// waste under another card, and alive while one of them is left.
func TestGolfDead(t *testing.T) {
	g := solitaire.New(solitaire.Find("golf"), 1)
	waste := g.Stacks[g.Of(solitaire.GolfWaste)[0]]
	column := g.Stacks[g.Of(solitaire.Golf)[0]]
	// Take every card off the table, then lay the position out.
	var all []solitaire.Card
	for _, s := range g.Stacks {
		all = append(all, s.Cards...)
		s.Cards = nil
	}
	var fivesSevens, six, rest []solitaire.Card
	for _, c := range all {
		c.Open = true
		switch {
		case c.Rank == 5 || c.Rank == 7:
			fivesSevens = append(fivesSevens, c)
		case c.Rank == 6 && six == nil:
			six = []solitaire.Card{c}
		case c.Rank == 10 && len(rest) == 0:
			rest = append(rest, c) // the top of the waste
		}
	}
	waste.Cards = append(fivesSevens, rest...)
	column.Cards = six
	if !golfDead(g) {
		t.Error("the six is not dead with all fives and sevens on the waste")
	}
	// One seven back on a column: the six can follow it.
	waste.Cards = append(append([]solitaire.Card(nil), fivesSevens[1:]...), rest...)
	column.Cards = append([]solitaire.Card{fivesSevens[0]}, six...)
	if golfDead(g) {
		t.Error("the six is dead while a seven is left")
	}
	// A five on top of the waste: the six goes on it now.
	waste.Cards = fivesSevens
	column.Cards = six
	if waste.Cards[len(waste.Cards)-1].Rank == 5 || waste.Cards[len(waste.Cards)-1].Rank == 7 {
		if golfDead(g) {
			t.Error("the six is dead while it goes on the waste")
		}
	}
}

func TestBlockers(t *testing.T) {
	c := func(suit solitaire.Suit, rank int) solitaire.Card { return solitaire.Card{Suit: suit, Rank: rank} }
	cards := []solitaire.Card{c(solitaire.Hearts, 3), c(solitaire.Spades, 9), c(solitaire.Hearts, 7), c(solitaire.Spades, 2), c(solitaire.Hearts, 1)}
	// The 7 lies on the 3 of hearts; the 2 of spades is lower than the 9.
	if got := blockers(cards); got != 1 {
		t.Errorf("%d blockers, want 1", got)
	}
}
