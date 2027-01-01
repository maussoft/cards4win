package solitaire

// Carpet has the aces on the stacks that collect the suits from the start,
// twenty cells with a card each, the carpet, and a stock that is turned
// over one card at a time, once.
func Carpet() *Variant {
	return &Variant{
		Name:       "carpet",
		Title:      "Carpet",
		Group:      "More Games",
		Decks:      1,
		WinRate:    0.5,
		Difficulty: Easy,
		Rules: `In Carpet the aces lie on the stacks that collect a suit from the start. The aim is to put all other cards on them, from the two up to the king.

Click the stock on the left to turn a card over onto the waste. Only the top card of the waste can be taken: to its suit or to one of the twenty cells of the carpet in the middle. A cell holds one card, and a card in a cell can go to its suit. When the stock is empty, it is not turned over again.`,
		layout: func() []*Stack {
			waste := WasteStack(0, 2*gridRow)
			waste.OpenX = 0 // one card at a time: a pile
			stacks := []*Stack{DeckStack(0, gridRow), waste}
			for y := range 4 {
				for x := range 5 {
					stacks = append(stacks, FreeStack(float64(x)+1.5, float64(y)*gridRow))
				}
			}
			for y := range 4 {
				stacks = append(stacks, AceStack(7, float64(y)*gridRow))
			}
			return stacks
		},
		startup: func(g *Game) {
			// The deck is shuffled as in acecardgames, which leaves the aces
			// in it. Here they go to the stacks of the suits first; the other
			// cards keep their order.
			deck := g.Stacks[g.Of(Deck)[0]]
			aces := g.Of(Ace)
			for _, c := range shuffled(g.Number).Cards {
				if c.Rank == 1 {
					c.Open = true
					g.Stacks[aces[c.Suit]].push(c)
				} else {
					deck.push(c)
				}
			}
			for _, i := range g.Of(Free) {
				dealOpen(deck, g.Stacks[i])
			}
		},
		click: func(g *Game, stack int) bool { return turnOne(g, stack, Waste) },
		// A double click puts a card on its suit, or else a card of the
		// waste in a cell.
		doubleClick: func(g *Game, stack int) bool {
			if g.Stacks[stack].Foundation {
				return false
			}
			return g.putAway(stack, Ace) || g.Stacks[stack].Kind == Waste && g.putAway(stack, Free)
		},
		// Nothing is built on the cells: any card can go up.
		safe: func(*Game, Card) bool { return true },
	}
}
