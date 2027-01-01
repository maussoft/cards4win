package search

import (
	"hash/maphash"
	"slices"
	"time"

	"github.com/maussoft/cards4win/internal/solitaire"
)

// PlayerMoves returns the moves of a game that the player made, without
// the moves that the game made itself.
func PlayerMoves(g *solitaire.Game) []solitaire.Move {
	var moves []solitaire.Move
	for _, m := range g.Moves {
		if !m.Auto {
			moves = append(moves, m)
		}
	}
	return moves
}

// Play deals a game and makes the moves of the player in it, each one
// followed by the moves that the game makes itself when that is safe. It
// stops when the game is won. It reports false when a move cannot be made.
func Play(v *solitaire.Variant, number int, moves []solitaire.Move) (*solitaire.Game, bool) {
	g := solitaire.New(v, number)
	finish(g)
	for _, m := range moves {
		if g.Won {
			break
		}
		m.Auto = false
		if !g.Do(m) {
			return g, false
		}
		finish(g)
	}
	return g, true
}

// shorten makes a way to win shorter: the moves between two times that the
// game looks the same go, and then every single move that the game is won
// without. The game that is returned is won, with the shorter moves. At the
// deadline it stops with what it has by then; a zero deadline is none.
func shorten(v *solitaire.Variant, number int, won *solitaire.Game, deadline time.Time) *solitaire.Game {
	moves := cutLoops(v, number, PlayerMoves(won), deadline)
	// Without a move the next ones may not fit any more; then it stays.
	// From the end, as a move late in the game is more often one too many.
	for i := len(moves) - 1; i >= 0 && !past(deadline); i-- {
		try := slices.Delete(slices.Clone(moves), i, i+1)
		if g, ok := Play(v, number, try); ok && g.Won {
			moves = cutLoops(v, number, PlayerMoves(g), deadline)
			i = min(i, len(moves))
		}
	}
	if g, ok := Play(v, number, moves); ok && g.Won {
		return g
	}
	return won
}

// cutLoops leaves out the moves between two times that the game looks the
// same: the moves that only went round in a circle. At the deadline it
// leaves the circles that are still there.
func cutLoops(v *solitaire.Variant, number int, moves []solitaire.Move, deadline time.Time) []solitaire.Move {
	seed := maphash.MakeSeed()
	for !past(deadline) {
		g := solitaire.New(v, number)
		finish(g)
		at := map[uint64]int{exactKey(seed, g): 0}
		cut := false
		for i, m := range moves {
			m.Auto = false
			if !g.Do(m) {
				return moves
			}
			finish(g)
			k := exactKey(seed, g)
			if j, ok := at[k]; ok {
				// The game after move j-1 looks like the game after move i:
				// the moves j up to i go.
				moves = slices.Delete(slices.Clone(moves), j, i+1)
				cut = true
				break
			}
			at[k] = i + 1
			if g.Won {
				return moves[:i+1]
			}
		}
		if !cut {
			return moves
		}
	}
	return moves
}

// past tells if a deadline is over. A zero deadline never is.
func past(deadline time.Time) bool {
	return !deadline.IsZero() && time.Now().After(deadline)
}

// exactKey is a hash of how a game looks, stack by stack: unlike the key
// of the search, two stacks that swapped their cards make another game,
// as moves name their stacks.
func exactKey(seed maphash.Seed, g *solitaire.Game) uint64 {
	var h maphash.Hash
	h.SetSeed(seed)
	for _, st := range g.Stacks {
		for _, c := range st.Cards {
			v := byte(c.Rank)<<3 | byte(c.Suit)<<1
			if c.Open {
				v |= 1
			}
			h.WriteByte(v)
		}
		h.WriteByte(0xff)
	}
	return h.Sum64()
}
