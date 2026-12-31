package search

import "github.com/maussoft/cards4win/internal/solitaire"

// A scan is one way to search a game: the moves that it tries and the
// order in which it looks at the games that they lead to. No single order
// is good for every deal: a scan that wins most deals in a few hundred
// games gets lost in some others, in which another scan sees the way at
// once. So a game can have a plan with a few scans that take turns, each
// with its own list of games to look at, and the first one that wins ends
// the search. It is how the presets of Freecell Solver work.
type scan struct {
	name string
	// deep goes on with the best move of the game that it looked at last,
	// and comes back for the other moves when it is stuck there. Without
	// it the game that looks best of all is next.
	deep bool
	// strict leaves out the idle moves in the games with cells as well.
	// That saves a lot of games, but it may miss the way to win: when a
	// strict scan runs out of games that says nothing.
	strict bool
	// aside is what an idle move costs in the games with cells: it is
	// tried, but after the other moves.
	aside int
	// tune are the weights of the heuristics that this scan has its own
	// number for.
	tune map[string]int
}

// A plan is the scans of a game and the turns that they take.
type plan struct {
	scans []scan
	// first are the turns that a search starts with. After them the
	// scans take turns of step games each, in their order.
	first []turn
	step  int
}

// A turn is a scan, by its place in the plan, and how many games it looks
// at before the next scan goes on.
type turn struct{ scan, games int }

// turn returns the scan that has turn n, from 0, and how many games it
// may look at.
func (p *plan) turn(n int) (scan, games int) {
	if n < len(p.first) {
		return p.first[n].scan, p.first[n].games
	}
	return (n - len(p.first)) % len(p.scans), p.step
}

// one is the plan of the games that are searched by one scan: the games
// that look best first, all the way.
var one = &plan{scans: []scan{{name: "best"}}, step: 1 << 30}

// plans are the plans of the games that are not searched by that one
// scan. They come from measuring a lot of scans one by one on a sample of
// deals (TestTune) and taking the few that win the most deals together in
// the fewest games (TestPlan).
var plans = map[string]*plan{
	// What misleads a search in FreeCell is the card that goes up: the
	// way to win often puts the columns in order for twenty moves without
	// a card going up, and then all of them go. So three scans count a
	// card that is up for much less, and the order of the columns for
	// more. Some deals are the other way round (14928 is one): the fourth
	// scan has the weights as they are, and goes deep.
	"freecell": {
		scans: []scan{
			{name: "order", aside: 30, tune: map[string]int{"done": 10, "link": 10}},
			{name: "order-cells", strict: true, tune: map[string]int{"done": 10, "link": 10, "cell": 20}},
			{name: "cells", strict: true, tune: map[string]int{"done": 50, "cell": 20}},
			{name: "deep", deep: true},
		},
		first: []turn{{2, 500}, {0, 450}, {3, 300}},
		step:  2000,
	},
	// In Klondike with one card a king at the bottom of a column counts
	// for more, next to a scan that goes deep and one that likes a short
	// way.
	"klondike-1": {
		scans: []scan{
			{name: "kings", tune: map[string]int{"king": 20}},
			{name: "deep", deep: true},
			{name: "short", tune: map[string]int{"depth": 4}},
		},
		first: []turn{{0, 150}, {1, 150}, {0, 650}},
		step:  2000,
	},
	// With three cards no few scans did better than one: it goes deep,
	// and counts the order of the columns for more than a card that is up.
	"klondike-3": {
		scans: []scan{
			{name: "deep-order", deep: true, tune: map[string]int{"done": 10, "link": 10}},
		},
		step: 1 << 30,
	},
	// Pas Seul goes through the stock once, so a card that goes up early
	// is often one that is missed later: the order of the columns counts
	// for more here as well.
	"pas-seul": {
		scans: []scan{
			{name: "order", tune: map[string]int{"done": 10, "link": 10}},
			{name: "half", tune: map[string]int{"done": 50}},
			{name: "stock", tune: map[string]int{"stock": 6}},
		},
		first: []turn{{2, 400}},
		step:  500,
	},
	// In Spider the scans differ in what they like most: runs of a suit,
	// or few cards out of order.
	"spider-1": {
		scans: []scan{
			{name: "breaks", tune: map[string]int{"sbreak": 40, "sbreak1": 12}},
			{name: "deep-suits", deep: true, tune: map[string]int{"ssuit": 50}},
		},
		first: []turn{{1, 400}, {0, 450}},
		step:  500,
	},
	"spider-2": {
		scans: []scan{
			{name: "best"},
			{name: "breaks", tune: map[string]int{"sbreak": 40, "sbreak1": 12}},
			{name: "suits", tune: map[string]int{"ssuit": 50}},
		},
		first: []turn{{2, 900}},
		step:  2000,
	},
	// With four suits a small change sends a search another way, and
	// any of them wins only a part of the deals: five scans, that differ
	// in how much a long way counts and in what they like most.
	"spider-4": {
		scans: []scan{
			{name: "short", tune: map[string]int{"depth": 4}},
			{name: "flat", tune: map[string]int{"depth": 0}},
			{name: "empty", tune: map[string]int{"sempty": 80}},
			{name: "open", tune: map[string]int{"sclose": 50, "sdeep": 10}},
			{name: "suits", tune: map[string]int{"ssuit": 50}},
		},
		first: []turn{{4, 1600}},
		step:  500,
	},
	"yukon": {
		scans: []scan{
			{name: "short", tune: map[string]int{"depth": 4}},
			{name: "deep-order", deep: true, tune: map[string]int{"done": 10, "link": 10}},
		},
		first: []turn{{1, 100}, {0, 150}, {1, 100}},
		step:  2000,
	},
	"bakers-dozen": {
		scans: []scan{
			{name: "short", tune: map[string]int{"depth": 4}},
			{name: "quarter", tune: map[string]int{"done": 25}},
			{name: "dig", tune: map[string]int{"next": 30, "blocked": 40}},
		},
		first: []turn{{2, 150}, {1, 150}, {2, 50}},
		step:  500,
	},
	"fortress": {
		scans: []scan{
			{name: "deep-order", deep: true, tune: map[string]int{"done": 10, "link": 10}},
			{name: "dig", tune: map[string]int{"next": 30, "blocked": 40}},
			{name: "order", tune: map[string]int{"done": 10, "link": 10}},
		},
		first: []turn{{1, 250}, {0, 250}},
		step:  500,
	},
}

// planOf returns the plan of a game.
func planOf(v *solitaire.Variant) *plan {
	if p := plans[v.Name]; p != nil {
		return p
	}
	return one
}
