package solitaire

import "fmt"

// Klondike is the game that is known as Solitaire: seven columns that
// build down in turns of red and black, a stock that is turned over one or
// three cards at a time, and four stacks that collect the suits.
func Klondike(draw int) *Variant {
	title := "Solitaire, Draw One"
	if draw == 3 {
		title = "Solitaire, Draw Three"
	}
	return &Variant{
		Name:  fmt.Sprintf("klondike-%d", draw),
		Title: title,
		Decks: 1,
		layout: func() []*Stack {
			stacks := []*Stack{DeckStack(0, 0), WasteStack(1, 0)}
			for x := 3; x < 7; x++ {
				ace := AceStack(float64(x), 0)
				ace.MaxDrag = 1 // a card may come back to the columns
				stacks = append(stacks, ace)
			}
			for x := range 7 {
				stacks = append(stacks, KingStack(float64(x), 1))
			}
			return stacks
		},
		startup: func(g *Game) {
			deck := g.Stacks[g.Of(Deck)[0]]
			deck.Cards = newCards(1, []Suit{Clubs, Diamonds, Hearts, Spades})
			shuffle(deck.Cards, g.Number)
			// A row at a time: a card on every column that is not full yet.
			kings := g.Of(King)
			for row := range kings {
				for column := row; column < len(kings); column++ {
					g.Stacks[kings[column]].push(deck.pop(1)...)
				}
			}
		},
		turn: func(g *Game) { g.openTops(King) },
		click: func(g *Game, stack int) bool {
			if stack != g.Of(Deck)[0] {
				return false
			}
			deck, waste := g.Stacks[stack], g.Stacks[g.Of(Waste)[0]]
			if len(deck.Cards) == 0 {
				// Turn the waste over: it is the stock again.
				for len(waste.Cards) > 0 {
					card := waste.pop(1)[0]
					card.Open = false
					deck.push(card)
				}
				waste.Spread = 0
				return len(deck.Cards) > 0
			}
			n := min(draw, len(deck.Cards))
			for range n {
				card := deck.pop(1)[0]
				card.Open = true
				waste.push(card)
			}
			waste.Spread = n
			return true
		},
		doubleClick: func(g *Game, stack int) bool {
			return !g.Stacks[stack].Foundation && g.putAway(stack, Ace)
		},
		// When the stock and the waste are empty and every card is open, the
		// game is won: the cards only have to go up.
		auto: func(g *Game) (Move, bool) {
			if len(g.Stacks[g.Of(Deck)[0]].Cards)+len(g.Stacks[g.Of(Waste)[0]].Cards) > 0 {
				return Move{}, false
			}
			for _, i := range g.Of(King) {
				if cards := g.Stacks[i].Cards; len(cards) > 0 && !cards[0].Open {
					return Move{}, false
				}
			}
			return g.lowestUp(g.Of(King), nil)
		},
	}
}

// lowestUp returns the move that puts the lowest top card of a list of
// stacks on a stack that collects its suit, if there is one that safe
// allows. A nil safe allows every card.
func (g *Game) lowestUp(stacks []int, safe func(Card) bool) (Move, bool) {
	best, rank := -1, 14
	for _, i := range stacks {
		card, ok := g.Stacks[i].Top()
		if !ok || card.Rank >= rank || safe != nil && !safe(card) {
			continue
		}
		for _, ace := range g.Of(Ace) {
			if g.CanMove(i, 1, ace) {
				best, rank = i, card.Rank
				break
			}
		}
	}
	return Move{Action: DoubleClick, Stack: best}, best >= 0
}
