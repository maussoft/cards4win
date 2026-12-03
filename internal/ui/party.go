//go:build windows

package ui

// When a game is won the cards leave the stacks that they were collected
// on, one after the other: each is thrown up and falls off the table.

import "math/rand/v2"

// flyer is a card in the air.
type flyer struct {
	id           int // of the card
	x, y, vx, vy float64
}

// fountain is the celebration of a game that is won.
type fountain struct {
	order  []int   // the cards in the order that they leave
	next   int     // the first that has not left
	every  float64 // the time between two cards, in milliseconds
	due    float64 // when the next card leaves
	last   float64 // when the cards were last moved
	flyers []flyer
}

// partyTime is about how long the cards take to leave, in milliseconds.
const partyTime = 3200.0

// startParty starts the celebration, or tells at once that the game is won
// when nothing moves by itself.
func (a *App) startParty() {
	if !a.cfg.Animate || a.lay == nil {
		a.wnd.Hwnd().PostMessage(wmParty, 0, 0)
		return
	}
	f := &fountain{due: a.now(), last: a.now()}
	// The top card of every stack, then the cards under them.
	for depth, more := 0, true; more; depth++ {
		more = false
		for _, s := range a.game.Stacks {
			if n := len(s.Cards); s.Foundation && depth < n {
				f.order = append(f.order, s.Cards[n-1-depth].ID)
				more = true
			}
		}
	}
	f.every = partyTime / float64(max(1, len(f.order)))
	a.party = f
}

// stepParty throws the cards that are due and moves those in the air. It
// reports whether the celebration goes on.
func (a *App) stepParty(now float64) bool {
	f := a.party
	seconds := min(now-f.last, 50) / 1000
	f.last = now
	w, h := float64(a.lay.CardW), float64(a.lay.CardH)
	for f.next < len(f.order) && now >= f.due {
		sp := &a.sprites[f.order[f.next]]
		sp.away = true
		side := float64(rand.IntN(2)*2 - 1)
		f.flyers = append(f.flyers, flyer{id: f.order[f.next], x: sp.x, y: sp.y,
			vx: side * (0.3 + 2.6*rand.Float64()) * w, vy: -(2.4 + 2.8*rand.Float64()) * h})
		f.next++
		f.due += f.every
	}
	_, floor := a.tableSize()
	inAir := f.flyers[:0]
	for _, fl := range f.flyers {
		fl.vy += 13 * h * seconds // the cards fall
		fl.x += fl.vx * seconds
		fl.y += fl.vy * seconds
		if fl.y < float64(floor) && fl.x > -w && fl.x < float64(a.cw) {
			inAir = append(inAir, fl)
		}
	}
	f.flyers = inAir
	if f.next == len(f.order) && len(f.flyers) == 0 {
		a.endParty()
		a.wnd.Hwnd().PostMessage(wmParty, 0, 0)
		return false
	}
	return true
}

// endParty stops the celebration: the cards are back where they were
// collected.
func (a *App) endParty() {
	if a.party == nil {
		return
	}
	a.party = nil
	for i := range a.sprites {
		a.sprites[i].away = false
	}
	a.redraw()
}

// skipParty ends the celebration because of a click or a key, and reports
// whether there was one: the click or the key is used up then.
func (a *App) skipParty() bool {
	if a.party == nil {
		return false
	}
	a.endParty()
	a.wnd.Hwnd().PostMessage(wmParty, 0, 0)
	return true
}
