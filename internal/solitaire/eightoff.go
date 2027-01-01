package solitaire

// gridRow is how far apart four rows of stacks lie, as rows of the table,
// in a game that has them: a bit less than a row, so that the fourth row
// fits on the table with room under it.
const gridRow = 0.975

// EightOffGame is Eight Off, an older game that is much like FreeCell: all
// cards are open in eight columns that build down in suit, and there are
// eight cells, four of which start with a card.
func EightOffGame() *Variant {
	return &Variant{
		Name:       "eight-off",
		Title:      "Eight Off",
		Group:      "FreeCell",
		Decks:      1,
		WinRate:    0.33,
		Difficulty: Medium,
		Rules: `Eight Off is older than FreeCell and much like it.

All cards are open in eight columns, on which you build down in suit. The eight cells on the left and on the right hold one card each, and four of them start with a card. The four stacks at the top collect a suit each, from the ace up to the king.

Only the top card of a column moves: to another column, to a cell or to its suit. Any card goes on an empty column. A run of one suit moves in one go when there are enough empty cells to move it card by card.`,
		layout: func() []*Stack {
			var stacks []*Stack
			for x := 3; x < 7; x++ {
				stacks = append(stacks, AceStack(float64(x), 0))
			}
			for _, x := range []float64{0, 9} {
				for y := range 4 {
					stacks = append(stacks, FreeStack(x, float64(y)*gridRow))
				}
			}
			for x := 1; x < 9; x++ {
				stacks = append(stacks, EightOffStack(float64(x), gridRow))
			}
			return stacks
		},
		startup: func(g *Game) {
			deck := shuffled(g.Number)
			columns := g.Of(EightOff)
			for i := range 6 * len(columns) {
				dealOpen(deck, g.Stacks[columns[i%len(columns)]])
			}
			// The rest goes to the two top cells on the left and on the right.
			cells := g.Of(Free)
			for _, n := range []int{0, 1, 4, 5} {
				dealOpen(deck, g.Stacks[cells[n]])
			}
		},
		// One card moves at a time, by way of the empty cells. Moving a run
		// in one go is a short cut for that: with n empty cells n+1 cards.
		turn: func(g *Game) {
			n := g.empty(Free) + 1
			for _, i := range g.Of(EightOff) {
				s := g.Stacks[i]
				s.MaxAccept = n
				s.MaxDrag = min(topRun(s, downInSuit), n)
			}
		},
		// A double click puts a card on its suit, or else in a cell.
		doubleClick: func(g *Game, stack int) bool {
			if g.Stacks[stack].Foundation {
				return false
			}
			return g.putAway(stack, Ace) || g.Stacks[stack].Kind == EightOff && g.putAway(stack, Free)
		},
		// A card is built on only by the card below it of its own suit,
		// which is up before it: any card can go up.
		safe: func(*Game, Card) bool { return true },
	}
}
