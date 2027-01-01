package solitaire

// BakersDozenGame is Baker's Dozen: all cards are open in thirteen columns
// that build down whatever the suit, with the kings at the bottom. An empty
// column stays empty.
func BakersDozenGame() *Variant {
	return &Variant{
		Name:       "bakers-dozen",
		Title:      "Baker's Dozen",
		Group:      "Open Games",
		Decks:      1,
		WinRate:    0.2,
		Difficulty: Medium,
		Rules: `Baker's Dozen is a simple game of skill in which all cards are open from the start. The kings lie at the bottom of the columns.

On the thirteen columns you build down whatever the suit. The four stacks at the top collect a suit each, from the ace up to the king.

Only the top card of a column moves: to its suit or to another column. No card goes on an empty column. A card can also come back from the stacks at the top.`,
		layout: func() []*Stack {
			var stacks []*Stack
			for x := range 4 {
				ace := AceStack(float64(x)+4.5, 0)
				ace.MaxDrag = 1 // a card may come back to the columns
				stacks = append(stacks, ace)
			}
			for x := range 13 {
				stacks = append(stacks, BakersDozenStack(float64(x), 1))
			}
			return stacks
		},
		startup: func(g *Game) {
			// The kings come first, from the end of the deck before it is
			// shuffled: the king of spades, of hearts, of diamonds and of
			// clubs at the bottom of the first four columns. The other cards
			// are shuffled and dealt a row at a time after them.
			deck := &Stack{Cards: newCards(1, fourSuits)}
			columns := g.Of(BakersDozen)
			for _, i := range columns[:4] {
				dealOpen(deck, g.Stacks[i])
			}
			shuffle(deck.Cards, g.Number)
			for i := 4; i < 52; i++ {
				dealOpen(deck, g.Stacks[columns[i%len(columns)]])
			}
		},
		doubleClick: func(g *Game, stack int) bool {
			return !g.Stacks[stack].Foundation && g.putAway(stack, Ace)
		},
	}
}
