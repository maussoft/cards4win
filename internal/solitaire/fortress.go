package solitaire

// FortressGame is Fortress: all cards are open in ten columns that build up
// or down whatever the suit, one card at a time.
func FortressGame() *Variant {
	return &Variant{
		Name:       "fortress",
		Title:      "Fortress",
		Group:      "Open Games",
		Decks:      1,
		WinRate:    0.01,
		Difficulty: Easy,
		Rules: `Fortress is a game with one deck, much like Beleaguered Castle. All cards are open from the start.

On the ten columns you build up or down whatever the suit. The four stacks at the top collect a suit each, from the ace up to the king.

Only the top card of a column moves: to its suit or to another column. Only a king goes on an empty column.`,
		layout: func() []*Stack {
			var stacks []*Stack
			for x := 3; x < 7; x++ {
				stacks = append(stacks, AceStack(float64(x), 0))
			}
			for x := range 10 {
				stacks = append(stacks, FortressStack(float64(x), 1))
			}
			return stacks
		},
		startup: func(g *Game) {
			// A row at a time; the last two cards go to the first and the
			// last column.
			deck := shuffled(g.Number)
			columns := g.Of(Fortress)
			for i := range 52 {
				column := columns[i%len(columns)]
				if i == 51 {
					column = columns[9]
				}
				dealOpen(deck, g.Stacks[column])
			}
		},
		doubleClick: func(g *Game, stack int) bool {
			return !g.Stacks[stack].Foundation && g.putAway(stack, Ace)
		},
	}
}
