// Package table lays a game out on a table of a size: how large the cards
// are, where every stack and every card lies, which card is at a point and
// which stack cards are dropped on. There is no user interface in this
// package: it is tested on any platform.
package table

import (
	"image"
	"math"

	"github.com/mevdschee/cards4win/internal/art"
	"github.com/mevdschee/cards4win/internal/solitaire"
)

// The room around and between the stacks, as a part of the width of a card.
const (
	gapX   = 0.14 // between two columns
	gapY   = 0.20 // between the two rows
	margin = 0.20 // around the table
	// rows is the height that the table is made for, in cards: the row at
	// the top, and a column with room to fan out.
	rows = 4.2
	// minFan is how far cards that lie on each other are kept apart when a
	// column is pressed together, as a part of what they are normally.
	minFan = 0.2
)

// The smallest and the largest width of a card, in pixels.
const (
	MinCard = 30
	MaxCard = 300
)

// Layout is where the cards of a game lie on a table.
type Layout struct {
	Size         image.Point // of the table
	CardW, CardH int

	stacks []image.Point   // the place of every stack
	cards  [][]image.Point // the place of every card of every stack
}

// New lays a game out on a table of w by h pixels.
func New(g *solitaire.Game, w, h int) *Layout {
	l := &Layout{Size: image.Pt(w, h)}
	columns := 1.0
	for _, s := range g.Stacks {
		columns = max(columns, s.X+1)
	}
	// The cards are as large as the width or the height of the table allows.
	byWidth := float64(w) / (columns + (columns-1)*gapX + 2*margin)
	byHeight := float64(h) / (2*margin + gapY + rows*art.AspectH/art.AspectW)
	l.CardW = max(MinCard, min(MaxCard, int(min(byWidth, byHeight))))
	l.CardH = art.Height(l.CardW)

	cw, ch := float64(l.CardW), float64(l.CardH)
	stepX := cw + math.Round(cw*gapX)
	left := math.Round((float64(w) - (columns-1)*stepX - cw) / 2)
	top := math.Round(cw * margin)
	bottom := float64(h) - top
	for _, s := range g.Stacks {
		at := image.Pt(int(left+math.Round(s.X*stepX)), int(top+math.Round(s.Y*(ch+math.Round(cw*gapY)))))
		l.stacks = append(l.stacks, at)

		// How far every card lies from the place of the stack.
		xs, ys := make([]float64, len(s.Cards)), make([]float64, len(s.Cards))
		for i := 1; i < len(s.Cards); i++ {
			xs[i], ys[i] = xs[i-1], ys[i-1]
			if s.Spread > 0 && i <= len(s.Cards)-s.Spread || s.Bundle > 1 && i%s.Bundle != 0 {
				continue // straight on the card under it
			}
			if s.Cards[i-1].Open {
				xs[i] += s.OpenX * cw
				ys[i] += s.OpenY * ch
			} else {
				xs[i] += s.ClosedX * cw
				ys[i] += s.ClosedY * ch
			}
		}
		// A column that does not fit is pressed together.
		press := 1.0
		if n := len(s.Cards); n > 0 && ys[n-1] > 0 {
			if room := bottom - float64(at.Y) - ch; ys[n-1] > room {
				press = max(minFan, room/ys[n-1])
			}
		}
		places := make([]image.Point, len(s.Cards))
		for i := range places {
			places[i] = image.Pt(at.X+int(math.Round(xs[i])), at.Y+int(math.Round(ys[i]*press)))
		}
		l.cards = append(l.cards, places)
	}
	return l
}

func (l *Layout) rect(at image.Point) image.Rectangle {
	return image.Rectangle{Min: at, Max: at.Add(image.Pt(l.CardW, l.CardH))}
}

// Stack returns the place of a stack: where its first card lies.
func (l *Layout) Stack(stack int) image.Rectangle { return l.rect(l.stacks[stack]) }

// Card returns where a card lies: its left top corner.
func (l *Layout) Card(stack, index int) image.Point { return l.cards[stack][index] }

// CardRect returns the room that a card takes.
func (l *Layout) CardRect(stack, index int) image.Rectangle { return l.rect(l.cards[stack][index]) }

// Bounds returns the room that a stack takes with all its cards.
func (l *Layout) Bounds(stack int) image.Rectangle {
	r := l.Stack(stack)
	for i := range l.cards[stack] {
		r = r.Union(l.CardRect(stack, i))
	}
	return r
}

// Hit returns what is at a point: a stack and the index of the card in it,
// or -1 for the place of a stack without cards.
func (l *Layout) Hit(p image.Point) (stack, index int, ok bool) {
	for stack := range l.stacks {
		cards := l.cards[stack]
		for index := len(cards) - 1; index >= 0; index-- {
			if p.In(l.rect(cards[index])) {
				return stack, index, true
			}
		}
		if len(cards) == 0 && p.In(l.Stack(stack)) {
			return stack, -1, true
		}
	}
	return 0, 0, false
}

// Drop returns the stack that cards are dropped on: of the stacks that
// allowed tells may take them, the one that the first of the cards, which
// takes the room r, lies over most.
func (l *Layout) Drop(r image.Rectangle, allowed func(stack int) bool) (stack int, ok bool) {
	best := 0
	for i := range l.stacks {
		over := r.Intersect(l.Bounds(i))
		if area := over.Dx() * over.Dy(); !over.Empty() && area > best && allowed(i) {
			stack, best, ok = i, area, true
		}
	}
	return stack, ok
}
