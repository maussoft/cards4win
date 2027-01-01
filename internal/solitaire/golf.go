package solitaire

// GolfGame is Golf: all cards go to one pile, the waste, a card one higher
// or one lower than its top card at a time.
func GolfGame() *Variant {
	return &Variant{
		Name:       "golf",
		Title:      "Golf",
		Group:      "More Games",
		Decks:      1,
		WinRate:    0.04,
		Difficulty: Easy,
		Rules: `Golf is one of the best known patience games. It was first called One Foundation, as all cards go to one pile.

Put all cards on the waste next to the stock. The top card of a column goes on the waste when it is one higher or one lower than the top card of the waste, whatever the suit. An ace and a king do not follow each other. Nothing is built on the columns.

Click the stock to turn a card over onto the waste: at the start, and when no card fits. When the stock is empty, it is not turned over again.`,
		layout: func() []*Stack {
			stacks := []*Stack{DeckStack(2, 0), GolfWasteStack(3, 0)}
			for x := range 6 {
				stacks = append(stacks, GolfStack(float64(x), 1))
			}
			return stacks
		},
		startup: func(g *Game) {
			deck := g.Stacks[g.Of(Deck)[0]]
			deck.Cards = shuffled(g.Number).Cards
			columns := g.Of(Golf)
			for i := range 5 * len(columns) {
				dealOpen(deck, g.Stacks[columns[i%len(columns)]])
			}
		},
		click: func(g *Game, stack int) bool { return turnOne(g, stack, GolfWaste) },
		doubleClick: func(g *Game, stack int) bool {
			return g.Stacks[stack].Kind == Golf && g.putAway(stack, GolfWaste)
		},
	}
}
