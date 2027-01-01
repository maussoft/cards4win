package solitaire

import (
	"fmt"
	"slices"
)

// SpiderGame is Spider: two decks in ten columns that build down whatever
// the suit. Only a run of one suit moves in one go, and a run from the king
// down to the ace leaves the table. The stock deals a card on every column.
// With one or two suits the game is easier: all cards are spades, or spades
// and hearts.
func SpiderGame(suits int) *Variant {
	names := map[int]string{1: "One Suit", 2: "Two Suits", 4: "Four Suits"}
	deal := map[int][]Suit{1: {Spades}, 2: {Spades, Hearts}, 4: {Clubs, Diamonds, Hearts, Spades}}
	return &Variant{
		Name:       fmt.Sprintf("spider-%d", suits),
		Title:      "Spider, " + names[suits],
		Group:      "Spider",
		Decks:      2,
		WinRate:    map[int]float64{1: 0.67, 2: 0.2, 4: 0.05}[suits],
		Difficulty: Medium,
		Rules: map[int]string{
			1: `Spider is a game with two decks and one of the best known patience games. With one suit it is the easiest way to learn it.

Build down from the king to the ace on the ten columns. A run from the king down to the ace leaves the table. All cards that are in order can be moved at once, to another column. Any card goes on an empty column.

When you are stuck, click the stock in the upper left corner to deal an open card on every column. That needs a card on every column first.`,
			2: `Spider with two suits is a game of skill that a good player wins now and then.

Build down from the king to the ace on the ten columns. You can build down whatever the suit, but only cards of one suit that are in order move at once. A run of one suit from the king down to the ace leaves the table. Any card goes on an empty column.

When you are stuck, click the stock in the upper left corner to deal an open card on every column. That needs a card on every column first.`,
			4: `Spider with four suits is a hard game of skill, and the real test for Spider players.

The rules are those of Spider with two suits, but with all four suits it is much harder to make the runs of one suit.

Build down from the king to the ace on the ten columns. You can build down whatever the suit, but only cards of one suit that are in order move at once. A run of one suit from the king down to the ace leaves the table. Any card goes on an empty column. When you are stuck, click the stock in the upper left corner to deal an open card on every column. That needs a card on every column first.`,
		}[suits],
		layout: func() []*Stack {
			deck := DeckStack(0, 0)
			deck.ClosedX, deck.Bundle = 0.14, 10 // a pile for every deal
			stacks := []*Stack{deck}
			for x := 2; x < 10; x++ {
				stacks = append(stacks, SpiderAceStack(float64(x), 0))
			}
			for x := range 10 {
				stacks = append(stacks, SpiderStack(float64(x), 1))
			}
			return stacks
		},
		startup: func(g *Game) {
			deck := g.Stacks[g.Of(Deck)[0]]
			deck.Cards = newCards(2, deal[suits])
			shuffle(deck.Cards, g.Number)
			columns := g.Of(Spider)
			for i := range 54 {
				g.Stacks[columns[i%len(columns)]].push(deck.pop(1)...)
			}
		},
		turn: func(g *Game) {
			// A suit that is complete leaves the table.
			for _, i := range g.Of(Spider) {
				s := g.Stacks[i]
				for _, done := range g.Of(SpiderAce) {
					if n := len(s.Cards); n >= 13 && g.Stacks[done].Accepts(s.Cards[n-13:]) {
						// The ace goes first, so that the king is on top.
						suit := s.pop(13)
						slices.Reverse(suit)
						g.Stacks[done].push(suit...)
						break
					}
				}
			}
			g.openTops(Spider)
			for _, i := range g.Of(Spider) {
				g.Stacks[i].MaxDrag = topRun(g.Stacks[i], downInSuit)
			}
		},
		click: func(g *Game, stack int) bool {
			deck := g.Stacks[stack]
			if stack != g.Of(Deck)[0] || len(deck.Cards) == 0 || g.empty(Spider) > 0 {
				return false
			}
			for _, i := range g.Of(Spider) {
				card := deck.pop(1)[0]
				card.Open = true
				g.Stacks[i].push(card)
			}
			return true
		},
		refused: func(g *Game, stack int) string {
			if stack == g.Of(Deck)[0] && len(g.Stacks[stack].Cards) > 0 && g.empty(Spider) > 0 {
				return "Put a card on every empty column before you deal"
			}
			return ""
		},
	}
}
