package search

import (
	"context"
	"fmt"
	"os"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/maussoft/cards4win/internal/solitaire"
)

// TestCalibrate tells how the solver does on the first N games of the
// games in ONLY (all when empty), with the weights in W changed, to tune
// the heuristics. It is skipped unless N is set:
//
//	ONLY=spider-4 N=100 W=ssuit=25,sbreak=20 go test ./internal/search -run Calibrate -v -timeout 2h
func TestCalibrate(t *testing.T) {
	only := os.Getenv("ONLY")
	count, _ := strconv.Atoi(os.Getenv("N"))
	if count == 0 {
		t.Skip()
	}
	for kv := range strings.SplitSeq(os.Getenv("W"), ",") {
		if k, v, ok := strings.Cut(kv, "="); ok {
			if _, known := weights[k]; !known {
				t.Fatalf("unknown weight %s", k)
			}
			weights[k], _ = strconv.Atoi(v)
		}
	}
	for _, v := range solitaire.Variants {
		if only != "" && !strings.Contains(","+only+",", ","+v.Name+",") {
			continue
		}
		var mu sync.Mutex
		won, ex, nodes, moves := 0, 0, 0, 0
		var el time.Duration
		var wg sync.WaitGroup
		jobs := make(chan int)
		for range 16 {
			wg.Go(func() {
				for n := range jobs {
					r := Solve(context.Background(), v, n, Options{Nodes: 300000, Timeout: 2 * time.Minute})
					mu.Lock()
					nodes += r.Nodes
					el += r.Elapsed
					if r.Status == Won {
						won++
						moves += len(PlayerMoves(r.Game))
					} else if r.Status == Exhausted {
						ex++
					}
					mu.Unlock()
				}
			})
		}
		for n := 1; n <= count; n++ {
			jobs <- n
		}
		close(jobs)
		wg.Wait()
		fmt.Printf("%-14s won %3d exh %3d  avg nodes %7d  cpu %7.1fs  avg moves %5.1f\n", v.Name, won, ex, nodes/count, el.Seconds(), float64(moves)/float64(max(won, 1)))
	}
}
