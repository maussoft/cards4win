package search

import "github.com/maussoft/cards4win/internal/solitaire"

// How good a position looks, for the order in which the search looks at
// them. Cards that are done count most; what counts after that is up to
// the family of the game.

// weights are the numbers of the scores, by name, so that they can be
// tuned. A scan may have some of its own (see scans.go).
var weights = map[string]int{
	// all games
	"done":  100, // a card on a foundation
	"cell":  8,   // a card in a cell, against
	"stock": 2,   // a card in the stock or on the waste, against
	"empty": 15,  // an empty column
	"close": 25,  // a closed card, against
	"link":  3,   // a card on the card one higher
	"king":  5,   // a king at the bottom of a column
	"depth": 1,   // a move on the way to the position, against

	// FreeCell and the open games
	"blocked": 25, // a card on a lower card of its suit, against
	"next":    15, // a card on the next card that a suit needs, against

	// Pas Seul
	"pblocked": 20, // a card on a lower card of its suit, against
	"pwaste":   10, // a card on the waste, against, besides stock
	"pnext":    15, // a card on the next card that a suit needs, against

	// Spider
	"sempty":  40, // an empty column
	"ssuit":   25, // a card on the card one higher of its suit
	"slink":   3,  // a card on the card one higher of another suit
	"sbreak":  20, // a card on an open card that it does not follow, against
	"sbreak1": 6,  // the same, with one suit
	"sclose":  25, // a closed card, against
	"sdeep":   5,  // a closed card, against, for every card on it
	"sstock":  2,  // a card in the stock, against

	// Golf
	"gcolumn": 100, // a card in a column, against
}

// score tells how good a position looks with the weights w, after a
// number of moves: a longer way there is worse.
func score(g *solitaire.Game, depth int, w map[string]int) int {
	depth *= w["depth"]
	switch {
	case g.Variant.Decks == 2:
		return scoreSpider(g, w) - depth
	case len(g.Of(solitaire.GolfWaste)) > 0:
		return scoreGolf(g, w) - depth
	default:
		return scoreGame(g, w) - depth
	}
}

// scoreGame scores the games of one deck that build on columns.
func scoreGame(g *solitaire.Game, w map[string]int) int {
	open := g.Variant.Group == "FreeCell" || g.Variant.Group == "Open Games"
	pasSeul := g.Variant.Name == "pas-seul"
	need := needs(g)
	next := 0
	switch {
	case open:
		next = w["next"]
	case pasSeul:
		next = w["pnext"]
	}
	n := 0
	for _, s := range g.Stacks {
		switch {
		case s.Foundation:
			n += w["done"] * len(s.Cards)
			continue
		case s.Kind == solitaire.Free:
			n -= w["cell"] * len(s.Cards)
			continue
		case s.Kind == solitaire.Deck:
			n -= w["stock"] * len(s.Cards)
			continue
		case s.Kind == solitaire.Waste:
			n -= w["stock"] * len(s.Cards)
			if pasSeul {
				// The waste is gone through once: a card on a lower card
				// of its suit buries that one for good, unless it moves.
				n -= w["pwaste"]*len(s.Cards) + w["pblocked"]*blockers(s.Cards)
			}
			continue
		case len(s.Cards) == 0:
			n += w["empty"]
			continue
		}
		if open {
			// A card that lies on a lower card of its suit has to move
			// before that one can go up.
			n -= w["blocked"] * blockers(s.Cards)
		}
		if pasSeul {
			n -= w["pblocked"] * blockers(s.Cards)
		}
		for i, c := range s.Cards {
			if need[c.Suit] == c.Rank {
				// The cards on the next card of a suit are in its way.
				n -= next * (len(s.Cards) - 1 - i)
			}
			if !c.Open {
				n -= w["close"]
				continue
			}
			if i == 0 {
				if c.Rank == 13 {
					n += w["king"]
				}
				continue
			}
			if under := s.Cards[i-1]; under.Open && under.Rank == c.Rank+1 {
				n += w["link"]
			}
		}
	}
	return n
}

// needs returns the rank that each suit needs next on the foundations.
// In Golf and Spider it does not mean anything.
func needs(g *solitaire.Game) [4]int {
	need := [4]int{1, 1, 1, 1}
	for _, i := range g.Of(solitaire.Ace) {
		if top, ok := g.Stacks[i].Top(); ok {
			need[top.Suit] = max(need[top.Suit], top.Rank+1)
		}
	}
	return need
}

// blockers counts the cards that lie on a lower card of their suit.
func blockers(cards []solitaire.Card) int {
	n := 0
	low := [4]int{14, 14, 14, 14}
	for _, c := range cards {
		if c.Rank > low[c.Suit] {
			n++
		}
		low[c.Suit] = min(low[c.Suit], c.Rank)
	}
	return n
}

// scoreSpider scores Spider: complete suits, empty columns and runs of a
// suit are good, closed cards and cards out of order are bad.
func scoreSpider(g *solitaire.Game, w map[string]int) int {
	breaks := w["sbreak"]
	if g.Variant.Name == "spider-1" {
		// With one suit every card follows a card one higher: a card out
		// of order is easier to put right.
		breaks = w["sbreak1"]
	}
	n := 0
	for _, s := range g.Stacks {
		switch {
		case s.Foundation:
			n += w["done"] * len(s.Cards)
			continue
		case s.Kind == solitaire.Deck:
			n -= w["sstock"] * len(s.Cards)
			continue
		case len(s.Cards) == 0:
			n += w["sempty"]
			continue
		}
		for i, c := range s.Cards {
			if !c.Open {
				n -= w["sclose"] + w["sdeep"]*(len(s.Cards)-i)
				continue
			}
			if i == 0 {
				continue
			}
			under := s.Cards[i-1]
			switch {
			case !under.Open:
			case under.Rank == c.Rank+1 && under.Suit == c.Suit:
				n += w["ssuit"]
			case under.Rank == c.Rank+1:
				n += w["slink"]
			default:
				n -= breaks
			}
		}
	}
	return n
}

// scoreGolf scores Golf: the cards that are left on the columns. A card
// of the stock goes up with a click, but that is no progress: it counts as
// much there as on the waste, so the stock does not count.
func scoreGolf(g *solitaire.Game, w map[string]int) int {
	n := 0
	for _, i := range g.Of(solitaire.Golf) {
		n -= w["gcolumn"] * len(g.Stacks[i].Cards)
	}
	return n
}

// hopeless tells whether a position cannot be won, whatever comes next.
func hopeless(g *solitaire.Game) bool {
	if len(g.Of(solitaire.GolfWaste)) > 0 {
		return golfDead(g)
	}
	return false
}

// golfDead tells whether a card on a column of Golf can never go on the
// waste: all cards one higher and one lower are on the waste already,
// under its top card. A card of the stock always goes up.
func golfDead(g *solitaire.Game) bool {
	waste := g.Stacks[g.Of(solitaire.GolfWaste)[0]]
	top, ok := waste.Top()
	if !ok {
		return false
	}
	var left [15]int // the cards of a rank that are not on the waste
	for _, s := range g.Stacks {
		if s.Kind == solitaire.GolfWaste {
			continue
		}
		for _, c := range s.Cards {
			left[c.Rank]++
		}
	}
	for _, i := range g.Of(solitaire.Golf) {
		for _, c := range g.Stacks[i].Cards {
			if left[c.Rank-1] == 0 && left[c.Rank+1] == 0 && top.Rank != c.Rank-1 && top.Rank != c.Rank+1 {
				return true
			}
		}
	}
	return false
}
