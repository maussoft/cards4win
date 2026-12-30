package solitaire

// For a solver that keeps many games at once: a game as a few bytes, and
// back.

// Clone returns a copy of the game, that can change without changing it.
func (g *Game) Clone() *Game { return g.clone() }

// Snapshot writes down where every card lies and whether it is open: a
// byte for every card, its ID and whether it is open, and 0xff after every
// stack. A game of two decks has 104 cards, so an ID fits in seven bits.
func (g *Game) Snapshot() []byte {
	b := make([]byte, 0, g.Cards()+len(g.Stacks))
	for _, s := range g.Stacks {
		for _, c := range s.Cards {
			v := byte(c.ID) << 1
			if c.Open {
				v |= 1
			}
			b = append(b, v)
		}
		b = append(b, 0xff)
	}
	return b
}

// Restore returns a copy of the game with the cards where a snapshot of
// the same deal has them, and without moves. The rules of the stacks are
// set again for the cards, as after a move.
func (g *Game) Restore(snapshot []byte) *Game {
	var byID [104]Card
	for _, s := range g.Stacks {
		for _, c := range s.Cards {
			byID[c.ID] = c
		}
	}
	c := *g
	c.Moves = nil
	c.Stacks = make([]*Stack, len(g.Stacks))
	at := 0
	for i, s := range g.Stacks {
		copied := *s
		copied.Cards = nil
		for ; snapshot[at] != 0xff; at++ {
			card := byID[snapshot[at]>>1]
			card.Open = snapshot[at]&1 == 1
			copied.Cards = append(copied.Cards, card)
		}
		at++
		c.Stacks[i] = &copied
	}
	c.afterMove()
	return &c
}
