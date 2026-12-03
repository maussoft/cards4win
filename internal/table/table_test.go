package table

import (
	"image"
	"testing"

	"github.com/mevdschee/cards4win/internal/solitaire"
)

func TestLayout(t *testing.T) {
	for _, v := range solitaire.Variants {
		for _, size := range []image.Point{{1000, 700}, {640, 480}, {1920, 1040}, {300, 900}, {2000, 300}, {50, 50}} {
			g := solitaire.New(v, 1)
			g.Do(solitaire.Move{Action: solitaire.Click, Stack: 0})
			l := New(g, size.X, size.Y)
			if l.CardW < MinCard || l.CardW > MaxCard || l.CardH*5 < l.CardW*7-5 || l.CardH*5 > l.CardW*7+5 {
				t.Fatalf("%s at %v: a card of %d by %d", v.Name, size, l.CardW, l.CardH)
			}
			table := image.Rectangle{Max: size}
			for i, s := range g.Stacks {
				fits := l.CardW > MinCard // the smallest cards may not fit
				if fits && !l.Bounds(i).In(table) {
					t.Errorf("%s at %v: stack %d at %v is not on the table", v.Name, size, i, l.Bounds(i))
				}
				for j := i + 1; j < len(g.Stacks); j++ {
					if l.Stack(i).Overlaps(l.Stack(j)) {
						t.Errorf("%s at %v: stacks %d and %d lie on each other", v.Name, size, i, j)
					}
				}
				// Every card is found at its own left top corner, and the
				// cards go down and to the right.
				for index := range s.Cards {
					at := l.Card(i, index)
					if index > 0 && (at.X < l.Card(i, index-1).X || at.Y < l.Card(i, index-1).Y) {
						t.Fatalf("%s: card %d of stack %d lies before the one under it", v.Name, index, i)
					}
					if index == len(s.Cards)-1 {
						if stack, found, ok := l.Hit(at.Add(image.Pt(l.CardW/2, l.CardH-2))); !ok || stack != i || found != index {
							t.Fatalf("%s at %v: the top card of stack %d is not found", v.Name, size, i)
						}
					}
				}
				if len(s.Cards) == 0 {
					if stack, index, ok := l.Hit(l.Stack(i).Min.Add(image.Pt(2, 2))); !ok || stack != i || index != -1 {
						t.Fatalf("%s: the empty stack %d is not found", v.Name, i)
					}
				}
			}
			if _, _, ok := l.Hit(image.Pt(-10, -10)); ok {
				t.Error("a card outside the table")
			}
		}
	}
}

func TestFan(t *testing.T) {
	// Three cards from the stock lie spread out, the cards under them do not.
	g := solitaire.New(solitaire.Find("klondike-3"), 1)
	g.Do(solitaire.Move{Action: solitaire.Click, Stack: 0})
	g.Do(solitaire.Move{Action: solitaire.Click, Stack: 0})
	l := New(g, 1000, 700)
	x := func(i int) int { return l.Card(1, i).X }
	if x(0) != x(1) || x(1) != x(2) || x(2) != x(3) || x(4) <= x(3) || x(5) <= x(4) {
		t.Errorf("the waste: %d %d %d %d %d %d", x(0), x(1), x(2), x(3), x(4), x(5))
	}
	// The stock of Spider lies in a pile for every deal.
	g = solitaire.New(solitaire.Find("spider-4"), 1)
	l = New(g, 1000, 700)
	if l.Card(0, 0) != l.Card(0, 9) || l.Card(0, 10).X <= l.Card(0, 9).X || l.Card(0, 49).X-l.Card(0, 0).X > l.CardW {
		t.Errorf("the stock: %v %v %v", l.Card(0, 9), l.Card(0, 10), l.Card(0, 49))
	}
	// A long column is pressed together to stay on the table.
	for range 5 {
		g.Do(solitaire.Move{Action: solitaire.Click, Stack: 0})
	}
	l = New(g, 1000, 420)
	column := g.Of(solitaire.Spider)[0]
	if b := l.Bounds(column); b.Max.Y > 420 {
		t.Errorf("a column of %d cards ends at %d", len(g.Stacks[column].Cards), b.Max.Y)
	}
}

func TestDrop(t *testing.T) {
	g := solitaire.New(solitaire.Find("freecell"), 1)
	l := New(g, 1000, 700)
	columns := g.Of(solitaire.FreeKing)
	all := func(int) bool { return true }
	// A card that is held over two columns goes to the one it is over most.
	r := l.CardRect(columns[2], 6).Add(image.Pt(l.CardW*6/10, 0))
	if stack, ok := l.Drop(r, all); !ok || stack != columns[3] {
		t.Errorf("dropped on %d", stack)
	}
	if stack, ok := l.Drop(r, func(stack int) bool { return stack != columns[3] }); !ok || stack != columns[2] {
		t.Errorf("dropped on %d when the nearest does not take it", stack)
	}
	if _, ok := l.Drop(r, func(int) bool { return false }); ok {
		t.Error("dropped where nothing takes it")
	}
	if _, ok := l.Drop(r.Add(image.Pt(0, 5000)), all); ok {
		t.Error("dropped next to the table")
	}
}
