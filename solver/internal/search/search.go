// Package search looks for the moves that win a game of solitaire. It
// knows where the closed cards are, so it finds a way to win a game that
// can be won, if it looks long enough, but it does not play the way a
// player who cannot see them would.
//
// It looks at the games that look best first: a best-first search over
// the games that the moves lead to, with the moves that the game makes
// itself (the cards that go up when it is safe) made after every move, as
// cards4win does. Games that look the same are looked at once. When a way
// to win is found it is made shorter: moves that lead back to a game that
// was there before are left out, and so are moves that the game can be
// won without.
package search

import (
	"container/heap"
	"context"
	"hash/maphash"
	"slices"
	"time"

	"github.com/maussoft/cards4win/internal/solitaire"
)

// Status is how a search ended.
type Status string

const (
	Won       Status = "won"       // a way to win was found
	Exhausted Status = "exhausted" // every move that the solver tries was tried: no way to win
	GaveUp    Status = "gave_up"   // the limit of nodes or time was reached first
)

// Options limit a search.
type Options struct {
	// Nodes is how many games the search looks at, at most. 0 is no limit.
	Nodes int
	// Timeout is how long the search may take, at most. 0 is no limit.
	Timeout time.Duration
	// Raw leaves the way to win as it was found, without making it shorter.
	Raw bool
}

// Result is what a search found.
type Result struct {
	Variant *solitaire.Variant
	Number  int
	Status  Status
	// Game is the game that is won, with its moves, or nil.
	Game    *solitaire.Game
	Nodes   int // the games that were looked at
	Elapsed time.Duration
}

// node is a game that the search reached: the moves from the game before
// it, a player's move and the moves that the game made after it.
type node struct {
	parent *node
	steps  []solitaire.Move
	snap   []byte // the cards; dropped when the node is looked at
	depth  int32
	score  int32
	seq    uint32
}

type queue []*node

func (q queue) Len() int { return len(q) }
func (q queue) Less(i, j int) bool {
	if q[i].score != q[j].score {
		return q[i].score > q[j].score
	}
	return q[i].seq > q[j].seq // the newest first: go deeper
}
func (q queue) Swap(i, j int) { q[i], q[j] = q[j], q[i] }
func (q *queue) Push(x any)   { *q = append(*q, x.(*node)) }
func (q *queue) Pop() any {
	old := *q
	x := old[len(old)-1]
	old[len(old)-1] = nil
	*q = old[:len(old)-1]
	return x
}

// Solve looks for a way to win a game. It stops when ctx is done, with
// the status GaveUp.
func Solve(ctx context.Context, v *solitaire.Variant, number int, opt Options) (res Result) {
	start := time.Now()
	res = Result{Variant: v, Number: number, Status: GaveUp}
	defer func() { res.Elapsed = time.Since(start) }()

	var deadline time.Time
	if opt.Timeout > 0 {
		deadline = start.Add(opt.Timeout)
	}
	base := solitaire.New(v, number)
	finish(base)
	if base.Won {
		res.Status, res.Game = Won, base
		return res
	}
	s := searcher{v: v, seed: maphash.MakeSeed(), seen: map[uint64]struct{}{}}
	s.seen[s.key(base)] = struct{}{}
	root := &node{steps: base.Moves, snap: base.Snapshot()}
	todo := &queue{root}

	for todo.Len() > 0 {
		if opt.Nodes > 0 && res.Nodes >= opt.Nodes {
			return res
		}
		if res.Nodes%512 == 0 {
			if ctx.Err() != nil || !deadline.IsZero() && time.Now().After(deadline) {
				return res
			}
		}
		res.Nodes++
		at := heap.Pop(todo).(*node)
		g := base.Restore(at.snap)
		at.snap = nil
		for _, m := range choices(g) {
			c := g.Clone()
			if !c.Do(m) {
				continue
			}
			finish(c)
			child := &node{parent: at, steps: c.Moves, depth: at.depth + 1}
			if c.Won {
				won := solitaire.Replay(v, number, child.path())
				if !opt.Raw {
					won = shorten(v, number, won)
				}
				res.Status, res.Game = Won, won
				return res
			}
			k := s.key(c)
			if _, ok := s.seen[k]; ok {
				continue
			}
			s.seen[k] = struct{}{}
			child.snap = c.Snapshot()
			child.score = int32(score(c, int(child.depth)))
			s.seq++
			child.seq = s.seq
			heap.Push(todo, child)
		}
	}
	res.Status = Exhausted
	return res
}

// path returns the moves from the deal to a node.
func (n *node) path() []solitaire.Move {
	var parts [][]solitaire.Move
	for at := n; at != nil; at = at.parent {
		parts = append(parts, at.steps)
	}
	var moves []solitaire.Move
	for i := len(parts) - 1; i >= 0; i-- {
		moves = append(moves, parts[i]...)
	}
	return moves
}

// finish makes the moves that the game makes itself, when automatic moves
// are made when safe, as cards4win does by default.
func finish(g *solitaire.Game) {
	for {
		m, ok := g.Auto(solitaire.AutoSafe)
		if !ok || !g.Do(m) {
			return
		}
	}
}

type searcher struct {
	v    *solitaire.Variant
	seed maphash.Seed
	seen map[uint64]struct{}
	seq  uint32
	buf  []byte
	hash []uint64
}

// key is a hash of how a game looks. Stacks of a kind have the same rules,
// so a game in which two of them have swapped their cards looks the same:
// the hashes of the stacks of a kind are sorted. Two cards of two decks
// that look the same are the same as well, and so are two foundations with
// the same top card.
func (s *searcher) key(g *solitaire.Game) uint64 {
	s.hash = s.hash[:0]
	kind := solitaire.Kind("")
	from := 0
	for _, st := range g.Stacks {
		if st.Kind != kind {
			slices.Sort(s.hash[from:])
			from, kind = len(s.hash), st.Kind
		}
		s.buf = s.buf[:0]
		s.buf = append(s.buf, kind...)
		cards := st.Cards
		if st.Foundation && len(cards) > 0 {
			// Only the top card of a foundation counts, and how many
			// cards it has: the order that they came in does not.
			s.buf = append(s.buf, byte(len(cards)))
			cards = cards[len(cards)-1:]
		}
		for _, c := range cards {
			v := byte(c.Rank)<<3 | byte(c.Suit)<<1
			if c.Open {
				v |= 1
			}
			s.buf = append(s.buf, v)
		}
		s.hash = append(s.hash, maphash.Bytes(s.seed, s.buf))
	}
	slices.Sort(s.hash[from:])
	var h maphash.Hash
	h.SetSeed(s.seed)
	for _, x := range s.hash {
		var b [8]byte
		for i := range b {
			b[i] = byte(x >> (8 * i))
		}
		h.Write(b[:])
	}
	return h.Sum64()
}

// choices returns the moves that the solver thinks of: a click on the
// stock, and cards from a stack to another. It leaves out what only moves
// cards about: a whole stack to an empty stack of its kind, more than one
// empty stack as a target, cards off a foundation, and the idle moves.
func choices(g *solitaire.Game) []solitaire.Move {
	var moves []solitaire.Move
	for i, s := range g.Stacks {
		if s.Kind == solitaire.Deck {
			moves = append(moves, solitaire.Move{Action: solitaire.Click, Stack: i})
			continue
		}
		if s.Foundation {
			continue
		}
		for amount := 1; amount <= len(s.Cards) && s.CanDrag(len(s.Cards)-amount); amount++ {
			empty := map[solitaire.Kind]bool{} // one empty stack of a kind is as good as another
			for j, t := range g.Stacks {
				if j == i || t.Kind == solitaire.Deck {
					continue
				}
				blank := len(t.Cards) == 0 && !t.Foundation
				if blank && (empty[t.Kind] || amount == len(s.Cards) && (t.Kind == s.Kind || s.Kind == solitaire.Free)) {
					continue
				}
				if g.CanMove(i, amount, j) && !idle(g, i, amount, j) {
					moves = append(moves, solitaire.Move{Action: solitaire.Drag, Source: i, Amount: amount, Target: j})
					if blank {
						empty[t.Kind] = true
					}
				}
			}
		}
	}
	return moves
}

// idle tells whether a move only moves cards about: they lie on a card
// that they could lie on anyway, and the card that comes free cannot go
// up. Only in the games that build in turns of colour or in suit.
func idle(g *solitaire.Game, source, amount, target int) bool {
	s, t := g.Stacks[source], g.Stacks[target]
	rest := len(s.Cards) - amount
	if rest == 0 || t.Foundation || t.Kind == solitaire.Free || s.Kind == solitaire.Free || s.Kind == solitaire.Waste {
		return false
	}
	under := s.Cards[rest-1]
	moved := s.Cards[rest]
	if !under.Open || under.Rank != moved.Rank+1 || !fits(g, source, rest, amount) {
		return false
	}
	switch s.Kind {
	case solitaire.King, solitaire.YukonKing, solitaire.FreeKing, solitaire.EightOff:
	case solitaire.Spider:
		// Only a run that is taken off a card of its own suit: from a
		// card of another suit a move can make a longer run of a suit.
		if under.Suit != moved.Suit {
			return false
		}
	default:
		// In Baker's Dozen and Fortress, without cells, moving cards about
		// is how the game is played.
		return false
	}
	// Would the card that comes free go up?
	for _, ace := range g.Of(solitaire.Ace) {
		if a := g.Stacks[ace]; a.Accepts([]solitaire.Card{under}) {
			return false
		}
	}
	return true
}

// fits tells whether the cards from an index of a stack could be put on
// the cards under them, by the rule of the stack.
func fits(g *solitaire.Game, source, rest, amount int) bool {
	s := *g.Stacks[source]
	cards := s.Cards[rest:]
	s.Cards = s.Cards[:rest]
	s.MaxAccept = amount
	return s.Accepts(cards)
}

// score tells how good a game looks: cards that are done and stacks that
// are empty are good, closed cards, cells in use and cards in the stock are
// bad, and so is a long way to get there.
func score(g *solitaire.Game, depth int) int {
	spider := g.Variant.Decks == 2
	golf := len(g.Of(solitaire.GolfWaste)) > 0
	open := g.Variant.Group == "FreeCell" || g.Variant.Group == "Open Games"
	n := -depth
	for _, s := range g.Stacks {
		switch {
		case s.Foundation:
			n += 100 * len(s.Cards)
			continue
		case s.Kind == solitaire.Free:
			n -= 8 * len(s.Cards)
			continue
		case s.Kind == solitaire.Deck && golf:
			// A card of the stock goes up with a click, but that is no
			// progress: it is worth as much there as on the waste.
			n -= 100 * len(s.Cards)
			continue
		case s.Kind == solitaire.Deck:
			n -= 2 * len(s.Cards)
			continue
		case s.Kind == solitaire.Waste:
			n -= 2 * len(s.Cards)
			continue
		case s.Kind == solitaire.Golf:
			n -= 30 * len(s.Cards)
			continue
		case len(s.Cards) == 0:
			n += 15
			if spider {
				n += 25
			}
			continue
		}
		if open {
			// A card that lies on a lower card of its suit has to move
			// before that one can go up. That counts in the games with
			// open cards; in the others it leads the search astray.
			low := [4]int{14, 14, 14, 14}
			for _, c := range s.Cards {
				if c.Rank > low[c.Suit] {
					n -= 15
				}
				low[c.Suit] = min(low[c.Suit], c.Rank)
			}
		}
		for i, c := range s.Cards {
			if !c.Open {
				n -= 25
				if spider {
					n -= 5 * (len(s.Cards) - i) // the deeper, the harder to get at
				}
				continue
			}
			if i == 0 {
				if c.Rank == 13 {
					n += 5 // a king at the bottom does not need to move again
				}
				continue
			}
			under := s.Cards[i-1]
			if under.Open && under.Rank == c.Rank+1 {
				n += 3
				if under.Suit == c.Suit && spider {
					n += 12 // a run of a suit, which Spider asks for
				}
			} else if spider && under.Open {
				n -= 6 // a card that has to move before the one under it can
			}
		}
	}
	return n
}
