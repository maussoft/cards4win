package solitaire

// FreeCell has all cards open in eight columns that build down in turns of
// red and black, four cells that hold one card each and four stacks that
// collect the suits.
func FreeCell() *Variant {
	return &Variant{
		Name:       "freecell",
		Title:      "FreeCell",
		Group:      "FreeCell",
		Decks:      1,
		WinRate:    0.33,
		Difficulty: Medium,
		Rules: `FreeCell came with Windows as well. It is known for game 11982, which cannot be won. Seven more of the million games cannot be won either: 146692, 186216, 455889, 495505, 512118, 517776 and 781948.

All cards are open in eight columns, on which you build down in turns of red and black. The four cells in the upper left corner hold one card each, and the four stacks in the upper right corner collect a suit each, from the ace up.

Only the top card of a column moves: to another column, to a cell or to its suit. Any card goes on an empty column. A run of cards moves in one go when there are enough empty cells and columns to move it card by card.`,
		layout: func() []*Stack {
			var stacks []*Stack
			for x := range 4 {
				stacks = append(stacks, FreeStack(float64(x), 0))
			}
			for x := 4; x < 8; x++ {
				stacks = append(stacks, AceStack(float64(x), 0))
			}
			for x := range 8 {
				stacks = append(stacks, FreeKingStack(float64(x), 1))
			}
			return stacks
		},
		startup: func(g *Game) {
			cards := newCards(1, []Suit{Clubs, Diamonds, Hearts, Spades})
			shuffle(cards, g.Number)
			// A row at a time, from the last card of the deck.
			columns := g.Of(FreeKing)
			for i := range cards {
				card := cards[len(cards)-1-i]
				card.Open = true
				g.Stacks[columns[i%len(columns)]].push(card)
			}
		},
		// One card moves at a time, by way of the empty cells and columns.
		// Moving a run in one go is a short cut for that: with n empty cells
		// n+1 cards can move, and twice as many for every empty column.
		turn: func(g *Game) {
			cells, columns := g.empty(Free), g.empty(FreeKing)
			for _, i := range g.Of(FreeKing) {
				s := g.Stacks[i]
				s.MaxAccept = (cells + 1) << columns
				if len(s.Cards) == 0 {
					// The column that the cards go to does not help.
					s.MaxAccept = (cells + 1) << (columns - 1)
				}
				s.MaxDrag = min(topRun(s, downInColors), (cells+1)<<columns)
			}
		},
		// A double click puts a card on its suit, or else in a cell.
		doubleClick: func(g *Game, stack int) bool {
			if g.Stacks[stack].Foundation {
				return false
			}
			return g.putAway(stack, Ace) || g.Stacks[stack].Kind == FreeKing && g.putAway(stack, Free)
		},
		// A card goes up by itself when no card can need it any more: when
		// the cards of the other colour that could lie on it are up as well.
		// That is the rule of the FreeCell of Windows.
		safe: func(g *Game, c Card) bool {
			if c.Rank <= 2 {
				return true
			}
			up := map[Suit]int{}
			for _, i := range g.Of(Ace) {
				if top, ok := g.Stacks[i].Top(); ok {
					up[top.Suit] = top.Rank
				}
			}
			if c.Red() {
				return min(up[Clubs], up[Spades]) >= c.Rank-1
			}
			return min(up[Diamonds], up[Hearts]) >= c.Rank-1
		},
	}
}
