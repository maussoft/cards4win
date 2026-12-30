package main

import (
	"bufio"
	"context"
	"fmt"
	"math"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/maussoft/cards4win/internal/solitaire"
	"github.com/maussoft/cards4win/solver/internal/search"
)

type solveOptions struct {
	from, to, workers int
	retry, verbose    bool
	mem               int64 // the memory limit of the runtime
	search            search.Options
}

type job struct {
	v      *solitaire.Variant
	number int
}

// tally counts how the searches of a variant ended.
type tally struct {
	todo, done, won, exhausted, gaveUp int
}

func (t tally) String() string {
	return fmt.Sprintf("won %d, no win %d, gave up %d", t.won, t.exhausted, t.gaveUp)
}

// solve runs the searches on workers and stores what they find, as they
// find it.
func solve(ctx context.Context, d *db, vs []*solitaire.Variant, opt solveOptions) error {
	// What is to be done: the games that are not in the database, or that
	// may come out otherwise now.
	var jobs []job
	tallies := map[string]*tally{}
	skipped := 0
	for _, v := range vs {
		tried, err := d.tried(v.Name)
		if err != nil {
			return err
		}
		t := &tally{}
		tallies[v.Name] = t
		for n := opt.from; n <= opt.to; n++ {
			if r, ok := tried[n]; ok && !again(r, opt) {
				skipped++
				continue
			}
			jobs = append(jobs, job{v, n})
			t.todo++
		}
	}
	p := newProgress(len(jobs), opt.workers)
	mem := "no memory limit"
	if opt.mem < math.MaxInt64 {
		mem = fmt.Sprintf("memory limit %.1f GiB", float64(opt.mem)/(1<<30))
	}
	p.logf("%d games to solve on %d workers, %d in the database already (-nodes %d, -timeout %s, %s)",
		len(jobs), opt.workers, skipped, opt.search.Nodes, opt.search.Timeout, mem)
	if len(jobs) == 0 {
		return nil
	}

	todo := make(chan job)
	results := make(chan search.Result, opt.workers)
	go func() {
		defer close(todo)
		for _, j := range jobs {
			select {
			case todo <- j:
			case <-ctx.Done():
				return
			}
		}
	}()
	var wg sync.WaitGroup
	for range opt.workers {
		wg.Go(func() {
			for j := range todo {
				r := search.Solve(ctx, j.v, j.number, opt.search)
				if ctx.Err() != nil && r.Status != search.Won {
					return // stopped, not given up: not stored
				}
				results <- r
			}
		})
	}
	go func() { wg.Wait(); close(results) }()

	// One writer: the rows go to the database in batches.
	var batch []row
	flush := func() error {
		if len(batch) == 0 {
			return nil
		}
		err := d.save(batch)
		batch = batch[:0]
		return err
	}
	tick := time.NewTicker(time.Second)
	defer tick.Stop()
	for {
		select {
		case r, ok := <-results:
			if !ok {
				if err := flush(); err != nil {
					return err
				}
				p.finish(ctx.Err() != nil)
				return nil
			}
			batch = append(batch, toRow(r, opt.search.Nodes))
			t := tallies[r.Variant.Name]
			t.done++
			switch r.Status {
			case search.Won:
				t.won++
			case search.Exhausted:
				t.exhausted++
			default:
				t.gaveUp++
			}
			p.add(r)
			if opt.verbose {
				p.logf("%-13s %7d  %-9s %4d moves  %8d positions  %s", r.Variant.Name, r.Number, r.Status,
					movesOf(r), r.Nodes, r.Elapsed.Round(time.Millisecond))
			}
			if t.done == t.todo {
				p.logf("%-13s done: %s", r.Variant.Name, t)
			}
			if len(batch) >= 100 {
				if err := flush(); err != nil {
					return err
				}
			}
		case <-tick.C:
			if err := flush(); err != nil {
				return err
			}
			p.draw()
		}
	}
}

// again tells whether a game in the database is to be tried again.
func again(r row, opt solveOptions) bool {
	switch r.Status {
	case "won":
		return false
	case "exhausted":
		return opt.retry
	default:
		return opt.retry || r.NodeLimit != 0 && (opt.search.Nodes == 0 || opt.search.Nodes > r.NodeLimit)
	}
}

func movesOf(r search.Result) int {
	if r.Game == nil {
		return 0
	}
	return len(search.PlayerMoves(r.Game))
}

func toRow(r search.Result, limit int) row {
	out := row{Variant: r.Variant.Name, Number: r.Number, Status: string(r.Status),
		Nodes: r.Nodes, NodeLimit: limit, Millis: r.Elapsed.Milliseconds()}
	if r.Status == search.Won {
		moves := search.PlayerMoves(r.Game)
		data, err := search.Encode(r.Variant, r.Number, moves)
		if err != nil {
			// Cannot be: the moves were just made. Not stored as won.
			out.Status = string(search.GaveUp)
			return out
		}
		out.Moves, out.Solution = len(moves), data
	}
	return out
}

// ---- the progress line ----

// progress draws a line on a terminal that tells how far the work is, and
// prints log lines above it.
type progress struct {
	total, workers int
	start          time.Time
	tty            bool
	mu             sync.Mutex
	t              tally
	current        string
	drawn          bool
}

func newProgress(total, workers int) *progress {
	fi, err := os.Stderr.Stat()
	tty := err == nil && fi.Mode()&os.ModeCharDevice != 0 && os.Getenv("TERM") != "dumb"
	return &progress{total: total, workers: workers, start: time.Now(), tty: tty}
}

func (p *progress) add(r search.Result) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.t.done++
	switch r.Status {
	case search.Won:
		p.t.won++
	case search.Exhausted:
		p.t.exhausted++
	default:
		p.t.gaveUp++
	}
	p.current = r.Variant.Name
}

func (p *progress) logf(format string, args ...any) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.clear()
	fmt.Fprintf(os.Stderr, format+"\n", args...)
	p.drawLocked()
}

func (p *progress) draw() {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.tty {
		p.drawLocked()
	} else if p.t.done > 0 && int(time.Since(p.start).Seconds())%30 == 0 {
		fmt.Fprintln(os.Stderr, p.line()) // a log or a pipe: now and then
	}
}

func (p *progress) clear() {
	if p.tty && p.drawn {
		fmt.Fprint(os.Stderr, "\r\033[K")
		p.drawn = false
	}
}

func (p *progress) drawLocked() {
	if !p.tty || p.total == 0 {
		return
	}
	fmt.Fprint(os.Stderr, "\r\033[K"+p.line())
	p.drawn = true
}

func (p *progress) line() string {
	const width = 24
	frac := float64(p.t.done) / float64(p.total)
	bar := strings.Repeat("█", int(frac*width)) + strings.Repeat("░", width-int(frac*width))
	elapsed := time.Since(p.start)
	eta := "-"
	if p.t.done > 0 {
		left := time.Duration(float64(elapsed) / float64(p.t.done) * float64(p.total-p.t.done))
		eta = left.Round(time.Second).String()
	}
	return fmt.Sprintf("%s %5.1f%%  %d/%d  %s  %s  elapsed %s  eta %s", bar, 100*frac, p.t.done, p.total,
		p.t, p.current, elapsed.Round(time.Second), eta)
}

func (p *progress) finish(stopped bool) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.clear()
	how := "done"
	if stopped {
		how = "stopped"
	}
	fmt.Fprintf(os.Stderr, "%s: %d of %d games in %s: %s\n", how, p.t.done, p.total,
		time.Since(p.start).Round(time.Second), p.t)
}

func bufferedStdout() *bufio.Writer { return bufio.NewWriterSize(os.Stdout, 64<<10) }
