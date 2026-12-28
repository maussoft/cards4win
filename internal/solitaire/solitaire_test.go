package solitaire

import (
	"fmt"
	"math/rand"
	"sort"
	"strings"
	"testing"
)

// state writes down where every card is, to compare two games.
func state(g *Game) string {
	var b strings.Builder
	for i, s := range g.Stacks {
		fmt.Fprintf(&b, "%d[%d,%d,%d]:", i, s.MaxDrag, s.MaxAccept, s.Spread)
		for _, c := range s.Cards {
			fmt.Fprintf(&b, " %d/%d/%d/%v", c.ID, c.Suit, c.Rank, c.Open)
		}
		b.WriteByte('\n')
	}
	return b.String()
}

// check tests what is true of every game at any moment.
func check(t *testing.T, g *Game) {
	t.Helper()
	var ids []int
	for _, s := range g.Stacks {
		for _, c := range s.Cards {
			ids = append(ids, c.ID)
		}
	}
	sort.Ints(ids)
	if len(ids) != g.Cards() {
		t.Fatalf("%s: %d cards", g, len(ids))
	}
	for i, id := range ids {
		if id != i {
			t.Fatalf("%s: card %d is missing or double", g, i)
		}
	}
}

func card(text string) Card {
	suit := map[byte]Suit{'c': Clubs, 'd': Diamonds, 'h': Hearts, 's': Spades}[text[len(text)-1]]
	rank := strings.Index("?A234567891JQK", text[:1])
	if text[:2] == "10" {
		rank = 10
	}
	return Card{Suit: suit, Rank: rank, Open: true}
}

func cards(text string) []Card {
	var list []Card
	for f := range strings.FieldsSeq(text) {
		list = append(list, card(f))
	}
	return list
}

func TestCards(t *testing.T) {
	deck := newCards(2, []Suit{Spades, Hearts})
	count := map[[2]int]int{}
	for i, c := range deck {
		if c.ID != i || c.Open {
			t.Fatalf("card %d: %+v", i, c)
		}
		count[[2]int{int(c.Suit), c.Rank}]++
	}
	if len(deck) != 104 || len(count) != 26 {
		t.Fatalf("%d cards of %d kinds", len(deck), len(count))
	}
	for kind, n := range count {
		if n != 4 {
			t.Errorf("%d cards of %v", n, kind)
		}
	}
	a, b, c := newCards(1, []Suit{Clubs, Diamonds, Hearts, Spades}), newCards(1, []Suit{Clubs, Diamonds, Hearts, Spades}), newCards(1, []Suit{Clubs, Diamonds, Hearts, Spades})
	shuffle(a, 7)
	shuffle(b, 7)
	shuffle(c, 8)
	same := 0
	for i := range a {
		if a[i] != b[i] {
			t.Fatal("the same number gives another game")
		}
		if a[i] == c[i] {
			same++
		}
	}
	if same > 10 {
		t.Errorf("two numbers have %d cards in the same place", same)
	}
	if !card("Kh").Red() || card("As").Red() || card("10d").Rank != 10 {
		t.Error("card")
	}
}

func TestRules(t *testing.T) {
	for _, tc := range []struct {
		stack *Stack
		on    string // the cards on the stack
		put   string // the cards that come
		want  bool
	}{
		{AceStack(0, 0), "", "Ah", true},
		{AceStack(0, 0), "", "2h", false},
		{AceStack(0, 0), "Ah", "2h", true},
		{AceStack(0, 0), "Ah", "2d", false},
		{AceStack(0, 0), "Ah", "2h 3h", false}, // one at a time
		{KingStack(0, 0), "", "Ks", true},
		{KingStack(0, 0), "", "Qs", false},
		{KingStack(0, 0), "Ks", "Qh", true},
		{KingStack(0, 0), "Ks", "Qc", false},
		{KingStack(0, 0), "Ks", "Qh Jc 10d", true},
		{KingStack(0, 0), "Ks", "Qh Jd", false},
		{FreeStack(0, 0), "", "7c", true},
		{FreeStack(0, 0), "7c", "6d", false},
		{FreeKingStack(0, 0), "", "7c", true},
		{FreeKingStack(0, 0), "8d", "7c", true},
		{FreeKingStack(0, 0), "8s", "7c", false},
		{SpiderStack(0, 0), "", "7c 6c", true},
		{SpiderStack(0, 0), "8h", "7c 6c", true},
		{SpiderStack(0, 0), "8h", "7c 6d", false},
		{SpiderStack(0, 0), "9h", "7c", false},
		{SpiderAceStack(0, 0), "", "Ks Qs Js 10s 9s 8s 7s 6s 5s 4s 3s 2s As", true},
		{SpiderAceStack(0, 0), "", "Ks Qs Js 10s 9s 8s 7s 6s 5s 4s 3s 2s Ah", false},
		{SpiderAceStack(0, 0), "", "Qs Js 10s 9s 8s 7s 6s 5s 4s 3s 2s As", false},
		{DeckStack(0, 0), "", "Ah", false},
		{WasteStack(0, 0), "", "Ah", false},
	} {
		tc.stack.Cards = cards(tc.on)
		if got := tc.stack.Accepts(cards(tc.put)); got != tc.want {
			t.Errorf("%s on %s with %q: %v", tc.put, tc.stack.Kind, tc.on, got)
		}
	}
	closed := cards("Qh")
	closed[0].Open = false
	king := KingStack(0, 0)
	king.Cards = cards("Ks")
	if king.Accepts(closed) {
		t.Error("a closed card was accepted")
	}
}

func TestKlondike(t *testing.T) {
	g := New(Find("klondike-3"), 1)
	check(t, g)
	for n, i := range g.Of(King) {
		s := g.Stacks[i]
		if len(s.Cards) != n+1 {
			t.Fatalf("column %d has %d cards", n, len(s.Cards))
		}
		for j, c := range s.Cards {
			if c.Open != (j == n) {
				t.Fatalf("column %d, card %d: open is %v", n, j, c.Open)
			}
		}
	}
	deck, waste := g.Stacks[g.Of(Deck)[0]], g.Stacks[g.Of(Waste)[0]]
	if len(deck.Cards) != 24 || len(waste.Cards) != 0 {
		t.Fatalf("%d in the stock, %d in the waste", len(deck.Cards), len(waste.Cards))
	}
	// The third card of the stock comes on top, and three lie spread out.
	third := deck.Cards[21]
	if !g.Do(Move{Action: Click, Stack: 0}) {
		t.Fatal("no deal")
	}
	if top, _ := waste.Top(); top.ID != third.ID || !top.Open || len(waste.Cards) != 3 || waste.Spread != 3 {
		t.Fatalf("after a deal: %+v, spread %d", waste.Cards, waste.Spread)
	}
	// Eight deals empty the stock, the ninth click turns the waste over.
	for range 7 {
		g.Do(Move{Action: Click, Stack: 0})
	}
	if len(deck.Cards) != 0 || len(waste.Cards) != 24 {
		t.Fatalf("%d in the stock after 8 deals", len(deck.Cards))
	}
	before := New(g.Variant, g.Number)
	if !g.Do(Move{Action: Click, Stack: 0}) || len(waste.Cards) != 0 {
		t.Fatal("the waste was not turned over")
	}
	for i, c := range deck.Cards {
		if c != before.Stacks[0].Cards[i] {
			t.Fatalf("the stock has another order after a round: card %d", i)
		}
	}
	if g.Count() != 9 || g.Undo().Count() != 8 || len(g.Undo().Stacks[1].Cards) != 24 {
		t.Error("undo")
	}
	// A click elsewhere, and a click on an empty stock and waste, do nothing.
	if g.Do(Move{Action: Click, Stack: 5}) || g.Do(Move{Action: Click, Stack: 99}) {
		t.Error("a click on a column did something")
	}
	if one := New(Find("klondike-1"), 1); !one.Do(Move{Action: Click, Stack: 0}) || len(one.Stacks[1].Cards) != 1 || one.Stacks[1].Spread != 1 {
		t.Error("draw one")
	}
	if New(g.Variant, 1).Undo() != nil {
		t.Error("undo without a move")
	}
}

// layout writes down the cards of the stacks of a kind, like "JD 2D- | 9H":
// a stack after the other, the top card last, with - for a closed card.
func layout(g *Game, kind Kind) string {
	var stacks []string
	for _, i := range g.Of(kind) {
		var cards []string
		for _, c := range g.Stacks[i].Cards {
			text := string("A23456789TJQK"[c.Rank-1]) + string("CDHS"[c.Suit])
			if !c.Open {
				text += "-"
			}
			cards = append(cards, text)
		}
		stacks = append(stacks, strings.Join(cards, " "))
	}
	return strings.Join(stacks, " | ")
}

// TestNumbers tests that a number is the game that it is elsewhere: in the
// FreeCell of Windows, of which games 1 and 617 are written down in many
// places, and in acecardgames, of which the games here were dealt with its
// own code.
func TestNumbers(t *testing.T) {
	// The games of FreeCell as they are printed: in rows.
	freecell := map[int]string{
		1: "JD 2D 9H JC 5D 7H 7C 5H " +
			"KD KC 9S 5S AD QC KH 3H " +
			"2S KS 9D QD JS AS AH 3C " +
			"4C 5C TS QH 4H AC 4D 7S " +
			"3S TD 4S TH 8H 2C JH 7D " +
			"6D 8S 8D QS 6C 3D 8C TC " +
			"6S 9C 2H 6H",
		617: "7D AD 5C 3S 5S 8C 2D AH " +
			"TD 7S QD AC 6D 8H AS KH " +
			"TH QC 3H 9D 6S 8D 3D TC " +
			"KD 5H 9S 3C 8S 7H 4D JS " +
			"4C QS 9C 9H 7C 6H 2C 2S " +
			"4S TS 2H 5D JC 6C JH QH " +
			"JD KS KC 4H",
	}
	for number, want := range freecell {
		g := New(Find("freecell"), number)
		columns := g.Of(FreeKing)
		var rows []string
		for i := range 52 {
			c := g.Stacks[columns[i%8]].Cards[i/8]
			rows = append(rows, string("A23456789TJQK"[c.Rank-1])+string("CDHS"[c.Suit]))
		}
		if got := strings.Join(rows, " "); got != want {
			t.Errorf("game %d of FreeCell is\n%s, not\n%s", number, got, want)
		}
	}

	g := New(Find("klondike-1"), 1)
	if got, want := layout(g, King), "JD | 2D- 5H | 9H- KD- QC | JC- KC- KH- 9D | 5D- 9S- 3H- QD- AH | "+
		"7H- 5S- 2S- JS- 3C- 5C | 7C- AD- KS- AS- 4C- TS- QH"; got != want {
		t.Errorf("game 1 of Solitaire is\n%s, not\n%s", got, want)
	}
	if got, want := layout(g, Deck), "6H- 2H- 9C- 6S- TC- 8C- 3D- 6C- QS- 8D- 8S- 6D- 7D- JH- 2C- 8H- TH- 4S- TD- "+
		"3S- 7S- 4D- AC- 4H-"; got != want {
		t.Errorf("the stock of game 1 of Solitaire is\n%s, not\n%s", got, want)
	}
	// Draw three is the same deal.
	if layout(New(Find("klondike-3"), 1), King) != layout(g, King) {
		t.Error("game 1 of Solitaire is another game with three cards")
	}

	g = New(Find("spider-4"), 1)
	if got, want := layout(g, Spider), "JD- 4D- KS- QD- 4S- 7C | 8H- 2S- 7S- 6D- 3C- 3S | 3H- 2D- KC- 9D- QD- 2H | "+
		"TH- 8S- 6C- TC- 5C- 4S | 5D- 3D- AC- JH- 9D | 8H- QH- 2H- JC- 9S | 4C- AS- 7S- 8S- 7H | 4C- 6S- TS- 9S- 3H | "+
		"QH- 3S- 9H- 2S- 8D | KD- 8D- 6C- 4H- 9C"; got != want {
		t.Errorf("game 1 of Spider is\n%s, not\n%s", got, want)
	}
	// With fewer suits the cards have the same ranks in the same places.
	ranks := func(text string) string {
		return strings.NewReplacer("C", "", "D", "", "H", "", "S", "").Replace(text)
	}
	for _, name := range []string{"spider-1", "spider-2"} {
		if ranks(layout(New(Find(name), 1), Spider)) != ranks(layout(g, Spider)) {
			t.Errorf("game 1 of %s has other ranks than with four suits", name)
		}
	}
}

// set puts cards on the stacks of a kind, for a game that is made up.
func set(g *Game, kind Kind, piles ...string) {
	for n, i := range g.Of(kind) {
		g.Stacks[i].Cards = nil
		if n < len(piles) {
			g.Stacks[i].Cards = cards(piles[n])
		}
	}
}

func suit(s string, from, to int) string {
	var list []string
	for r := from; r != to; {
		list = append(list, strings.Fields("? A 2 3 4 5 6 7 8 9 10 J Q K")[r]+s)
		if from < to {
			r++
		} else {
			r--
		}
	}
	return strings.Join(list, " ")
}

func TestKlondikeFinish(t *testing.T) {
	g := New(Find("klondike-1"), 1)
	set(g, Deck)
	set(g, Waste)
	set(g, Ace, suit("c", 1, 12), suit("d", 1, 12), suit("h", 1, 13), suit("s", 1, 14))
	set(g, King, "Kc Qd", "Kd Qc", "Kh")
	g.afterMove()
	if g.Won {
		t.Fatal("won too soon")
	}
	// A card can come back from where the suits are collected.
	spades, column := g.Of(Ace)[3], g.Of(King)[3]
	if !g.Do(Move{Action: Drag, Source: spades, Amount: 1, Target: column}) || !g.Do(Move{Action: Drag, Source: column, Amount: 1, Target: spades}) {
		t.Fatal("the king of spades did not move")
	}
	moves := 0
	for {
		m, ok := g.Auto(AutoSafe)
		if !ok {
			break
		}
		if !m.Auto || !g.Do(m) {
			t.Fatalf("auto move %+v", m)
		}
		moves++
	}
	if !g.Won || moves != 5 || g.Count() != 2 {
		t.Fatalf("won %v after %d moves of the game and %d of the player", g.Won, moves, g.Count())
	}
	if _, ok := g.Auto(AutoSafe); ok || g.Do(Move{Action: Click, Stack: 0}) {
		t.Error("a move after the game was won")
	}
	// A card in the waste that no card needs goes up as well, but not when
	// the game makes no moves.
	g = New(Find("klondike-1"), 1)
	set(g, Deck)
	set(g, Waste, "Kh")
	set(g, Ace, suit("c", 1, 14), suit("d", 1, 14), suit("h", 1, 13), suit("s", 1, 14))
	set(g, King)
	g.afterMove()
	if _, ok := g.Auto(AutoOff); ok {
		t.Error("auto move while they are off")
	}
	if m, ok := g.Auto(AutoSafe); !ok || !g.Do(m) || !g.Won {
		t.Error("the last king did not go up")
	}
}

func TestAutoModes(t *testing.T) {
	// The 5 of hearts may go up always, but not when safe: the black fours
	// are not up yet.
	g := New(Find("klondike-1"), 1)
	set(g, Deck, "Ks")
	set(g, Waste)
	set(g, Ace, suit("c", 1, 3), suit("d", 1, 3), suit("h", 1, 5), suit("s", 1, 3))
	set(g, King, "5h")
	g.afterMove()
	if _, ok := g.Auto(AutoSafe); ok {
		t.Error("the 5 of hearts went up when safe")
	}
	if m, ok := g.Auto(AutoAll); !ok || !m.Auto || m.Source != g.Of(King)[0] {
		t.Errorf("the 5 of hearts did not go up always: %+v", m)
	}
	// When everything is open and the stock is empty, the game finishes
	// itself also with cards that are not safe.
	g = New(Find("klondike-1"), 1)
	set(g, Deck)
	set(g, Waste)
	set(g, Ace, suit("c", 1, 4), suit("d", 1, 14), suit("h", 1, 5), suit("s", 1, 14))
	set(g, King, "4c 5h", "Kh Qh Jh 10h 9h 8h 7h 6h", "Kc Qc Jc 10c 9c 8c 7c 6c 5c")
	g.afterMove()
	n := 0
	for {
		m, ok := g.Auto(AutoSafe)
		if !ok || !g.Do(m) {
			break
		}
		n++
	}
	if !g.Won || n != 19 {
		t.Errorf("won %v after %d moves", g.Won, n)
	}
}

func TestByHand(t *testing.T) {
	g := Deal(Find("klondike-1"), 1, true)
	column := g.Of(King)[6]
	top, _ := g.Stacks[column].Top()
	if top.Open {
		t.Fatal("a card was turned over by itself")
	}
	if !g.Do(Move{Action: Click, Stack: column}) {
		t.Fatal("a click did not turn the card over")
	}
	if top, _ = g.Stacks[column].Top(); !top.Open {
		t.Error("the card is still closed")
	}
	if g.Do(Move{Action: Click, Stack: column}) {
		t.Error("an open card was turned over")
	}
	back, err := Parse(g.String())
	if err != nil || !back.ByHand || state(back) != state(g) || !strings.HasPrefix(g.String(), "klondike-1_1/h:") {
		t.Errorf("%s: %v", g, err)
	}
	if u := g.Undo(); u == nil || !u.ByHand {
		t.Error("undo turns the cards over by itself")
	}
	if _, err := Parse("klondike-1_1/x"); err == nil {
		t.Error("an unknown flag was read")
	}
}

func TestFreeCell(t *testing.T) {
	g := New(Find("freecell"), 1)
	check(t, g)
	for n, i := range g.Of(FreeKing) {
		want := 6
		if n < 4 {
			want = 7
		}
		if len(g.Stacks[i].Cards) != want || !g.Stacks[i].Cards[0].Open {
			t.Fatalf("column %d has %d cards", n, len(g.Stacks[i].Cards))
		}
	}
	// How many cards move at once: with 4 cells 5, with an empty column
	// twice as many, but only half of that to the empty column itself.
	set(g, Free)
	set(g, Ace)
	set(g, FreeKing, "Ks Qh Jc 10d 9s 8h 7c", "8d", "", "3c 2h", "Kd", "Kc", "Kh", "Qs")
	g.afterMove()
	col := g.Of(FreeKing)
	if s := g.Stacks[col[0]]; s.MaxDrag != 7 {
		t.Errorf("max drag %d", s.MaxDrag)
	}
	if g.CanMove(col[0], 6, col[2]) || !g.CanMove(col[0], 5, col[2]) {
		t.Error("to an empty column with 4 cells: 5 cards")
	}
	if !g.CanMove(col[0], 1, col[1]) || g.CanMove(col[0], 2, col[1]) {
		t.Error("the 7 of clubs goes on the 8 of diamonds, the 8 of hearts does not")
	}
	set(g, Free, "Ac", "Ad", "Ah")
	g.afterMove()
	if s := g.Stacks[col[0]]; s.MaxDrag != 4 || g.CanMove(col[0], 3, col[2]) || !g.CanMove(col[0], 2, col[2]) {
		t.Errorf("with one cell: max drag %d", s.MaxDrag)
	}
	// A double click: to the suits, or else to a cell.
	if !g.Do(Move{Action: DoubleClick, Stack: g.Of(Free)[0]}) || len(g.Stacks[g.Of(Ace)[0]].Cards) != 1 {
		t.Fatal("the ace did not go up")
	}
	if !g.Do(Move{Action: DoubleClick, Stack: col[1]}) || len(g.Stacks[g.Of(Free)[0]].Cards) != 1 {
		t.Fatal("the 8 did not go to a cell")
	}
	if g.Do(Move{Action: DoubleClick, Stack: g.Of(Free)[0]}) {
		t.Error("a card in a cell went to another cell")
	}
}

func TestFreeCellAuto(t *testing.T) {
	g := New(Find("freecell"), 1)
	set(g, Free, "3d")
	set(g, Ace, "Ac 2c", "Ad 2d", "Ah", "As")
	set(g, FreeKing, "2h", "2s 3c", "4d")
	g.afterMove()
	var went []string
	for {
		m, ok := g.Auto(AutoSafe)
		if !ok {
			break
		}
		top, _ := g.Stacks[m.Source].Top()
		went = append(went, fmt.Sprint(top.Rank, top.Suit))
		if !g.Do(m) {
			t.Fatalf("auto move %+v", m)
		}
	}
	// The twos go up. The 3 of clubs follows, as both red twos are up. The
	// 3 of diamonds waits for the 2 of spades, which lies under the 3 of
	// clubs, and goes after it.
	want := fmt.Sprint([]string{fmt.Sprint(2, Hearts), fmt.Sprint(3, Clubs), fmt.Sprint(2, Spades), fmt.Sprint(3, Diamonds)})
	if fmt.Sprint(went) != want {
		t.Errorf("went up: %v, want %v", went, want)
	}
	if n := len(g.Stacks[g.Of(FreeKing)[2]].Cards); n != 1 {
		t.Error("the 4 of diamonds went up, while a black 3 may still need it")
	}
	if g.Count() != 0 || len(g.Moves) != 4 {
		t.Errorf("%d moves, %d of the player", len(g.Moves), g.Count())
	}
}

func TestSpider(t *testing.T) {
	for _, suits := range []int{1, 2, 4} {
		g := New(Find(fmt.Sprintf("spider-%d", suits)), 3)
		check(t, g)
		kinds := map[Suit]bool{}
		for _, s := range g.Stacks {
			for _, c := range s.Cards {
				kinds[c.Suit] = true
			}
		}
		if len(kinds) != suits {
			t.Errorf("%d suits in the game of %d", len(kinds), suits)
		}
		for n, i := range g.Of(Spider) {
			want := 5
			if n < 4 {
				want = 6
			}
			s := g.Stacks[i]
			if top, _ := s.Top(); len(s.Cards) != want || !top.Open || s.Cards[0].Open || s.MaxDrag != 1 {
				t.Fatalf("column %d: %d cards", n, len(s.Cards))
			}
		}
		if n := len(g.Stacks[0].Cards); n != 50 {
			t.Fatalf("%d cards in the stock", n)
		}
		if !g.Do(Move{Action: Click, Stack: 0}) || len(g.Stacks[0].Cards) != 40 {
			t.Fatal("no deal")
		}
	}
	g := New(Find("spider-2"), 1)
	col := g.Of(Spider)
	set(g, Spider, suit("s", 13, 1), "As", "9h 8s 7s", "6h", "5s", "4s", "3s", "2s", "Kh", "Qh")
	g.afterMove()
	if s := g.Stacks[col[2]]; s.MaxDrag != 2 || g.CanMove(col[2], 3, col[3]) {
		t.Errorf("max drag %d: only the spades move together", s.MaxDrag)
	}
	// The ace completes the suit, which leaves the table.
	if !g.Do(Move{Action: Drag, Source: col[1], Amount: 1, Target: col[0]}) {
		t.Fatal("the ace did not move")
	}
	if len(g.Stacks[col[0]].Cards) != 0 || len(g.Stacks[g.Of(SpiderAce)[0]].Cards) != 13 {
		t.Fatal("the suit did not leave the table")
	}
	// No deal while a column is empty.
	if g.Do(Move{Action: Click, Stack: 0}) || g.Refused(0) == "" {
		t.Error("a deal with empty columns")
	}
	if g.Refused(col[0]) != "" {
		t.Error("a reason for a click on a column")
	}
	undone := g.Undo()
	if len(undone.Stacks[col[0]].Cards) != 6 || len(undone.Stacks[undone.Of(SpiderAce)[0]].Cards) != 0 {
		t.Error("undo did not bring the game of the number back")
	}
}

func TestText(t *testing.T) {
	g := New(Find("klondike-3"), 123456)
	g.Do(Move{Action: Click, Stack: 0})
	g.Moves = append(g.Moves, Move{Action: Drag, Source: 6, Amount: 12, Target: 11}, Move{Action: DoubleClick, Stack: 7, Auto: true})
	if got := g.String(); got != "klondike-3_123456:c0,mc6b,D7" {
		t.Fatalf("got %s", got)
	}
	back, err := Parse(g.String())
	if err != nil || len(back.Moves) != 1 { // the moves that were made up are not possible
		t.Fatalf("%v, %d moves", err, len(back.Moves))
	}
	if g, err := Parse("freecell_42"); err != nil || g.Number != 42 || g.Variant.Name != "freecell" || len(g.Moves) != 0 {
		t.Errorf("%v %v", g, err)
	}
	for _, bad := range []string{"", "freecell", "poker_1", "freecell_x", "freecell_-1", "freecell_1000001", "freecell_1:x1", "freecell_1:m12", "freecell_1:c!"} {
		if _, err := Parse(bad); err == nil {
			t.Errorf("%q is a game", bad)
		}
	}
}

// TestPlay plays games with moves at random. A move that is refused changes
// nothing, the cards stay 52 or 104, and the text of a game is the game.
func TestPlay(t *testing.T) {
	rnd := rand.New(rand.NewSource(1))
	for _, v := range Variants {
		made, auto := 0, 0
		for number := 1; number <= 12; number++ {
			g := New(v, number)
			for range 1500 {
				m := Move{Action: Click, Stack: rnd.Intn(len(g.Stacks))}
				switch rnd.Intn(8) {
				case 0:
				case 1:
					m.Action = DoubleClick
				default:
					m = Move{Action: Drag, Source: rnd.Intn(len(g.Stacks)), Amount: 1 + rnd.Intn(3), Target: rnd.Intn(len(g.Stacks))}
				}
				before := state(g)
				n := len(g.Moves)
				if g.Do(m) {
					made++
					if len(g.Moves) != n+1 {
						t.Fatalf("%s: a move was not kept", g)
					}
				} else if state(g) != before || len(g.Moves) != n {
					t.Fatalf("%s: %+v was refused but changed the game", g, m)
				}
				for {
					m, ok := g.Auto(AutoSafe)
					if !ok {
						break
					}
					if !g.Do(m) {
						t.Fatalf("%s: auto move %+v was refused", g, m)
					}
					auto++
				}
				check(t, g)
			}
			back, err := Parse(g.String())
			if err != nil || state(back) != state(g) || len(back.Moves) != len(g.Moves) || back.Won != g.Won {
				t.Fatalf("%s: the text is another game (%v)", g, err)
			}
			if u := g.Undo(); u != nil {
				check(t, u)
				if u.Count() != g.Count()-1 {
					t.Fatalf("%s: undo took back %d moves", g, g.Count()-u.Count())
				}
			}
		}
		if made < 50 {
			t.Errorf("%s: only %d moves were made", v.Name, made)
		}
		t.Logf("%s: %d moves, %d by the game", v.Name, made, auto)
	}
}

func TestHints(t *testing.T) {
	g := New(Find("klondike-1"), 1)
	set(g, Deck, "2s")
	set(g, Waste, "Ah")
	set(g, Ace)
	set(g, King, "Kc", "Qd")
	g.afterMove()
	hints := g.Hints()
	if len(hints) < 3 {
		t.Fatalf("hints: %+v", hints)
	}
	// The ace goes up first, the stock is clicked last.
	if h := hints[0].Move; h.Action != Drag || h.Source != g.Of(Waste)[0] || !g.Stacks[h.Target].Foundation {
		t.Errorf("first hint %+v", h)
	}
	if h := hints[len(hints)-1].Move; h.Action != Click || h.Stack != g.Of(Deck)[0] {
		t.Errorf("last hint %+v", h)
	}
	// The demo does not go back to where it was.
	seen := map[string]bool{}
	for range 200 {
		seen[g.Key()] = true
		m, ok := g.DemoMove(seen, AutoSafe)
		if !ok {
			break
		}
		if !g.Do(m) {
			t.Fatalf("demo move %+v", m)
		}
		g.finish(AutoSafe)
	}
	// The ace went up and the queen went on the king.
	up := 0
	for _, i := range g.Of(Ace) {
		up += len(g.Stacks[i].Cards)
	}
	if up != 1 || len(g.Stacks[g.Of(King)[0]].Cards) != 2 {
		t.Errorf("after the demo: %s", state(g))
	}
}

// TestDemo lets the demo play every game for a while: its moves are moves
// of the rules.
func TestDemo(t *testing.T) {
	for _, v := range Variants {
		for _, byHand := range []bool{false, true} {
			g := Deal(v, 7, byHand)
			seen := map[string]bool{}
			for range 300 {
				seen[g.Key()] = true
				m, ok := g.DemoMove(seen, AutoSafe)
				if !ok {
					break
				}
				if !g.Do(m) {
					t.Fatalf("%s: demo move %+v was refused", g, m)
				}
				g.finish(AutoSafe)
				check(t, g)
			}
		}
	}
}
