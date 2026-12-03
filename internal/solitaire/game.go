package solitaire

import (
	"fmt"
	"strconv"
	"strings"
)

// MaxNumber is the highest number of a game, as in the FreeCell of Windows.
const MaxNumber = 1000000

// Action is what a move does.
type Action byte

const (
	Click       Action = 'c' // a click on a stack: deal from the stock
	DoubleClick Action = 'd' // a double click on a stack: put its top card away
	Drag        Action = 'm' // take cards off a stack and put them on another
)

// Move is a move of a game.
type Move struct {
	Action Action
	Stack  int // of a click and a double click
	// Of a drag: the stack that the cards come from, how many there are and
	// the stack that they go to.
	Source, Amount, Target int
	// Auto tells that the game made the move itself, after the move of the
	// player before it. Undo takes it back together with that move.
	Auto bool
}

// Variant is a game that can be played: its stacks and what is special
// about it. What is nil is not there.
type Variant struct {
	Name  string // as in a saved game, like "klondike-3"
	Title string // as in the menu
	Decks int    // of 52 cards

	// layout returns the stacks, empty.
	layout func() []*Stack
	// startup deals the cards of a game number.
	startup func(g *Game)
	// turn runs after startup and after every move: it does what the rules
	// do by themselves and sets what the stacks allow.
	turn func(g *Game)
	// click and doubleClick do a click on a stack, and tell whether
	// anything changed.
	click, doubleClick func(g *Game, stack int) bool
	// auto returns a move that is safe to make for the player.
	auto func(g *Game) (Move, bool)
	// refused tells why a click on a stack does nothing, or "".
	refused func(g *Game, stack int) string
}

// Variants are the games, in the order of the menu.
var Variants = []*Variant{
	Klondike(1), Klondike(3),
	FreeCell(),
	SpiderGame(1), SpiderGame(2), SpiderGame(4),
}

// Find returns the variant of a name, or nil.
func Find(name string) *Variant {
	for _, v := range Variants {
		if v.Name == name {
			return v
		}
	}
	return nil
}

// Game is a game that is being played.
type Game struct {
	Variant *Variant
	Number  int
	Moves   []Move
	Won     bool
	Stacks  []*Stack

	kinds map[Kind][]int
}

// New deals the game of a number.
func New(v *Variant, number int) *Game {
	g := &Game{Variant: v, Number: number, Stacks: v.layout(), kinds: map[Kind][]int{}}
	for i, s := range g.Stacks {
		g.kinds[s.Kind] = append(g.kinds[s.Kind], i)
	}
	v.startup(g)
	g.afterMove()
	return g
}

// Replay deals the game of a number and makes moves in it. A move that
// cannot be made ends it: the game is as far as the moves were good.
func Replay(v *Variant, number int, moves []Move) *Game {
	g := New(v, number)
	for _, m := range moves {
		if !g.Do(m) {
			break
		}
	}
	return g
}

// Of returns the stacks of a kind, as indexes in Stacks.
func (g *Game) Of(kind Kind) []int { return g.kinds[kind] }

func (g *Game) stack(i int) *Stack {
	if i < 0 || i >= len(g.Stacks) {
		return nil
	}
	return g.Stacks[i]
}

func (g *Game) afterMove() {
	if g.Variant.turn != nil {
		g.Variant.turn(g)
	}
	done := 0
	for _, s := range g.Stacks {
		if s.Foundation {
			done += len(s.Cards)
		}
	}
	g.Won = done == g.Variant.Decks*52
}

// Do makes a move. It reports whether the move was made: a move against
// the rules changes nothing.
func (g *Game) Do(m Move) bool {
	if g.Won {
		return false
	}
	changed := false
	switch m.Action {
	case Click:
		changed = g.stack(m.Stack) != nil && g.Variant.click != nil && g.Variant.click(g, m.Stack)
	case DoubleClick:
		changed = g.stack(m.Stack) != nil && g.Variant.doubleClick != nil && g.Variant.doubleClick(g, m.Stack)
	case Drag:
		changed = g.drag(m.Source, m.Amount, m.Target)
	}
	if changed {
		g.Moves = append(g.Moves, m)
		g.afterMove()
	}
	return changed
}

// CanMove tells whether a number of cards may go from a stack to another.
func (g *Game) CanMove(source, amount, target int) bool {
	s, t := g.stack(source), g.stack(target)
	if s == nil || t == nil || source == target || amount < 1 || amount > len(s.Cards) {
		return false
	}
	return s.CanDrag(len(s.Cards)-amount) && t.Accepts(s.Cards[len(s.Cards)-amount:])
}

func (g *Game) drag(source, amount, target int) bool {
	if !g.CanMove(source, amount, target) {
		return false
	}
	g.Stacks[target].push(g.Stacks[source].pop(amount)...)
	return true
}

// putAway moves the top card of a stack to the first stack of a kind that
// accepts it.
func (g *Game) putAway(stack int, kind Kind) bool {
	for _, target := range g.Of(kind) {
		if g.drag(stack, 1, target) {
			return true
		}
	}
	return false
}

// Auto returns a move that the game can make for the player: one that is
// never a mistake. The move has Auto set.
func (g *Game) Auto() (Move, bool) {
	if g.Won || g.Variant.auto == nil {
		return Move{}, false
	}
	m, ok := g.Variant.auto(g)
	m.Auto = true
	return m, ok
}

// Refused tells why a click on a stack does nothing, or "" when there is
// nothing to tell.
func (g *Game) Refused(stack int) string {
	if g.Variant.refused == nil || g.stack(stack) == nil {
		return ""
	}
	return g.Variant.refused(g, stack)
}

// Count is the number of moves that the player made.
func (g *Game) Count() int {
	n := 0
	for _, m := range g.Moves {
		if !m.Auto {
			n++
		}
	}
	return n
}

// Undo returns the game without the last move of the player and the moves
// that the game made after it, or nil when no move was made.
func (g *Game) Undo() *Game {
	n := len(g.Moves)
	for n > 0 && g.Moves[n-1].Auto {
		n--
	}
	if n == 0 {
		return nil
	}
	return Replay(g.Variant, g.Number, g.Moves[:n-1])
}

// Cards is the number of cards in the game.
func (g *Game) Cards() int { return g.Variant.Decks * 52 }

// ---- a game as text ----

const digits = "0123456789abcdefghijklmnopqrstuvwxyz"

// String returns the game as a line of text: the variant, the number and
// the moves, like "klondike-3_123456:c0,m165,d7". A move that the game made
// itself has a capital.
func (g *Game) String() string {
	var b strings.Builder
	fmt.Fprintf(&b, "%s_%d", g.Variant.Name, g.Number)
	for i, m := range g.Moves {
		b.WriteByte(":,"[min(i, 1)])
		action := byte(m.Action)
		if m.Auto {
			action -= 'a' - 'A'
		}
		b.WriteByte(action)
		if m.Action == Drag {
			b.WriteByte(digit(m.Amount))
			b.WriteByte(digit(m.Source))
			b.WriteByte(digit(m.Target))
		} else {
			b.WriteByte(digit(m.Stack))
		}
	}
	return b.String()
}

func digit(v int) byte {
	if v < 0 || v >= len(digits) {
		return '?'
	}
	return digits[v]
}

// Parse reads a game from the text of String.
func Parse(text string) (*Game, error) {
	head, tail, _ := strings.Cut(text, ":")
	name, number, ok := strings.Cut(head, "_")
	v := Find(name)
	n, err := strconv.Atoi(number)
	if !ok || v == nil || err != nil || n < 0 || n > MaxNumber {
		return nil, fmt.Errorf("not a game: %q", head)
	}
	var moves []Move
	for part := range strings.SplitSeq(tail, ",") {
		if part == "" {
			continue
		}
		var m Move
		if part[0] >= 'A' && part[0] <= 'Z' {
			m.Auto = true
			part = string(part[0]+'a'-'A') + part[1:]
		}
		m.Action = Action(part[0])
		values := make([]int, len(part)-1)
		for i := range values {
			if values[i] = strings.IndexByte(digits, part[i+1]); values[i] < 0 {
				return nil, fmt.Errorf("not a move: %q", part)
			}
		}
		switch {
		case (m.Action == Click || m.Action == DoubleClick) && len(values) == 1:
			m.Stack = values[0]
		case m.Action == Drag && len(values) == 3:
			m.Amount, m.Source, m.Target = values[0], values[1], values[2]
		default:
			return nil, fmt.Errorf("not a move: %q", part)
		}
		moves = append(moves, m)
	}
	return Replay(v, n, moves), nil
}

// ---- what variants share ----

// openTops turns the top card of the stacks of a kind face up.
func (g *Game) openTops(kind Kind) {
	for _, i := range g.Of(kind) {
		if s := g.Stacks[i]; len(s.Cards) > 0 {
			s.Cards[len(s.Cards)-1].Open = true
		}
	}
}

// empty counts the stacks of a kind without cards.
func (g *Game) empty(kind Kind) int {
	n := 0
	for _, i := range g.Of(kind) {
		if len(g.Stacks[i].Cards) == 0 {
			n++
		}
	}
	return n
}

// topRun is the number of cards on top of a stack that are a run.
func topRun(s *Stack, follows func(under, on Card) bool) int {
	n := 0
	for n < len(s.Cards) && run(s.Cards[len(s.Cards)-n-1:], follows) {
		n++
	}
	return n
}
