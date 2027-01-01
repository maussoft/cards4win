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
	Group string // the family of games that it is in the menu with
	Decks int    // of 52 cards
	// WinRate is about how many of the games a good player wins, from 0
	// to 1, for the order of the list of games.
	WinRate float64
	// Difficulty is how hard the game is, as SolSuite rates it, for the
	// list of games. SolSuite does not have Pas Seul: that is rated like
	// its other games of Klondike with one pass.
	Difficulty Difficulty
	// Redeal tells that a click on the empty stock turns the waste over.
	Redeal bool
	// Rules tells how the game is played, in a few paragraphs of plain
	// text, for Help, Rules.
	Rules string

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
	// safe tells whether a card may go up by itself when the automatic
	// moves are made when safe. Nil is the rule of most games: when no card
	// of another suit can need it any more.
	safe func(g *Game, c Card) bool
	// refused tells why a click on a stack does nothing, or "".
	refused func(g *Game, stack int) string
}

// Variants are the games, in the order of the menu.
var Variants = []*Variant{
	Klondike(1), Klondike(3), PasSeul(), Yukon(),
	FreeCell(), EightOffGame(),
	BakersDozenGame(), FortressGame(),
	SpiderGame(1), SpiderGame(2), SpiderGame(4),
	Carpet(), GolfGame(),
}

// Difficulty is how hard a game is.
type Difficulty int

const (
	Easy Difficulty = iota
	Medium
	Hard
)

// Difficulties are the names of the difficulties, from easy to hard.
var Difficulties = []string{"Easy", "Medium", "Hard"}

func (d Difficulty) String() string { return Difficulties[d] }

// Groups are the families of games, in the order of the menu.
var Groups = []string{"Klondike", "FreeCell", "Open Games", "Spider", "More Games"}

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
	// ByHand tells that a closed card on top of a stack stays closed until
	// it is clicked. Otherwise the game turns it over.
	ByHand bool

	kinds map[Kind][]int
}

// New deals the game of a number.
func New(v *Variant, number int) *Game { return Deal(v, number, false) }

// Deal deals the game of a number, in which closed cards are turned over
// by the player when byHand is set.
func Deal(v *Variant, number int, byHand bool) *Game {
	g := &Game{Variant: v, Number: number, Stacks: v.layout(), kinds: map[Kind][]int{}, ByHand: byHand}
	for i, s := range g.Stacks {
		g.kinds[s.Kind] = append(g.kinds[s.Kind], i)
	}
	v.startup(g)
	g.afterMove()
	return g
}

// Replay deals the game of a number and makes moves in it. A move that
// cannot be made ends it: the game is as far as the moves were good.
func Replay(v *Variant, number int, moves []Move) *Game { return replay(v, number, false, moves) }

func replay(v *Variant, number int, byHand bool, moves []Move) *Game {
	g := Deal(v, number, byHand)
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
		changed = g.turnOver(m.Stack) || g.stack(m.Stack) != nil && g.Variant.click != nil && g.Variant.click(g, m.Stack)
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

// turnOver turns the closed card on top of a stack over, in a game where
// the player does that.
func (g *Game) turnOver(stack int) bool {
	s := g.stack(stack)
	if !g.ByHand || s == nil || s.Kind == Deck || len(s.Cards) == 0 || s.Cards[len(s.Cards)-1].Open {
		return false
	}
	s.Cards[len(s.Cards)-1].Open = true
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

// AutoMode tells which cards the game puts up by itself.
type AutoMode int

const (
	AutoOff  AutoMode = iota // none
	AutoSafe                 // the cards that no card can need any more
	AutoAll                  // every card that can go up
)

// Auto returns a move that the game makes for the player: a card that goes
// up to a stack that collects its suit. When safe, a game in which all
// cards are open and the stock is empty is finished, when that wins it.
// The move has Auto set.
func (g *Game) Auto(mode AutoMode) (Move, bool) {
	if g.Won || mode == AutoOff {
		return Move{}, false
	}
	safe := func(c Card) bool { return g.safe(c) }
	if g.Variant.safe != nil {
		safe = func(c Card) bool { return g.Variant.safe(g, c) }
	}
	if mode == AutoAll {
		safe = nil
	}
	if m, ok := g.lowestUp(safe); ok {
		return m, true
	}
	if mode == AutoSafe && g.open() {
		c := g.clone()
		for {
			m, ok := c.lowestUp(nil)
			if !ok || !c.Do(m) {
				break
			}
		}
		if c.Won {
			return g.lowestUp(nil)
		}
	}
	return Move{}, false
}

// safe tells whether no card of another suit can need a card any more: the
// cards one lower of the other suits are up.
func (g *Game) safe(c Card) bool {
	if c.Rank <= 2 {
		return true
	}
	up := map[Suit]int{}
	for _, i := range g.Of(Ace) {
		if top, ok := g.Stacks[i].Top(); ok {
			up[top.Suit] = max(up[top.Suit], top.Rank)
		}
	}
	for suit := Clubs; suit <= Spades; suit++ {
		if suit != c.Suit && up[suit] < c.Rank-1 {
			return false
		}
	}
	return true
}

// open tells whether all cards are open and the stock is empty.
func (g *Game) open() bool {
	for _, s := range g.Stacks {
		for _, c := range s.Cards {
			if !c.Open || s.Kind == Deck {
				return false
			}
		}
	}
	return true
}

// lowestUp returns the move that puts the lowest open top card of a stack
// on a stack that collects its suit, if there is one that safe allows. A
// nil safe allows every card.
func (g *Game) lowestUp(safe func(Card) bool) (Move, bool) {
	best := Move{Action: Drag, Amount: 1, Auto: true}
	rank := 14
	for i, s := range g.Stacks {
		card, ok := s.Top()
		if s.Foundation || s.Kind == Deck || !ok || card.Rank >= rank || safe != nil && !safe(card) {
			continue
		}
		for _, ace := range g.Of(Ace) {
			if g.CanMove(i, 1, ace) {
				best.Source, best.Target, rank = i, ace, card.Rank
				break
			}
		}
	}
	return best, rank < 14
}

// clone returns a copy of the game, that can change without changing it.
func (g *Game) clone() *Game {
	c := *g
	c.Moves = append([]Move(nil), g.Moves...)
	c.Stacks = make([]*Stack, len(g.Stacks))
	for i, s := range g.Stacks {
		copied := *s
		copied.Cards = append([]Card(nil), s.Cards...)
		c.Stacks[i] = &copied
	}
	return &c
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
	return replay(g.Variant, g.Number, g.ByHand, g.Moves[:n-1])
}

// Cards is the number of cards in the game.
func (g *Game) Cards() int { return g.Variant.Decks * 52 }

// ---- a game as text ----

const digits = "0123456789abcdefghijklmnopqrstuvwxyz"

// String returns the game as a line of text: the variant, the number and
// the moves, like "klondike-3_123456:c0,m165,d7". A move that the game made
// itself has a capital. A game in which the player turns the cards over has
// "/h" after the number.
func (g *Game) String() string {
	var b strings.Builder
	fmt.Fprintf(&b, "%s_%d", g.Variant.Name, g.Number)
	if g.ByHand {
		b.WriteString("/h")
	}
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
	number, flags, _ := strings.Cut(number, "/")
	v := Find(name)
	n, err := strconv.Atoi(number)
	if !ok || v == nil || err != nil || n < 0 || n > MaxNumber || flags != "" && flags != "h" {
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
	return replay(v, n, flags == "h", moves), nil
}

// ---- what variants share ----

// openTops turns the top card of the stacks of a kind face up, unless the
// player does that.
func (g *Game) openTops(kind Kind) {
	if g.ByHand {
		return
	}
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

// fourSuits are the suits of a deck with all of them.
var fourSuits = []Suit{Clubs, Diamonds, Hearts, Spades}

// shuffled returns a pile of one deck in the order of a game number, to
// deal from: the top card, the last one, is dealt first.
func shuffled(number int) *Stack {
	s := &Stack{Cards: newCards(1, fourSuits)}
	shuffle(s.Cards, number)
	return s
}

// dealOpen moves the top card of a stack to another and turns it face up.
func dealOpen(from, to *Stack) {
	cards := from.pop(1)
	for i := range cards {
		cards[i].Open = true
	}
	to.push(cards...)
}
