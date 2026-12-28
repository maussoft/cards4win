package solitaire

import (
	"fmt"
	"testing"
)

// The games of number 1 here were dealt with the code of acecardgames.

func TestRulesMore(t *testing.T) {
	closed := func(text string) []Card {
		list := cards(text)
		list[0].Open = false
		return list
	}
	for _, tc := range []struct {
		stack *Stack
		on    []Card // the cards on the stack
		put   []Card // the cards that come
		want  bool
	}{
		{YukonKingStack(0, 0), nil, cards("Ks 2h"), true},
		{YukonKingStack(0, 0), nil, cards("Qs"), false},
		{YukonKingStack(0, 0), cards("8d"), cards("7s 3h Kc"), true}, // the cards on it need not be in order
		{YukonKingStack(0, 0), cards("8d"), cards("7h"), false},
		{YukonKingStack(0, 0), closed("8d"), cards("7s"), false},
		{YukonKingStack(0, 0), cards("8d"), closed("7s"), false},
		{EightOffStack(0, 0), nil, cards("7c"), true},
		{EightOffStack(0, 0), cards("8c"), cards("7c"), true},
		{EightOffStack(0, 0), cards("8s"), cards("7c"), false},
		{EightOffStack(0, 0), cards("8c"), cards("7c 6c"), false}, // more than the game allows
		{BakersDozenStack(0, 0), nil, cards("Kc"), false},
		{BakersDozenStack(0, 0), cards("8c"), cards("7c"), true},
		{BakersDozenStack(0, 0), cards("8c"), cards("7d"), true},
		{BakersDozenStack(0, 0), cards("8c"), cards("9c"), false},
		{FortressStack(0, 0), nil, cards("Kh"), true},
		{FortressStack(0, 0), nil, cards("Qh"), false},
		{FortressStack(0, 0), cards("8c"), cards("7d"), true},
		{FortressStack(0, 0), cards("8c"), cards("9h"), true},
		{FortressStack(0, 0), cards("8c"), cards("8d"), false},
		{FortressStack(0, 0), cards("8c"), cards("9h 10h"), false},
		{GolfStack(0, 0), cards("8c"), cards("7d"), false},
		{GolfWasteStack(0, 0), nil, cards("Ah"), false},
		{GolfWasteStack(0, 0), cards("8c"), cards("7d"), true},
		{GolfWasteStack(0, 0), cards("8c"), cards("9c"), true},
		{GolfWasteStack(0, 0), cards("8c"), cards("10c"), false},
		{GolfWasteStack(0, 0), cards("Kc"), cards("Ad"), false},
	} {
		tc.stack.Cards = tc.on
		if got := tc.stack.Accepts(tc.put); got != tc.want {
			t.Errorf("%v on %s with %v: %v", tc.put, tc.stack.Kind, tc.on, got)
		}
	}
}

// deals tests the deal of game 1 against acecardgames: the cards of the
// stacks of kinds, as layout writes them.
func deals(t *testing.T, g *Game, want map[Kind]string) {
	t.Helper()
	check(t, g)
	for kind, w := range want {
		if got := layout(g, kind); got != w {
			t.Errorf("%s, %s:\n%s, not\n%s", g.Variant.Name, kind, got, w)
		}
	}
}

func TestPasSeul(t *testing.T) {
	g := New(Find("pas-seul"), 1)
	deals(t, g, map[Kind]string{
		FreeKing: "JD | 2D | 9H | JC | 5D | 7H",
		Deck: "6H- 2H- 9C- 6S- TC- 8C- 3D- 6C- QS- 8D- 8S- 6D- 7D- JH- 2C- 8H- TH- 4S- TD- 3S- 7S- 4D- AC- 4H- " +
			"QH- TS- 5C- 4C- 3C- AH- AS- JS- QD- 9D- KS- 2S- 3H- KH- QC- AD- 5S- 9S- KC- KD- 5H- 7C-",
		Ace: " |  |  | ",
	})
	deck, waste := g.Of(Deck)[0], g.Of(Waste)[0]
	col := g.Of(FreeKing)
	// One card at a time, and the stock is not turned over again.
	for range 46 {
		if !g.Do(Move{Action: Click, Stack: deck}) {
			t.Fatal("no card from the stock")
		}
	}
	if g.Do(Move{Action: Click, Stack: deck}) || len(g.Stacks[waste].Cards) != 46 {
		t.Error("the stock was turned over again")
	}
	// Any card goes on an empty column, and a run moves in one go.
	g = New(Find("pas-seul"), 1)
	set(g, FreeKing, "Ks Qh Jc", "", "8d")
	g.afterMove()
	if !g.CanMove(col[0], 2, col[1]) || !g.CanMove(col[2], 1, col[1]) || g.CanMove(col[0], 2, col[2]) {
		t.Error("columns")
	}
	set(g, Waste, "Ah")
	if !g.Do(Move{Action: DoubleClick, Stack: waste}) || len(g.Stacks[g.Of(Ace)[0]].Cards) != 1 {
		t.Error("a double click did not put the ace up")
	}
	if g.CanMove(g.Of(Ace)[0], 1, col[1]) {
		t.Error("a card came back from the stacks at the top")
	}
}

func TestYukon(t *testing.T) {
	g := New(Find("yukon"), 1)
	deals(t, g, map[Kind]string{
		YukonKing: "JD | 2D- 5H 4H AC 4D 7S | 9H- KD- QC 3S TD 4S TH | JC- KC- KH- 9D 8H 2C JH 7D | " +
			"5D- 9S- 3H- QD- AH 6D 8S 8D QS | 7H- 5S- 2S- JS- 3C- 5C 6C 3D 8C TC | " +
			"7C- AD- KS- AS- 4C- TS- QH 6S 9C 2H 6H",
	})
	col := g.Of(YukonKing)
	// Any open card moves with the cards on it: the 6 of diamonds and three
	// cards go on the 7 of spades.
	if !g.CanMove(col[4], 4, col[1]) || g.CanMove(col[4], 3, col[1]) || g.CanMove(col[4], 6, col[1]) {
		t.Error("a move of open cards")
	}
	if !g.Do(Move{Action: Drag, Source: col[4], Amount: 4, Target: col[1]}) || len(g.Stacks[col[1]].Cards) != 10 {
		t.Fatal("the 6 of diamonds did not move")
	}
	// The ace of hearts is the top card now, and goes up with a double click.
	if !g.Do(Move{Action: DoubleClick, Stack: col[4]}) || len(g.Stacks[g.Of(Ace)[0]].Cards) != 1 {
		t.Fatal("the ace did not go up")
	}
	if top, _ := g.Stacks[col[4]].Top(); !top.Open {
		t.Error("the card under the ace was not turned over")
	}
	// The player turns the cards over; the deal is the same.
	h := Deal(Find("yukon"), 1, true)
	if layout(h, YukonKing) != layout(New(Find("yukon"), 1), YukonKing) {
		t.Error("another deal when the player turns the cards over")
	}
	h.Do(Move{Action: Drag, Source: col[4], Amount: 4, Target: col[1]})
	h.Do(Move{Action: DoubleClick, Stack: col[4]})
	if top, _ := h.Stacks[col[4]].Top(); top.Open || !h.Do(Move{Action: Click, Stack: col[4]}) {
		t.Error("the player does not turn the card over")
	}
	set(g, YukonKing, "", "Qh")
	g.afterMove()
	if g.CanMove(col[1], 1, col[0]) {
		t.Error("a queen on an empty column")
	}
}

func TestEightOff(t *testing.T) {
	g := New(Find("eight-off"), 1)
	deals(t, g, map[Kind]string{
		Free: "6S | 9C |  |  | 2H | 6H |  | ",
		EightOff: "JD KD 2S 4C 3S 6D | 2D KC KS 5C TD 8S | 9H 9S 9D TS 4S 8D | JC 5S QD QH TH QS | " +
			"5D AD JS 4H 8H 6C | 7H QC AS AC 2C 3D | 7C KH AH 4D JH 8C | 5H 3H 3C 7S 7D TC",
	})
	col, cells := g.Of(EightOff), g.Of(Free)
	// With four empty cells a run of five cards of a suit moves.
	set(g, Free, "Qd", "Jd", "10d", "9d")
	set(g, EightOff, "Kc Qc Jc 10c 9c 8c 7c", "", "8d", "4h")
	g.afterMove()
	if s := g.Stacks[col[0]]; s.MaxDrag != 5 || s.MaxAccept != 5 {
		t.Errorf("max drag %d, max accept %d", s.MaxDrag, s.MaxAccept)
	}
	if !g.CanMove(col[0], 5, col[1]) || g.CanMove(col[0], 6, col[1]) || g.CanMove(col[0], 1, col[2]) {
		t.Error("runs")
	}
	set(g, Free, "As", "2s", "3s", "4s", "5s", "6s", "7s")
	g.afterMove()
	if s := g.Stacks[col[0]]; s.MaxDrag != 2 || g.CanMove(col[0], 3, col[1]) {
		t.Errorf("with one cell: max drag %d", s.MaxDrag)
	}
	// A double click: to the suits, or else to a cell.
	if !g.Do(Move{Action: DoubleClick, Stack: cells[0]}) || len(g.Stacks[g.Of(Ace)[0]].Cards) != 1 {
		t.Fatal("the ace did not go up")
	}
	if !g.Do(Move{Action: DoubleClick, Stack: col[3]}) || len(g.Stacks[cells[0]].Cards) != 1 {
		t.Fatal("the 4 did not go to a cell")
	}
	if g.Do(Move{Action: DoubleClick, Stack: cells[0]}) {
		t.Error("a card in a cell went to another cell")
	}
	// Any card can go up by itself.
	if m, ok := g.Auto(AutoSafe); !ok || g.Stacks[m.Source].Cards[len(g.Stacks[m.Source].Cards)-1].Rank != 2 {
		t.Errorf("auto move %+v %v", m, ok)
	}
}

func TestBakersDozen(t *testing.T) {
	g := New(Find("bakers-dozen"), 1)
	deals(t, g, map[Kind]string{
		BakersDozen: "KS 3S TS 3D | KH 2D AS 5D | KD 7D 2C QS | KC TC 3C 6C | JD 7S 8S 4H | JS 9D TD 8C | " +
			"9C JH 5H QD | JC 5S 9S 6D | 8D 2S TH 6H | QH 9H AC AD | 4C 4D 7H 3H | AH 6S 4S 2H | QC 7C 8H 5C",
	})
	col, aces := g.Of(BakersDozen), g.Of(Ace)
	if !g.Do(Move{Action: DoubleClick, Stack: col[9]}) || !g.Do(Move{Action: DoubleClick, Stack: col[9]}) {
		t.Fatal("the aces did not go up")
	}
	if g.Do(Move{Action: DoubleClick, Stack: col[9]}) {
		t.Error("the 9 of hearts went up")
	}
	// The 9 of hearts goes on the 10 of hearts, whatever the suit, and the
	// column stays empty.
	set(g, BakersDozen, "10s", "9h")
	g.afterMove()
	if !g.Do(Move{Action: Drag, Source: col[1], Amount: 1, Target: col[0]}) {
		t.Fatal("the 9 did not move")
	}
	if g.CanMove(col[0], 1, col[1]) {
		t.Error("a card on an empty column")
	}
	// A card can come back from the stacks at the top.
	set(g, BakersDozen, "2h")
	if !g.CanMove(aces[0], 1, col[0]) {
		t.Error("a card does not come back")
	}
}

func TestFortress(t *testing.T) {
	g := New(Find("fortress"), 1)
	deals(t, g, map[Kind]string{
		Fortress: "JD 9S JS 4D 6D 2H | 2D 5S AS 7S 8S | 9H AD AH 3S 8D | JC QC 3C TD QS | 5D KH 4C 4S 6C | " +
			"7H 3H 5C TH 3D | 7C 2S TS 8H 8C | 5H KS QH 2C TC | KD 9D 4H JH 6S | KC QD AC 7D 9C 6H",
	})
	col := g.Of(Fortress)
	// Up or down whatever the suit, one card at a time.
	if !g.CanMove(col[0], 1, col[5]) || g.CanMove(col[2], 1, col[6]) || g.CanMove(col[1], 1, col[2]) {
		t.Error("the 2 of hearts goes on the 3 of diamonds, an 8 not on an 8")
	}
	set(g, Fortress, "Kh Qh", "", "Js")
	g.afterMove()
	if g.CanMove(col[2], 1, col[1]) || g.CanMove(col[0], 2, col[1]) || !g.CanMove(col[0], 1, col[2]) {
		t.Error("only a king on an empty column, one card at a time")
	}
	set(g, Fortress, "Ah")
	if !g.Do(Move{Action: DoubleClick, Stack: col[0]}) || g.CanMove(g.Of(Ace)[0], 1, col[1]) {
		t.Error("the ace")
	}
}

func TestCarpet(t *testing.T) {
	g := New(Find("carpet"), 1)
	// The deal of acecardgames, with the aces taken out.
	deals(t, g, map[Kind]string{
		Ace:  "AC | AD | AH | AS",
		Free: "JD | 2D | 9H | JC | 5D | 7H | 7C | 5H | KD | KC | 9S | 5S | QC | KH | 3H | 2S | KS | 9D | QD | JS",
		Deck: "6H- 2H- 9C- 6S- TC- 8C- 3D- 6C- QS- 8D- 8S- 6D- 7D- JH- 2C- 8H- TH- 4S- TD- 3S- 7S- 4D- 4H- " +
			"QH- TS- 5C- 4C- 3C-",
	})
	deck, waste, cells, aces := g.Of(Deck)[0], g.Of(Waste)[0], g.Of(Free), g.Of(Ace)
	if !g.Do(Move{Action: DoubleClick, Stack: cells[1]}) || len(g.Stacks[aces[1]].Cards) != 2 {
		t.Fatal("the 2 of diamonds did not go up")
	}
	if g.Do(Move{Action: DoubleClick, Stack: cells[0]}) || g.CanMove(aces[1], 1, cells[1]) {
		t.Error("a card went to a cell or came back")
	}
	// The 3 of clubs comes from the stock and goes to the empty cell.
	if !g.Do(Move{Action: Click, Stack: deck}) || !g.Do(Move{Action: DoubleClick, Stack: waste}) || len(g.Stacks[cells[1]].Cards) != 1 {
		t.Fatal("the card of the waste did not go to the cell")
	}
	for g.Do(Move{Action: Click, Stack: deck}) {
	}
	if len(g.Stacks[deck].Cards) != 0 || len(g.Stacks[waste].Cards) != 27 {
		t.Error("the stock was turned over again")
	}
}

func TestGolf(t *testing.T) {
	g := New(Find("golf"), 1)
	deals(t, g, map[Kind]string{
		Golf: "JD 7C AD 9D 4C | 2D 5H QC QD 5C | 9H KD KH JS TS | JC KC 3H AS QH | 5D 9S 2S AH 4H | 7H 5S KS 3C AC",
		Deck: "6H- 2H- 9C- 6S- TC- 8C- 3D- 6C- QS- 8D- 8S- 6D- 7D- JH- 2C- 8H- TH- 4S- TD- 3S- 7S- 4D-",
	})
	deck, waste, col := g.Of(Deck)[0], g.Of(GolfWaste)[0], g.Of(Golf)
	// Nothing goes on the empty waste: the first card comes from the stock.
	if g.Do(Move{Action: DoubleClick, Stack: col[0]}) {
		t.Error("a card on the empty waste")
	}
	if !g.Do(Move{Action: Click, Stack: deck}) {
		t.Fatal("no card from the stock")
	}
	// The 4 of diamonds is on the waste. The 5 of clubs and then the 4 of
	// clubs go on it.
	if !g.Do(Move{Action: DoubleClick, Stack: col[1]}) || !g.Do(Move{Action: DoubleClick, Stack: col[0]}) {
		t.Fatalf("the 5 and the 4 of clubs did not go: %s", layout(g, GolfWaste))
	}
	if g.Do(Move{Action: DoubleClick, Stack: col[2]}) || g.CanMove(col[2], 1, col[3]) || g.Do(Move{Action: DoubleClick, Stack: waste}) {
		t.Error("the 10 of spades moved")
	}
	if m, ok := g.Auto(AutoAll); ok {
		t.Errorf("an automatic move in Golf: %+v", m)
	}
	// All cards on the waste win the game.
	set(g, Golf)
	set(g, Deck)
	set(g, GolfWaste, suit("c", 1, 14)+" "+suit("d", 1, 14)+" "+suit("h", 1, 14)+" "+suit("s", 1, 13))
	g.Stacks[col[0]].Cards = cards("Ks")
	g.afterMove()
	if !g.Do(Move{Action: Drag, Source: col[0], Amount: 1, Target: waste}) || !g.Won {
		t.Error("the game was not won")
	}
}

// TestGroups tests the menu: every variant is in a group, and the groups
// are in the order of the variants.
func TestGroups(t *testing.T) {
	var order []string
	for _, v := range Variants {
		if len(order) == 0 || order[len(order)-1] != v.Group {
			order = append(order, v.Group)
		}
		if v.Rules == "" || v.Title == "" || v.Decks < 1 {
			t.Errorf("%s: no rules or title", v.Name)
		}
	}
	if fmt.Sprint(order) != fmt.Sprint(Groups) {
		t.Errorf("groups %v, variants in %v", Groups, order)
	}
}
