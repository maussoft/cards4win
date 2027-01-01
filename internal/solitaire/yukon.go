package solitaire

// Yukon is Klondike without a stock: all cards are dealt, most of them
// open, and any open card moves with the cards on it.
func Yukon() *Variant {
	return &Variant{
		Name:       "yukon",
		Title:      "Yukon",
		Group:      "Klondike",
		Decks:      1,
		WinRate:    0.04,
		Difficulty: Medium,
		Rules: `Yukon looks like Klondike, but all cards are dealt at the start and there is no stock.

On the seven columns you build down in turns of red and black. The four stacks at the top collect a suit each, from the ace up to the king.

A top card can go to its suit. Any open card can go to another column, together with all cards on it, also when those are not in order. Only a king goes on an empty column.`,
		layout: func() []*Stack {
			var stacks []*Stack
			for x := range 4 {
				stacks = append(stacks, AceStack(float64(x)+1.5, 0))
			}
			for x := range 7 {
				stacks = append(stacks, YukonKingStack(float64(x), 1))
			}
			return stacks
		},
		startup: func(g *Game) {
			deck := shuffled(g.Number)
			// As in Klondike: a row at a time, a card on every column that
			// is not full yet. The top cards are open.
			columns := g.Of(YukonKing)
			for row := range columns {
				for column := row; column < len(columns); column++ {
					g.Stacks[columns[column]].push(deck.pop(1)...)
				}
			}
			for _, i := range columns {
				s := g.Stacks[i]
				s.Cards[len(s.Cards)-1].Open = true
			}
			// Then four open cards on every column but the first.
			for _, i := range columns[1:] {
				for range 4 {
					dealOpen(deck, g.Stacks[i])
				}
			}
		},
		turn: func(g *Game) { g.openTops(YukonKing) },
		doubleClick: func(g *Game, stack int) bool {
			return !g.Stacks[stack].Foundation && g.putAway(stack, Ace)
		},
	}
}
