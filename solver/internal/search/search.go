// Package search looks for the moves that win a game of solitaire. It
// knows where the closed cards are, so it finds a way to win a game that
// can be won, if it looks long enough, but it does not play the way a
// player who cannot see them would.
//
// It searches the games that the moves lead to, with the moves that the
// game makes itself (the cards that go up when it is safe) made after
// every move, as cards4win does. Games that look the same are looked at
// once. A game is searched by one or more scans in turns (see scans.go):
// a scan looks at the games that look best first, or goes deep and comes
// back when it is stuck. When a way to win is found it is made shorter:
// moves that lead back to a game that was there before are left out, and
// so are moves that the game can be won without.
package search

import (
	"container/heap"
	"context"
	"hash/maphash"
	"maps"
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
	// Timeout is how long the search may take, at most, with making the way
	// to win shorter. 0 is no limit.
	Timeout time.Duration
	// Raw leaves the way to win as it was found, without making it shorter.
	Raw bool

	plan *plan // the scans, for the tests; nil is the plan of the game
}

// Result is what a search found.
type Result struct {
	Variant *solitaire.Variant
	Number  int
	Status  Status
	// Game is the game that is won, with its moves, or nil.
	Game    *solitaire.Game
	Nodes   int    // the games that were looked at, by all scans
	Scan    string // the scan that found the way to win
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
	p := opt.plan
	if p == nil {
		p = planOf(v)
	}
	h := &hasher{seed: maphash.MakeSeed()}
	runs := make([]*run, len(p.scans))
	for i := range p.scans {
		runs[i] = newRun(&p.scans[i], h, base)
	}
	for turn := 0; ; turn++ {
		if !slices.ContainsFunc(runs, func(r *run) bool { return r.left() > 0 }) {
			res.Status = Exhausted
			return res
		}
		i, quota := p.turn(turn)
		r := runs[i]
		for ; quota > 0 && r.left() > 0; quota-- {
			if opt.Nodes > 0 && res.Nodes >= opt.Nodes {
				return res
			}
			if res.Nodes%512 == 0 {
				if ctx.Err() != nil || past(deadline) {
					return res
				}
			}
			res.Nodes++
			if end := r.look(base); end != nil {
				won := solitaire.Replay(v, number, end.path())
				if !opt.Raw {
					won = shorten(v, number, won, deadline)
				}
				res.Status, res.Game, res.Scan = Won, won, r.scan.name
				return res
			}
		}
		if r.left() == 0 && !r.scan.strict {
			// A scan that leaves no move out has tried them all: the
			// other scans will not find a way to win either.
			res.Status = Exhausted
			return res
		}
	}
}

// run is a scan at work on a game: the games that it has seen and the
// ones that it still has to look at.
type run struct {
	scan *scan
	h    *hasher
	w    map[string]int // the weights of the scan
	seen map[uint64]struct{}
	best queue   // the games to look at, the best first
	deep []*node // or, for a scan that goes deep, the newest last
	seq  uint32
}

func newRun(sc *scan, h *hasher, base *solitaire.Game) *run {
	r := &run{scan: sc, h: h, w: weights, seen: map[uint64]struct{}{}}
	if len(sc.tune) > 0 {
		r.w = maps.Clone(weights)
		maps.Copy(r.w, sc.tune)
	}
	r.seen[h.key(base)] = struct{}{}
	r.push([]*node{{steps: base.Moves, snap: base.Snapshot()}})
	return r
}

// left is how many games the scan still has to look at.
func (r *run) left() int { return len(r.best) + len(r.deep) }

func (r *run) pop() *node {
	if r.scan.deep {
		at := r.deep[len(r.deep)-1]
		r.deep[len(r.deep)-1] = nil
		r.deep = r.deep[:len(r.deep)-1]
		return at
	}
	return heap.Pop(&r.best).(*node)
}

// push adds the games that the moves of a game lead to. A scan that goes
// deep looks at the best of them next, and at the others when it is back.
func (r *run) push(kids []*node) {
	if r.scan.deep {
		slices.SortStableFunc(kids, func(a, b *node) int { return int(a.score) - int(b.score) })
		r.deep = append(r.deep, kids...)
		return
	}
	for _, kid := range kids {
		r.seq++
		kid.seq = r.seq
		heap.Push(&r.best, kid)
	}
}

// look looks at the next game of the scan: it makes every move there and
// keeps the games that are new. It returns the game that is won, when a
// move wins.
func (r *run) look(base *solitaire.Game) *node {
	at := r.pop()
	g := base.Restore(at.snap)
	at.snap = nil
	var kids []*node
	for _, m := range choices(g, r.scan.strict) {
		aside := 0
		if r.scan.aside > 0 && m.Action == solitaire.Drag && idle(g, m.Source, m.Amount, m.Target, true) {
			aside = r.scan.aside
		}
		c := g.Clone()
		if !c.Do(m) {
			continue
		}
		finish(c)
		child := &node{parent: at, steps: c.Moves, depth: at.depth + 1}
		if c.Won {
			return child
		}
		if hopeless(c) {
			continue
		}
		k := r.h.key(c)
		if _, ok := r.seen[k]; ok {
			continue
		}
		r.seen[k] = struct{}{}
		child.snap = c.Snapshot()
		child.score = int32(score(c, int(child.depth), r.w) - aside)
		kids = append(kids, child)
	}
	r.push(kids)
	return nil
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

// hasher makes the keys of the games, for all scans of a search.
type hasher struct {
	seed maphash.Seed
	buf  []byte
	hash []uint64
}

// key is a hash of how a game looks. Stacks of a kind have the same rules,
// so a game in which two of them have swapped their cards looks the same:
// the hashes of the stacks of a kind are sorted. Two cards of two decks
// that look the same are the same as well, and so are two foundations with
// the same top card.
func (s *hasher) key(g *solitaire.Game) uint64 {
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
// empty stack as a target, cards off a foundation, and the idle moves. A
// card in a cell does go to an empty column: that frees the cell, and a
// king in a cell has nowhere else to go. A strict scan leaves out the
// idle moves in the games with cells as well.
func choices(g *solitaire.Game, strict bool) []solitaire.Move {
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
				if blank && (empty[t.Kind] || amount == len(s.Cards) && t.Kind == s.Kind) {
					continue
				}
				if g.CanMove(i, amount, j) && !idle(g, i, amount, j, strict) {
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
// up. In Klondike, Yukon and Spider such a move is left out. In the games
// with cells it is how a run is split: the cards that move go on the
// other card, and the run that is left takes fewer cells to move, or the
// card that comes free takes the next card. There it only counts with
// cells set: a strict scan leaves it out, and may miss a way to win.
func idle(g *solitaire.Game, source, amount, target int, cells bool) bool {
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
	case solitaire.King, solitaire.YukonKing:
	case solitaire.FreeKing, solitaire.EightOff:
		if !cells {
			return false
		}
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
