package solitaire

// PasSeul is Klondike with six columns and one pass through the stock,
// which is turned over one card at a time. Any card goes on an empty
// column.
func PasSeul() *Variant {
	return &Variant{
		Name:       "pas-seul",
		Title:      "Pas Seul",
		Group:      "Klondike",
		Decks:      1,
		WinRate:    0.1,
		Difficulty: Easy,
		Rules: `Pas Seul is Klondike with one pass through the stock. The name is that of a dance for one person.

Click the stock in the upper left corner to turn a card over onto the waste. Only the top card of the waste can be taken, to its suit or to one of the six columns. On the columns you build down in turns of red and black. The four stacks at the top collect a suit each, from the ace up to the king.

A top card can go to its suit, and one or more open cards can go from one column to another. Any card goes on an empty column. When the stock is empty, it is not turned over again.`,
		layout: func() []*Stack {
			waste := WasteStack(1, 0)
			waste.OpenX = 0 // one card at a time: a pile
			stacks := []*Stack{DeckStack(0, 0), waste}
			for x := 3; x < 7; x++ {
				stacks = append(stacks, AceStack(float64(x), 0))
			}
			for x := range 6 {
				column := FreeKingStack(float64(x)+0.5, 1)
				column.MaxDrag, column.MaxAccept = 52, 52
				stacks = append(stacks, column)
			}
			return stacks
		},
		startup: func(g *Game) {
			deck := g.Stacks[g.Of(Deck)[0]]
			deck.Cards = shuffled(g.Number).Cards
			for _, i := range g.Of(FreeKing) {
				dealOpen(deck, g.Stacks[i])
			}
		},
		click: func(g *Game, stack int) bool { return turnOne(g, stack, Waste) },
		doubleClick: func(g *Game, stack int) bool {
			return !g.Stacks[stack].Foundation && g.putAway(stack, Ace)
		},
	}
}

// turnOne turns a card of the stock over onto the stack of a kind, on a
// click on the stock. An empty stock is not turned over again.
func turnOne(g *Game, stack int, waste Kind) bool {
	if g.Stacks[stack].Kind != Deck || len(g.Stacks[stack].Cards) == 0 {
		return false
	}
	dealOpen(g.Stacks[stack], g.Stacks[g.Of(waste)[0]])
	return true
}
