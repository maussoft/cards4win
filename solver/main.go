// Command solver finds the moves that win the games of cards4win and keeps
// them in a SQLite database.
//
//	solver solve                 the games 1 to 2000 of every variant, what is not done yet
//	solver solve -games spider-4 -to 100 -nodes 1000000
//	solver winnable              the numbers of the games that can be won
//	solver stats                 how many of the games were won
//	solver show freecell 1       the moves that win a game
//	solver verify                plays every stored way to win again
//
// Run "solver help <command>" for the flags of a command.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"runtime"
	"runtime/debug"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"text/tabwriter"
	"time"

	"github.com/maussoft/cards4win/internal/solitaire"
	"github.com/maussoft/cards4win/solver/internal/search"
)

const usage = `solver finds the moves that win the games of cards4win.

Usage:

	solver <command> [flags]

Commands:

	solve     look for the moves that win games, and store them
	winnable  list the games that can be won
	stats     tell how many games were tried and won, per game
	show      print the moves that win a game
	verify    play every stored way to win again, to check it
	pack      write the games that can be won, packed, without moves
	daily     write a Game of the Day of every game for every day
	games     list the names of the games

Run "solver help <command>" for the flags of a command.
`

type command struct {
	name, args, about string
	flags             func(fs *flag.FlagSet) func(args []string) error
}

var commands = []command{
	{"solve", "[flags]", "Looks for the moves that win games and stores them. Games that are in\nthe database already are skipped, unless the search gave up and may now\nlook further (-nodes is higher) or -retry is given. Ctrl+C stops it;\nwhat was found is kept.", solveCmd},
	{"winnable", "[flags]", "Lists the numbers of the games that the solver won, per game.", winnableCmd},
	{"stats", "[flags]", "Tells per game how many games were tried and how the searches ended.", statsCmd},
	{"show", "[flags] <game> <number>", "Prints the moves that win a game, as a line that cards4win reads\n(with the moves that the game makes itself), or step by step.", showCmd},
	{"verify", "[flags]", "Plays every stored way to win again and checks that it wins.", verifyCmd},
	{"pack", "[flags]", "Writes the games that were won, without their moves, a line per game:\nthe name, how many games from game 1 the line covers (1000 is games 1\nto 1000), and a bitset of them in base64: a bit for every game, from the\nlowest bit of the first byte.", packCmd},
	{"daily", "[flags]", "Writes the Game of the Day of every game for every day to a CSV list,\nwhich cards4win embeds: a row with the names of the games, then a row per\nday with the day and a number for each game. A number can be won and does\nnot come back on another day of that game. When no game is left that can\nbe won, the field is empty: no Game of the Day. What is in the list already stays as it\nis, also when more games are won later: only what is missing is filled in.", dailyCmd},
	{"games", "", "Lists the names of the games, as -games takes them.", gamesCmd},
}

func main() {
	if len(os.Args) < 2 {
		fmt.Fprint(os.Stderr, usage)
		os.Exit(2)
	}
	name, args := os.Args[1], os.Args[2:]
	if name == "help" || name == "-h" || name == "--help" {
		if len(args) == 0 {
			fmt.Print(usage)
			return
		}
		name, args = args[0], []string{"-h"}
	}
	for _, c := range commands {
		if c.name != name {
			continue
		}
		fs := flag.NewFlagSet(c.name, flag.ExitOnError)
		fs.Usage = func() {
			fmt.Fprintf(fs.Output(), "Usage: solver %s %s\n\n%s\n\n", c.name, c.args, c.about)
			fs.PrintDefaults()
		}
		run := c.flags(fs)
		fs.Parse(args)
		if err := run(fs.Args()); err != nil {
			fmt.Fprintln(os.Stderr, "solver:", err)
			os.Exit(1)
		}
		return
	}
	fmt.Fprintf(os.Stderr, "solver: unknown command %q\n\n%s", name, usage)
	os.Exit(2)
}

// ---- flags that commands share ----

func dbFlag(fs *flag.FlagSet) *string {
	return fs.String("db", "solutions.db", "the SQLite `file` of the solutions")
}

func gamesFlag(fs *flag.FlagSet) *string {
	return fs.String("games", "all", "the `games` to work on: all, or names with commas, like klondike-1,freecell")
}

func rangeFlags(fs *flag.FlagSet) (from, to *int) {
	return fs.Int("from", 1, "the first game `number`"), fs.Int("to", 2000, "the last game `number`")
}

// variants reads the value of -games.
func variants(list string) ([]*solitaire.Variant, error) {
	if list == "all" || list == "" {
		return solitaire.Variants, nil
	}
	var out []*solitaire.Variant
	for name := range strings.SplitSeq(list, ",") {
		v := solitaire.Find(strings.TrimSpace(name))
		if v == nil {
			return nil, fmt.Errorf("unknown game %q (see: solver games)", name)
		}
		out = append(out, v)
	}
	return out, nil
}

func names(vs []*solitaire.Variant) []string {
	var out []string
	for _, v := range vs {
		out = append(out, v.Name)
	}
	return out
}

func checkRange(from, to int) error {
	if from < 1 || to > solitaire.MaxNumber || from > to {
		return fmt.Errorf("the games go from 1 to %d: -from %d -to %d", solitaire.MaxNumber, from, to)
	}
	return nil
}

// ---- solve ----

func solveCmd(fs *flag.FlagSet) func([]string) error {
	path, games := dbFlag(fs), gamesFlag(fs)
	from, to := rangeFlags(fs)
	workers := fs.Int("workers", runtime.NumCPU(), "how many games are solved at once")
	nodes := fs.Int("nodes", 300000, "how many positions a search looks at before it gives up, 0 is no limit")
	timeout := fs.Duration("timeout", 2*time.Minute, "how long a search may take before it gives up, with making the way to win shorter, 0 is no limit")
	retry := fs.Bool("retry", false, "try the games again where the search gave up or found no way to win")
	raw := fs.Bool("raw", false, "store a way to win as found, without making it shorter")
	verbose := fs.Bool("v", false, "print a line for every game")
	mem := fs.String("mem", "50%", "how much memory the solver aims to stay under: a `size` like 16GiB or 8000MB, a share of the memory of the computer like 50%, or off; GOMEMLIMIT is used when this flag is not given")
	return func([]string) error {
		vs, err := variants(*games)
		if err != nil {
			return err
		}
		if err := checkRange(*from, *to); err != nil {
			return err
		}
		if *workers < 1 {
			return errors.New("-workers must be 1 or more")
		}
		d, err := openDB(*path)
		if err != nil {
			return err
		}
		defer d.Close()
		ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
		defer stop()
		limit, err := memoryLimit(*mem, flagGiven(fs, "mem"))
		if err != nil {
			return err
		}
		// The search makes many small things that live short: the
		// collector can wait longer for them, as long as the memory
		// stays under the limit. Without a limit it waits less.
		if limit > 0 {
			debug.SetMemoryLimit(limit)
			debug.SetGCPercent(400)
		} else if os.Getenv("GOMEMLIMIT") != "" {
			debug.SetGCPercent(400)
		}
		return solve(ctx, d, vs, solveOptions{
			from: *from, to: *to, workers: *workers, retry: *retry, verbose: *verbose,
			mem:    debug.SetMemoryLimit(-1),
			search: search.Options{Nodes: *nodes, Timeout: *timeout, Raw: *raw},
		})
	}
}

// flagGiven tells whether a flag was on the command line.
func flagGiven(fs *flag.FlagSet, name string) bool {
	given := false
	fs.Visit(func(f *flag.Flag) { given = given || f.Name == name })
	return given
}

// memoryLimit reads the value of -mem: the limit in bytes, or 0 for none.
// When the flag was not given and GOMEMLIMIT is set, the runtime has the
// limit of GOMEMLIMIT already: 0 is returned to leave it as it is.
func memoryLimit(value string, given bool) (int64, error) {
	if !given && os.Getenv("GOMEMLIMIT") != "" {
		return 0, nil
	}
	value = strings.TrimSpace(value)
	if value == "off" || value == "0" {
		return 0, nil
	}
	if pct, ok := strings.CutSuffix(value, "%"); ok {
		n, err := strconv.ParseFloat(pct, 64)
		if err != nil || n <= 0 || n > 100 {
			return 0, fmt.Errorf("-mem %s: a share is from 1%% to 100%%", value)
		}
		total, err := totalMemory()
		if err != nil {
			if !given {
				return 0, nil // the default, on a computer where it is not known
			}
			return 0, fmt.Errorf("-mem %s: %v; give a size like 16GiB", value, err)
		}
		return int64(float64(total) * n / 100), nil
	}
	return parseSize(value)
}

// parseSize reads a size like 16GiB, 16G, 8000MB or 1024 (bytes).
func parseSize(value string) (int64, error) {
	units := []struct {
		suffix string
		size   float64
	}{
		{"TiB", 1 << 40}, {"GiB", 1 << 30}, {"MiB", 1 << 20}, {"KiB", 1 << 10},
		{"TB", 1e12}, {"GB", 1e9}, {"MB", 1e6}, {"KB", 1e3},
		{"T", 1 << 40}, {"G", 1 << 30}, {"M", 1 << 20}, {"K", 1 << 10}, {"B", 1},
	}
	number, size := value, 1.0
	for _, u := range units {
		if n, ok := strings.CutSuffix(strings.ToUpper(value), strings.ToUpper(u.suffix)); ok {
			number, size = strings.TrimSpace(n), u.size
			break
		}
	}
	n, err := strconv.ParseFloat(number, 64)
	if err != nil || n <= 0 {
		return 0, fmt.Errorf("-mem %s: not a size, a share or off", value)
	}
	if n*size < 64<<20 {
		return 0, fmt.Errorf("-mem %s: give at least 64MiB", value)
	}
	return int64(n * size), nil
}

// totalMemory returns the memory of the computer, from /proc/meminfo.
func totalMemory() (int64, error) {
	data, err := os.ReadFile("/proc/meminfo")
	if err != nil {
		return 0, errors.New("the memory of this computer is not known")
	}
	for line := range strings.SplitSeq(string(data), "\n") {
		if rest, ok := strings.CutPrefix(line, "MemTotal:"); ok {
			kb, err := strconv.ParseInt(strings.TrimSpace(strings.TrimSuffix(strings.TrimSpace(rest), "kB")), 10, 64)
			if err == nil {
				return kb << 10, nil
			}
		}
	}
	return 0, errors.New("no MemTotal in /proc/meminfo")
}

// ---- winnable ----

func winnableCmd(fs *flag.FlagSet) func([]string) error {
	path, games := dbFlag(fs), gamesFlag(fs)
	from, to := rangeFlags(fs)
	format := fs.String("format", "ranges", "how to write them: ranges (1-3,5,8-9), lines (game and number) or csv")
	return func([]string) error {
		vs, err := variants(*games)
		if err != nil {
			return err
		}
		d, err := openDB(*path)
		if err != nil {
			return err
		}
		defer d.Close()
		rows, err := d.games(names(vs), *from, *to, true)
		if err != nil {
			return err
		}
		byVariant := map[string][]int{}
		for _, r := range rows {
			byVariant[r.Variant] = append(byVariant[r.Variant], r.Number)
		}
		w := bufferedStdout()
		defer w.Flush()
		switch *format {
		case "ranges":
			for _, v := range vs {
				fmt.Fprintf(w, "%s: %s\n", v.Name, ranges(byVariant[v.Name]))
			}
		case "lines":
			for _, r := range rows {
				fmt.Fprintf(w, "%s %d\n", r.Variant, r.Number)
			}
		case "csv":
			fmt.Fprintln(w, "variant,number,moves")
			for _, r := range rows {
				fmt.Fprintf(w, "%s,%d,%d\n", r.Variant, r.Number, r.Moves)
			}
		default:
			return fmt.Errorf("unknown -format %q", *format)
		}
		return nil
	}
}

// ranges writes sorted numbers short: 1-3,5,8-9.
func ranges(numbers []int) string {
	var b strings.Builder
	for i := 0; i < len(numbers); {
		j := i
		for j+1 < len(numbers) && numbers[j+1] == numbers[j]+1 {
			j++
		}
		if b.Len() > 0 {
			b.WriteByte(',')
		}
		b.WriteString(strconv.Itoa(numbers[i]))
		if j > i {
			fmt.Fprintf(&b, "-%d", numbers[j])
		}
		i = j + 1
	}
	return b.String()
}

// ---- stats ----

func statsCmd(fs *flag.FlagSet) func([]string) error {
	path, games := dbFlag(fs), gamesFlag(fs)
	from, to := rangeFlags(fs)
	return func([]string) error {
		vs, err := variants(*games)
		if err != nil {
			return err
		}
		d, err := openDB(*path)
		if err != nil {
			return err
		}
		defer d.Close()
		rows, err := d.games(names(vs), *from, *to, false)
		if err != nil {
			return err
		}
		type sum struct {
			tried, won, exhausted, gaveUp, moves, bytes int
			millis                                      int64
		}
		sums := map[string]*sum{}
		var total sum
		for _, r := range rows {
			s := sums[r.Variant]
			if s == nil {
				s = &sum{}
				sums[r.Variant] = s
			}
			for _, s := range []*sum{s, &total} {
				s.tried++
				s.millis += r.Millis
				switch r.Status {
				case "won":
					s.won++
					s.moves += r.Moves
					s.bytes += len(r.Solution)
				case "exhausted":
					s.exhausted++
				default:
					s.gaveUp++
				}
			}
		}
		w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', tabwriter.AlignRight)
		fmt.Fprintln(w, "game\ttried\twon\tno win\tgave up\twon %\tmoves\tbytes\tcpu time\t")
		line := func(name string, s *sum) {
			pct, moves, size := "-", "-", "-"
			if s.tried > 0 {
				pct = fmt.Sprintf("%.1f", 100*float64(s.won)/float64(s.tried))
			}
			if s.won > 0 {
				moves = fmt.Sprintf("%.1f", float64(s.moves)/float64(s.won))
				size = fmt.Sprintf("%.1f", float64(s.bytes)/float64(s.won))
			}
			fmt.Fprintf(w, "%s\t%d\t%d\t%d\t%d\t%s\t%s\t%s\t%s\t\n", name, s.tried, s.won, s.exhausted, s.gaveUp,
				pct, moves, size, (time.Duration(s.millis) * time.Millisecond).Round(time.Second))
		}
		for _, v := range vs {
			if s := sums[v.Name]; s != nil {
				line(v.Name, s)
			} else {
				line(v.Name, &sum{})
			}
		}
		if len(vs) > 1 {
			line("total", &total)
		}
		w.Flush()
		fmt.Println("\nmoves and bytes are averages of the games won: the moves of the player, and their size packed.")
		fmt.Println("no win: the solver tried every move it considers. gave up: it ran into -nodes or -timeout.")
		return nil
	}
}

// ---- show ----

func showCmd(fs *flag.FlagSet) func([]string) error {
	path := dbFlag(fs)
	steps := fs.Bool("steps", false, "print the moves one by one, in words")
	return func(args []string) error {
		if len(args) != 2 {
			fs.Usage()
			os.Exit(2)
		}
		v := solitaire.Find(args[0])
		if v == nil {
			return fmt.Errorf("unknown game %q (see: solver games)", args[0])
		}
		number, err := strconv.Atoi(args[1])
		if err != nil {
			return fmt.Errorf("not a game number: %q", args[1])
		}
		d, err := openDB(*path)
		if err != nil {
			return err
		}
		defer d.Close()
		rows, err := d.games([]string{v.Name}, number, number, false)
		if err != nil {
			return err
		}
		if len(rows) == 0 {
			return fmt.Errorf("%s %d has not been tried", v.Name, number)
		}
		r := rows[0]
		if r.Status != "won" {
			fmt.Printf("%s %d: no way to win was found (%s after %d positions)\n", v.Name, number, r.Status, r.Nodes)
			return nil
		}
		moves, err := search.Decode(v, number, r.Solution)
		if err != nil {
			return err
		}
		g, ok := search.Play(v, number, moves)
		if !ok || !g.Won {
			return fmt.Errorf("%s %d: the stored moves do not win the game", v.Name, number)
		}
		if !*steps {
			fmt.Println(g)
			return nil
		}
		fmt.Printf("%s %d, won in %d moves (%d bytes packed):\n\n", v.Title, number, len(moves), len(r.Solution))
		describe(v, number, moves)
		return nil
	}
}

// describe prints the moves of the player in words.
func describe(v *solitaire.Variant, number int, moves []solitaire.Move) {
	g := solitaire.New(v, number)
	finish := func() {
		for {
			m, ok := g.Auto(solitaire.AutoSafe)
			if !ok {
				return
			}
			s := g.Stacks[m.Source]
			card, _ := s.Top()
			g.Do(m)
			fmt.Printf("        %s goes up by itself\n", cardName(card))
		}
	}
	finish()
	for i, m := range moves {
		switch m.Action {
		case solitaire.Click:
			fmt.Printf("%4d.  click the %s\n", i+1, stackName(g, m.Stack))
		case solitaire.Drag:
			s := g.Stacks[m.Source]
			card := s.Cards[len(s.Cards)-m.Amount]
			what := cardName(card)
			if m.Amount > 1 {
				what = fmt.Sprintf("%s and %d cards on it", what, m.Amount-1)
			}
			fmt.Printf("%4d.  %s from %s to %s\n", i+1, what, stackName(g, m.Source), stackName(g, m.Target))
		}
		m.Auto = false
		g.Do(m)
		finish()
	}
}

func cardName(c solitaire.Card) string {
	rank := []string{"", "A", "2", "3", "4", "5", "6", "7", "8", "9", "10", "J", "Q", "K"}[c.Rank]
	return rank + []string{"♣", "♦", "♥", "♠"}[c.Suit]
}

// stackName names a stack by what it is and which one of its kind it is.
func stackName(g *solitaire.Game, stack int) string {
	s := g.Stacks[stack]
	kind := map[solitaire.Kind]string{
		solitaire.Deck: "stock", solitaire.Waste: "waste", solitaire.Ace: "foundation",
		solitaire.Free: "cell", solitaire.SpiderAce: "foundation", solitaire.GolfWaste: "waste",
	}[s.Kind]
	if kind == "" {
		kind = "column"
	}
	of := g.Of(s.Kind)
	if len(of) == 1 {
		return kind
	}
	return fmt.Sprintf("%s %d", kind, slices.Index(of, stack)+1)
}

// ---- verify ----

func verifyCmd(fs *flag.FlagSet) func([]string) error {
	path, games := dbFlag(fs), gamesFlag(fs)
	from, to := fs.Int("from", 1, "the first game `number`"), fs.Int("to", solitaire.MaxNumber, "the last game `number`")
	return func([]string) error {
		vs, err := variants(*games)
		if err != nil {
			return err
		}
		d, err := openDB(*path)
		if err != nil {
			return err
		}
		defer d.Close()
		rows, err := d.games(names(vs), *from, *to, true)
		if err != nil {
			return err
		}
		bad := 0
		for _, r := range rows {
			v := solitaire.Find(r.Variant)
			moves, err := search.Decode(v, r.Number, r.Solution)
			if err == nil {
				if g, ok := search.Play(v, r.Number, moves); !ok || !g.Won {
					err = errors.New("the moves do not win the game")
				}
			}
			if err != nil {
				bad++
				fmt.Printf("%s %d: %v\n", r.Variant, r.Number, err)
			}
		}
		fmt.Printf("%d ways to win checked, %d wrong\n", len(rows), bad)
		if bad > 0 {
			return errors.New("not all ways to win are right")
		}
		return nil
	}
}

// ---- games ----

func gamesCmd(fs *flag.FlagSet) func([]string) error {
	return func([]string) error {
		w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
		for _, v := range solitaire.Variants {
			fmt.Fprintf(w, "%s\t%s\n", v.Name, v.Title)
		}
		return w.Flush()
	}
}
