package solitaire

import "fmt"

// Klondike is the game that is known as Solitaire: seven columns that
// build down in turns of red and black, a stock that is turned over one or
// three cards at a time, and four stacks that collect the suits.
func Klondike(draw int) *Variant {
	title := "Klondike, Draw One"
	if draw == 3 {
		title = "Klondike, Draw Three"
	}
	return &Variant{
		Name:       fmt.Sprintf("klondike-%d", draw),
		Title:      title,
		Group:      "Klondike",
		Decks:      1,
		WinRate:    map[int]float64{1: 0.35, 3: 0.2}[draw],
		Difficulty: Easy,
		Redeal:     true,
		Rules: fmt.Sprintf(`Most people know Klondike as Solitaire, the name that it has in Windows.

Click the stock in the upper left corner to turn %s over onto the waste. Only the top card of the waste can be taken. On the seven columns you build down in turns of red and black. The four stacks at the top collect a suit each, from the ace up to the king.

A top card can go to its suit, and one or more open cards can go from one column to another. Only a king goes on an empty column. A card can also come back from the stacks at the top. When the stock is empty, a click turns the waste over, as often as you like.`, map[int]string{1: "one card", 3: "three cards"}[draw]),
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
	}
}
