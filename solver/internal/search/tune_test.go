package search

import (
	"context"
	"encoding/csv"
	"fmt"
	"math"
	"os"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"

	"github.com/maussoft/cards4win/internal/solitaire"
)

// The plans in scans.go are not guessed. TestTune measures every candidate
// scan on its own on a sample of deals, and TestPlan works out from those
// numbers which few of them do best together, and with which turns. Both
// are skipped unless they are asked for. Pick a plan on one sample of deals
// and see how it does on another one: a plan that wins two deals in a
// hundred more on the deals that it was picked on may win fewer elsewhere.

// candidates are the scans that TestTune measures.
var candidates = []scan{
	// the games with cells: with and without the idle moves
	{name: "best"},
	{name: "strict", strict: true},
	{name: "aside30", aside: 30},
	{name: "aside100", aside: 100},
	{name: "deep", deep: true},
	{name: "deep-aside", deep: true, aside: 100},
	{name: "deep-strict", deep: true, strict: true},
	{name: "strict-cells", strict: true, tune: map[string]int{"cell": 20}},
	{name: "strict-empty", strict: true, tune: map[string]int{"empty": 40}},
	{name: "strict-dig", strict: true, tune: map[string]int{"next": 30, "blocked": 40}},
	{name: "strict-flat", strict: true, tune: map[string]int{"next": 5, "blocked": 10, "link": 6}},
	{name: "best-cells", tune: map[string]int{"cell": 20}},
	// the games with cells: less for a card that is up, more for the order
	// of the columns, and a long way that counts for more or less
	{name: "s-done50", strict: true, tune: map[string]int{"done": 50}},
	{name: "s-done25", strict: true, tune: map[string]int{"done": 25}},
	{name: "s-done25-dig", strict: true, tune: map[string]int{"done": 25, "next": 30, "blocked": 40}},
	{name: "s-done10-link", strict: true, tune: map[string]int{"done": 10, "link": 10}},
	{name: "s-dive", strict: true, tune: map[string]int{"depth": -2}},
	{name: "s-dive5", strict: true, tune: map[string]int{"depth": -5}},
	{name: "s-flat0", strict: true, tune: map[string]int{"depth": 0}},
	{name: "s-short", strict: true, tune: map[string]int{"depth": 4}},
	{name: "s-done25-dive", strict: true, tune: map[string]int{"done": 25, "depth": -2}},
	{name: "s-done50-cells", strict: true, tune: map[string]int{"done": 50, "cell": 20}},
	{name: "b-done50-cells", tune: map[string]int{"done": 50, "cell": 20}},
	{name: "s-done10", strict: true, tune: map[string]int{"done": 10}},
	{name: "s-done0-link", strict: true, tune: map[string]int{"done": 0, "link": 10}},
	{name: "s-done10-link-cells", strict: true, tune: map[string]int{"done": 10, "link": 10, "cell": 20}},
	{name: "s-done10-link20", strict: true, tune: map[string]int{"done": 10, "link": 20}},
	{name: "s-done10-link-dig", strict: true, tune: map[string]int{"done": 10, "link": 10, "next": 30, "blocked": 40}},
	{name: "s-done10-link-dive", strict: true, tune: map[string]int{"done": 10, "link": 10, "depth": -1}},
	{name: "a-done10-link", aside: 30, tune: map[string]int{"done": 10, "link": 10}},
	// all games
	{name: "order", tune: map[string]int{"done": 10, "link": 10}},
	{name: "done25", tune: map[string]int{"done": 25}},
	{name: "done50", tune: map[string]int{"done": 50}},
	{name: "dive", tune: map[string]int{"depth": -2}},
	{name: "flat", tune: map[string]int{"depth": 0}},
	{name: "short", tune: map[string]int{"depth": 4}},
	{name: "deep-order", deep: true, tune: map[string]int{"done": 10, "link": 10}},
	{name: "deep-done25", deep: true, tune: map[string]int{"done": 25}},
	// the games with closed cards and a stock
	{name: "open", tune: map[string]int{"close": 60}},
	{name: "open-done25", tune: map[string]int{"close": 60, "done": 25}},
	{name: "stock0", tune: map[string]int{"stock": 0}},
	{name: "stock6", tune: map[string]int{"stock": 6}},
	{name: "empty40", tune: map[string]int{"empty": 40}},
	{name: "king20", tune: map[string]int{"king": 20}},
	{name: "ps-waste", tune: map[string]int{"pwaste": 25}},
	{name: "ps-block", tune: map[string]int{"pblocked": 40, "pnext": 30}},
	{name: "ps-done25", tune: map[string]int{"done": 25, "pblocked": 30}},
	// the open games
	{name: "dig", tune: map[string]int{"next": 30, "blocked": 40}},
	{name: "flat-dig", tune: map[string]int{"next": 5, "blocked": 10, "link": 6}},
	{name: "order-dig", tune: map[string]int{"done": 10, "link": 10, "next": 30, "blocked": 40}},
	// Spider
	{name: "sp-empty", tune: map[string]int{"sempty": 80}},
	{name: "sp-suit", tune: map[string]int{"ssuit": 50}},
	{name: "sp-break", tune: map[string]int{"sbreak": 40, "sbreak1": 12}},
	{name: "sp-open", tune: map[string]int{"sclose": 50, "sdeep": 10}},
	{name: "sp-order", tune: map[string]int{"done": 10, "ssuit": 40}},
	{name: "deep-sp-suit", deep: true, tune: map[string]int{"ssuit": 50}},
}

// TestTune writes how every candidate scan does on its own on the deals in
// DEALS of the game in GAME, with at most CAP games looked at (300000 when
// it is not set), as a line for every scan and deal: the scan, the deal,
// how the search ended, the games that it looked at and the moves that win.
// SCANS are the names of the candidates to measure, all when empty.
//
//	TUNE=fortress.csv GAME=fortress DEALS=101-200 go test ./internal/search -run Tune -timeout 0
func TestTune(t *testing.T) {
	out := os.Getenv("TUNE")
	if out == "" {
		t.Skip()
	}
	v := solitaire.Find(os.Getenv("GAME"))
	if v == nil {
		t.Fatalf("no game %q in GAME", os.Getenv("GAME"))
	}
	limit := capOf(t)
	var deals []int
	for part := range strings.SplitSeq(os.Getenv("DEALS"), ",") {
		a, b, ok := strings.Cut(strings.TrimSpace(part), "-")
		from, _ := strconv.Atoi(a)
		to := from
		if ok {
			to, _ = strconv.Atoi(b)
		}
		for n := from; n <= to && n > 0; n++ {
			deals = append(deals, n)
		}
	}
	if len(deals) == 0 {
		t.Fatal("no deals in DEALS, like 101-200,1941")
	}
	only := os.Getenv("SCANS")
	f, err := os.Create(out)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	type job struct {
		sc   scan
		deal int
	}
	jobs := make(chan job)
	var mu sync.Mutex
	var wg sync.WaitGroup
	for range 15 {
		wg.Go(func() {
			for j := range jobs {
				p := &plan{scans: []scan{j.sc}, step: 1 << 30}
				r := Solve(context.Background(), v, j.deal, Options{Nodes: limit, Raw: true, plan: p})
				moves := 0
				if r.Game != nil {
					moves = len(PlayerMoves(r.Game))
				}
				mu.Lock()
				fmt.Fprintf(f, "%s,%d,%s,%d,%d\n", j.sc.name, j.deal, r.Status, r.Nodes, moves)
				mu.Unlock()
			}
		})
	}
	for _, sc := range candidates {
		if only != "" && !strings.Contains(","+only+",", ","+sc.name+",") {
			continue
		}
		for _, d := range deals {
			jobs <- job{sc, d}
		}
	}
	close(jobs)
	wg.Wait()
}

// capOf returns the limit of games in CAP, or 300000, the limit of the
// solver.
func capOf(t *testing.T) int {
	limit := 300000
	if s := os.Getenv("CAP"); s != "" {
		n, err := strconv.Atoi(s)
		if err != nil || n <= 0 {
			t.Fatalf("CAP is %q, not a number of games", s)
		}
		limit = n
	}
	return limit
}

// A table is what TestTune measured: the games that a scan looks at to win
// a deal, by the name of the scan and the deal.
type table struct {
	names []string // the scans, in the order of the files
	need  map[string]map[int]int
	deals []int // the deals that every scan was measured on
	limit int   // the games after which a scan gave up, 0 when none did
}

// never is the need of a deal that a scan did not win.
const never = math.MaxInt

func readTable(t *testing.T, paths []string) *table {
	tb := &table{need: map[string]map[int]int{}}
	for _, path := range paths {
		f, err := os.Open(path)
		if err != nil {
			t.Fatal(err)
		}
		rows, err := csv.NewReader(f).ReadAll()
		f.Close()
		if err != nil {
			t.Fatal(err)
		}
		for _, row := range rows {
			if len(row) < 4 {
				t.Fatalf("%s: a line with %d fields", path, len(row))
			}
			name := row[0]
			deal, _ := strconv.Atoi(row[1])
			need := never
			nodes, _ := strconv.Atoi(row[3])
			switch Status(row[2]) {
			case Won:
				need = nodes
			case GaveUp:
				tb.limit = max(tb.limit, nodes)
			}
			if tb.need[name] == nil {
				tb.need[name] = map[int]int{}
				tb.names = append(tb.names, name)
			}
			tb.need[name][deal] = need
		}
	}
	if len(tb.names) == 0 {
		t.Fatal("no scans in the files of PLAN")
	}
	for deal := range tb.need[tb.names[0]] {
		all := true
		for _, name := range tb.names {
			if _, ok := tb.need[name][deal]; !ok {
				all = false
			}
		}
		if all {
			tb.deals = append(tb.deals, deal)
		}
	}
	slices.Sort(tb.deals)
	return tb
}

// try tells what a plan would do on the deals of the table without
// searching them: how many it wins within the limit, and how many games
// it looks at. The scans do not share what they find, so a scan is as far
// with a deal as the turns that it had.
func (tb *table) try(p *plan, limit int) (won, games int) {
	for _, deal := range tb.deals {
		done := make([]int, len(p.scans))
		total, ok := 0, false
		for n := 0; total < limit; n++ {
			i, quota := p.turn(n)
			if need := tb.need[p.scans[i].name][deal]; need <= done[i]+quota {
				total += need - done[i]
				ok = total <= limit
				break
			}
			done[i] += quota
			total += quota
		}
		if ok {
			won++
			games += total
		} else {
			games += limit
		}
	}
	return won, games
}

// quotas are the lengths of a first turn that opening tries.
var quotas = []int{50, 100, 150, 200, 300, 400, 600, 800, 1200, 1600, 2400, 3200}

// opening picks the first turns of a plan the way the presets of Freecell
// Solver were made: time after time the scan and the number of games that
// win the most of the deals that are left, for every game looked at. It
// stops when a turn wins next to nothing.
func (tb *table) opening(scans []scan) []turn {
	done := make([]int, len(scans))
	left := slices.Clone(tb.deals)
	var first []turn
	for range 10 {
		best, most := turn{scan: -1}, 0
		for i, sc := range scans {
			for _, quota := range quotas {
				won := 0
				for _, deal := range left {
					if tb.need[sc.name][deal] <= done[i]+quota {
						won++
					}
				}
				if won > 0 && (best.scan < 0 || won*best.games > most*quota) {
					best, most = turn{i, quota}, won
				}
			}
		}
		if best.scan < 0 || most < max(2, len(tb.deals)/300) {
			break
		}
		done[best.scan] += best.games
		left = slices.DeleteFunc(left, func(deal int) bool {
			return tb.need[scans[best.scan].name][deal] <= done[best.scan]
		})
		if n := len(first); n > 0 && first[n-1].scan == best.scan {
			first[n-1].games += best.games
		} else {
			first = append(first, best)
		}
	}
	return first
}

// TestPlan reads the files that TestTune wrote (PLAN, with commas between
// them) and tells how every scan does on its own, and which one, two,
// three and four of them make the plan that wins the most deals within
// CAP games, and of those the one that looks at the fewest. A plan needs
// a scan that tries every move, so the strict ones do not make one alone.
//
// The files tell nothing about what a scan does after the games that
// TestTune let it look at. So a plan is not tried with more games than
// that: it would make one scan look worse than it is next to a few scans
// that share the games.
//
//	PLAN=fortress.csv go test ./internal/search -run Plan -v
func TestPlan(t *testing.T) {
	paths := os.Getenv("PLAN")
	if paths == "" {
		t.Skip()
	}
	limit := capOf(t)
	tb := readTable(t, strings.Split(paths, ","))
	if tb.limit > 0 && limit > tb.limit {
		fmt.Printf("the scans were measured with at most %d games, not %d\n", tb.limit, limit)
		limit = tb.limit
	}
	known := map[string]scan{}
	for _, sc := range candidates {
		known[sc.name] = sc
	}
	fmt.Printf("%d deals, %d scans, at most %d games\n", len(tb.deals), len(tb.names), limit)
	type alone struct {
		sc         scan
		won, games int
	}
	var pool []alone
	some := 0
	for _, deal := range tb.deals {
		if slices.ContainsFunc(tb.names, func(name string) bool { return tb.need[name][deal] != never }) {
			some++
		}
	}
	for _, name := range tb.names {
		sc, ok := known[name]
		if !ok {
			t.Fatalf("%s is not one of the candidates", name)
		}
		won, games := tb.try(&plan{scans: []scan{sc}, step: 1 << 30}, limit)
		pool = append(pool, alone{sc, won, games})
		fmt.Printf("  %-22s won %4d, %7d games a deal\n", name, won, games/len(tb.deals))
	}
	fmt.Printf("  won by at least one scan: %d\n", some)
	// The scans that do best on their own are the ones to mix.
	slices.SortStableFunc(pool, func(a, b alone) int {
		if a.won != b.won {
			return b.won - a.won
		}
		return a.games - b.games
	})
	pool = pool[:min(len(pool), 12)]
	for k := 1; k <= min(4, len(pool)); k++ {
		var best *plan
		bestWon, bestGames := -1, 0
		var pick func(from int, scans []scan)
		pick = func(from int, scans []scan) {
			if len(scans) < k {
				for i := from; i < len(pool); i++ {
					pick(i+1, append(slices.Clone(scans), pool[i].sc))
				}
				return
			}
			if !slices.ContainsFunc(scans, func(sc scan) bool { return !sc.strict }) {
				return
			}
			steps, first := []int{1 << 30}, []turn(nil)
			if k > 1 {
				steps, first = []int{500, 2000}, tb.opening(scans)
			}
			for _, step := range steps {
				p := &plan{scans: scans, first: first, step: step}
				if won, games := tb.try(p, limit); won > bestWon || won == bestWon && games < bestGames {
					best, bestWon, bestGames = p, won, games
				}
			}
		}
		pick(0, nil)
		if best == nil {
			continue
		}
		fmt.Printf("%d scans: won %d, %d games a deal:", k, bestWon, bestGames/len(tb.deals))
		for _, sc := range best.scans {
			fmt.Printf(" %s", sc.name)
		}
		if k > 1 {
			fmt.Printf(", first")
			for _, tn := range best.first {
				fmt.Printf(" %s %d", best.scans[tn.scan].name, tn.games)
			}
			fmt.Printf(", then %d each", best.step)
		}
		fmt.Println()
	}
}
