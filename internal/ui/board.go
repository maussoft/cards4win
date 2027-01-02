//go:build windows

package ui

// The table: the cards of the game where the layout puts them, drawn from
// a sheet with all cards in the size of the window. A card that changes
// place glides there, whatever made it change: a move, an undo, a deal.
// The mouse takes cards off a stack and drops them on another.

import (
	"image"
	"sort"
	"time"

	"github.com/maussoft/cards4win/internal/art"
	"github.com/maussoft/cards4win/internal/i18n"
	"github.com/maussoft/cards4win/internal/solitaire"
	"github.com/maussoft/cards4win/internal/table"
	"github.com/rodrigocfd/windigo/co"
	"github.com/rodrigocfd/windigo/ui"
	"github.com/rodrigocfd/windigo/win"
)

// Times in milliseconds.
const (
	glideTime = 170.0 // a card on its way to another place
	routeStep = 28.0  // between cards that go different ways at once
	autoStep  = 110.0 // between the moves that the game makes itself
	dealTime  = 260.0 // a card that is dealt
	dealAll   = 700.0 // from the first to the last card of a deal
	noteTime  = 4000  // a remark in the status line
	sheetWait = 90    // after the window changed size, before the cards are drawn again
)

// wmParty is posted when the game is won and the cards have come to rest,
// to tell so when the window is done with what it was doing.
const wmParty = co.WM_APP + 1

// sprite is a card as it is drawn.
type sprite struct {
	card         solitaire.Card
	stack, index int     // where it is in the game
	x, y         float64 // where it is drawn, on the table
	fx, fy       float64 // where it comes from
	tx, ty       float64 // where it goes
	// When it leaves and how long it takes, in milliseconds. A card that
	// lies still has no time to take.
	start, dur float64
	// Where it lay when it was sent on its way: until it leaves it is drawn
	// there among the cards of that stack, in the order they had.
	zStack, zIndex int
	stay           bool // it goes to another place in the same stack
	placed         bool // it has been on the table
	closed         bool // it shows its back until it leaves: it waits to be dealt
	away           bool // it has flown off, after the game was won
	next           *leg // where it goes after it was dealt
}

// leg is the way that a card goes after it was dealt.
type leg struct {
	tx, ty, start float64
	// Where it was dealt to, like in sprite.
	zStack, zIndex int
	stay           bool
}

// dragging is what the mouse holds.
type dragging struct {
	stack, index int         // the first of the cards that are held
	grab         image.Point // from the corner of that card to the mouse
	from         image.Point // where the mouse went down
	moved        bool        // far enough to be a drag and not a click
}

// board is the table as it is drawn.
type board struct {
	tbl        *ui.Control // the table: a control that fills the window
	epoch      time.Time
	cw, ch     int32 // the size of the table
	cv         canvas
	statusFont uintptr

	lay     *table.Layout
	sprites []sprite // by the ID of the card
	moving  bool     // timerMove runs

	// The sheet with the cards: where they are on it, and the bitmap.
	sheet     *art.Sheet
	pic       *picture
	sheetBack string
	sheetGen  int // counts the sheets that were asked for

	drag    *dragging
	pressed struct {
		stack int
		ok    bool
	}

	note string // a remark in the status line

	celebrated bool      // the game that is won was counted
	partyDue   bool      // and is celebrated when the cards lie still
	party      *fountain // the celebration
}

// now is the time in milliseconds since the program started.
func (a *App) now() float64 { return float64(time.Since(a.epoch)) / float64(time.Millisecond) }

// statusHeight is the height of the status line, 0 when it is hidden.
func (a *App) statusHeight() int32 {
	if !a.cfg.StatusBar {
		return 0
	}
	return dpi(26)
}

// newTable makes the control that the table is drawn on. It has the
// keyboard, for the keys that are not in a menu.
func (a *App) newTable() {
	a.tbl = ui.NewControl(a.wnd, ui.OptsControl().
		ClassCursor(win.HCURSOR(loadCursor(idcArrow))).
		ClassBrush(win.HBRUSH(0)).
		Style(co.WS_CHILD|co.WS_VISIBLE|co.WS_TABSTOP).
		ExStyle(co.WS_EX_LEFT))
	a.boardEvents()
}

// focus gives the table the keyboard.
func (a *App) focus() {
	if h := a.tbl.Hwnd(); h != 0 && win.GetFocus() != h {
		h.SetFocus()
	}
}

// tableSize is the room for the cards: the table without the status line.
func (a *App) tableSize() (int, int) {
	return int(a.cw), int(max(1, a.ch-a.statusHeight()))
}

func toPoint(pt win.POINT) image.Point { return image.Pt(int(pt.X), int(pt.Y)) }

// invalidate has a part of the table painted again, or all of it with nil.
func (a *App) invalidate(rc *win.RECT) {
	if h := a.tbl.Hwnd(); h != 0 {
		h.InvalidateRect(rc, false)
	}
}

func (a *App) redraw() { a.invalidate(nil) }

func (a *App) statusRect() win.RECT {
	return win.RECT{Left: 0, Top: a.ch - a.statusHeight(), Right: a.cw, Bottom: a.ch}
}

func (a *App) redrawStatus() {
	rc := a.statusRect()
	a.invalidate(&rc)
}

// setNote shows a remark in the status line for a while, or takes it away
// with "".
func (a *App) setNote(text string) {
	if text == a.note {
		return
	}
	a.note = text
	a.wnd.Hwnd().KillTimer(timerNote)
	if text != "" {
		a.wnd.Hwnd().SetTimer(timerNote, noteTime)
	}
	a.redrawStatus()
}

// resized lays the table out for the size that the window has now.
func (a *App) resized() {
	rc, err := a.wnd.Hwnd().GetClientRect()
	if err != nil || a.tbl.Hwnd() == 0 {
		return
	}
	line := a.menuLine()
	a.cw, a.ch = rc.Right, max(0, rc.Bottom-line)
	a.tbl.Hwnd().SetWindowPos(0, win.POINT{Y: line}, win.SIZE{Cx: a.cw, Cy: a.ch}, co.SWP_NOZORDER|co.SWP_NOACTIVATE)
	a.wnd.Hwnd().InvalidateRect(nil, true) // the line
	if a.game != nil {
		a.dropDrag()
		a.arrange(false, 0)
		a.wantSheet()
	}
	a.redraw()
}

// setCards puts the cards of a new game on the table. With deal they come
// from the stock one by one, or from above the table when there is none.
// It returns the time in milliseconds until the last card is dealt.
func (a *App) setCards(deal bool) float64 {
	a.sprites = make([]sprite, a.game.Cards())
	a.celebrated, a.partyDue = a.game.Won, false
	a.arrange(false, 0)
	if a.lay == nil {
		return 0
	}
	a.wantSheet()
	if !deal || !a.cfg.Animate {
		return 0
	}
	from := image.Pt((a.lay.Size.X-a.lay.CardW)/2, -2*a.lay.CardH)
	if decks := a.game.Of(solitaire.Deck); len(decks) > 0 {
		from = a.lay.Stack(decks[0]).Min
	}
	var order []*sprite
	for row, more := 0, true; more; row++ {
		more = false
		for _, s := range a.game.Stacks {
			if s.Kind != solitaire.Deck && row < len(s.Cards) {
				order = append(order, &a.sprites[s.Cards[row].ID])
				more = true
			}
		}
	}
	now, step := a.now(), min(22, dealAll/float64(max(1, len(order))))
	for i, sp := range order {
		sp.x, sp.y, sp.fx, sp.fy = float64(from.X), float64(from.Y), float64(from.X), float64(from.Y)
		sp.start, sp.dur, sp.closed = now+80+float64(i)*step, dealTime, true
	}
	a.startMoving()
	return 80 + float64(max(0, len(order)-1))*step + dealTime
}

// arrange lays the game out and gives every card its place. With animate a
// card that lies elsewhere glides there, after a delay in milliseconds;
// cards that go from one stack to another leave together, and those that
// go other ways leave one after the other. A card that still has to be dealt
// is dealt first, and goes on from there.
func (a *App) arrange(animate bool, delay float64) {
	if a.game == nil || a.cw <= 0 || a.ch <= 0 {
		return
	}
	w, h := a.tableSize()
	a.lay = table.New(a.game, w, h)
	animate = animate && a.cfg.Animate
	now := a.now()
	type route struct{ from, to int }
	routes := map[route]int{}
	for stack, s := range a.game.Stacks {
		for index, card := range s.Cards {
			sp := &a.sprites[card.ID]
			at := a.lay.Card(stack, index)
			tx, ty := float64(at.X), float64(at.Y)
			from, fromIndex := sp.stack, sp.index
			sp.card, sp.stack, sp.index = card, stack, index
			switch {
			case !animate || !sp.placed:
				sp.x, sp.y, sp.tx, sp.ty, sp.dur, sp.placed, sp.closed = tx, ty, tx, ty, 0, true, false
				sp.next = nil
			case sp.tx == tx && sp.ty == ty && (sp.dur > 0 || sp.x == tx && sp.y == ty):
				// It lies there, or is on its way.
				sp.next = nil
			case sp.next != nil && sp.next.tx == tx && sp.next.ty == ty:
				// It goes there after it was dealt.
			default:
				moving := sp.dur > 0
				dealt := sp.next != nil || moving && sp.closed // it is dealt first
				stay := from == stack
				switch {
				case sp.next != nil:
					stay = stay && sp.next.stay
				case dealt:
					sp.next = &leg{zStack: from, zIndex: fromIndex}
				case moving:
					stay = stay && sp.stay
				default:
					sp.zStack, sp.zIndex = from, fromIndex
				}
				start := now + delay
				if !stay {
					// Cards that close up in their stack go with the move
					// that made them do so; the others take turns.
					r := route{from, stack}
					n, ok := routes[r]
					if !ok {
						n = len(routes)
						routes[r] = n
					}
					start += float64(n) * routeStep
				}
				if dealt {
					sp.next.tx, sp.next.ty, sp.next.start, sp.next.stay = tx, ty, start, stay
					continue
				}
				sp.stay = stay
				if moving && sp.start <= now {
					start = now // it is in the air: it does not stop there
				}
				sp.fx, sp.fy, sp.tx, sp.ty = sp.x, sp.y, tx, ty
				sp.start, sp.dur = start, glideTime
			}
		}
	}
	a.startMoving()
	a.redraw()
}

// startMoving starts the timer that moves the cards, when there is
// something to move.
func (a *App) startMoving() {
	if a.moving {
		return
	}
	busy := a.partyDue || a.party != nil || a.hint != nil
	for i := range a.sprites {
		busy = busy || a.sprites[i].dur > 0
	}
	if busy {
		a.moving = true
		a.wnd.Hwnd().SetTimer(timerMove, 15)
	}
}

// tick moves the cards that are on their way.
func (a *App) tick() {
	now := a.now()
	busy := false
	for i := range a.sprites {
		sp := &a.sprites[i]
		if sp.dur == 0 {
			continue
		}
		t := (now - sp.start) / sp.dur
		switch {
		case t >= 1:
			sp.x, sp.y, sp.dur, sp.closed = sp.tx, sp.ty, 0, false
			if n := sp.next; n != nil { // it was dealt, and goes on
				sp.fx, sp.fy, sp.tx, sp.ty = sp.x, sp.y, n.tx, n.ty
				sp.start, sp.dur = max(now, n.start), glideTime
				sp.zStack, sp.zIndex, sp.stay, sp.next = n.zStack, n.zIndex, n.stay, nil
				busy = true
			}
		case t > 0:
			ease := 1 - (1-t)*(1-t)*(1-t) // fast at first, slow at the end
			sp.x, sp.y, sp.closed = sp.fx+(sp.tx-sp.fx)*ease, sp.fy+(sp.ty-sp.fy)*ease, false
			busy = true
		default:
			busy = true // it has not left yet
		}
	}
	if !busy && a.partyDue {
		a.partyDue = false
		a.startParty()
	}
	if a.party != nil {
		busy = a.stepParty(now)
	}
	busy = a.hintBusy(now) || busy
	if !busy {
		a.moving = false
		a.wnd.Hwnd().KillTimer(timerMove)
	}
	a.redraw()
}

// ---- the sheet with the cards ----

// wantSheet sees to it that the cards are drawn in the size of the layout
// and with the back of the settings. The first time that is done at once.
// Later the cards that there are get stretched until the new ones are
// drawn, which happens beside the window, a moment after its size last
// changed.
func (a *App) wantSheet() {
	if a.lay == nil {
		return
	}
	if a.sheet != nil && a.sheet.W == a.lay.CardW && a.sheet.H == a.lay.CardH && a.sheetBack == a.cfg.Back {
		a.wnd.Hwnd().KillTimer(timerSheet)
		a.sheetGen++ // a sheet that is being drawn is not wanted any more
		return
	}
	if a.sheet == nil {
		a.setSheet(art.NewSheet(a.lay.CardW, a.lay.CardH, a.cfg.Back), a.cfg.Back)
		return
	}
	a.wnd.Hwnd().SetTimer(timerSheet, sheetWait)
}

// drawSheet draws the cards in another goroutine and shows them when they
// are done, unless another sheet was asked for by then.
func (a *App) drawSheet() {
	a.wnd.Hwnd().KillTimer(timerSheet)
	if a.lay == nil {
		return
	}
	a.sheetGen++
	gen, w, h, back := a.sheetGen, a.lay.CardW, a.lay.CardH, a.cfg.Back
	go func() {
		sheet := art.NewSheet(w, h, back)
		a.wnd.UiThread(func() {
			if gen == a.sheetGen {
				a.setSheet(sheet, back)
			}
		})
	}()
}

func (a *App) setSheet(sheet *art.Sheet, back string) {
	pic := pictureOf(sheet.Image)
	if pic == nil {
		return // no room for it: the old one stays
	}
	a.pic.free()
	a.pic, a.sheet, a.sheetBack = pic, sheet, back
	sheet.Image = nil // the bitmap has the pixels now
	a.redraw()
}

// ---- painting ----

func (a *App) paint() {
	var ps win.PAINTSTRUCT
	hdcW, err := a.tbl.Hwnd().BeginPaint(&ps)
	if err != nil {
		return
	}
	defer a.tbl.Hwnd().EndPaint(&ps)
	if a.cw <= 0 || a.ch <= 0 {
		return
	}
	hdc := a.cv.begin(uintptr(hdcW), a.cw, a.ch)
	a.draw(hdc, ps.RcPaint)
	a.cv.end(uintptr(hdcW), ps.RcPaint)
}

// cell draws a cell of the sheet with its left top corner at a place of
// the table, when it is in the part of the window that is painted.
func (a *App) cell(hdc uintptr, clip win.RECT, src image.Rectangle, x, y float64) {
	dst := win.RECT{Left: int32(x + 0.5), Top: int32(y + 0.5)}
	if x < 0 {
		dst.Left = int32(x - 0.5)
	}
	if y < 0 {
		dst.Top = int32(y - 0.5)
	}
	dst.Right, dst.Bottom = dst.Left+int32(a.lay.CardW), dst.Top+int32(a.lay.CardH)
	if dst.Right <= clip.Left || dst.Left >= clip.Right || dst.Bottom <= clip.Top || dst.Top >= clip.Bottom {
		return
	}
	a.pic.blend(hdc, dst, win.RECT{Left: int32(src.Min.X), Top: int32(src.Min.Y), Right: int32(src.Max.X), Bottom: int32(src.Max.Y)})
}

// cellAlpha draws a cell of the sheet see-through, as opaque as alpha
// says, from 0 to 255.
func (a *App) cellAlpha(hdc uintptr, clip win.RECT, src image.Rectangle, x, y float64, alpha byte) {
	dst := win.RECT{Left: int32(x + 0.5), Top: int32(y + 0.5)}
	dst.Right, dst.Bottom = dst.Left+int32(a.lay.CardW), dst.Top+int32(a.lay.CardH)
	if dst.Right <= clip.Left || dst.Left >= clip.Right || dst.Bottom <= clip.Top || dst.Top >= clip.Bottom {
		return
	}
	a.pic.blendAlpha(hdc, dst, win.RECT{Left: int32(src.Min.X), Top: int32(src.Min.Y), Right: int32(src.Max.X), Bottom: int32(src.Max.Y)}, alpha)
}

// face returns where a card is on the sheet, as it lies: open or closed.
func (a *App) face(sp *sprite) image.Rectangle {
	if sp.card.Open && !sp.closed {
		return a.sheet.Face(int(sp.card.Suit), sp.card.Rank)
	}
	return a.sheet.Back()
}

// draw paints the window: the table, the places of the stacks, the cards
// that lie still, the cards that are on their way, the cards that the
// mouse holds and the status line.
func (a *App) draw(hdc uintptr, clip win.RECT) {
	fillRect(hdc, &clip, feltColor)
	switch {
	case a.paused:
		w, h := a.tableSize()
		rc := win.RECT{Right: int32(w), Bottom: int32(h)}
		old := selectObject(hdc, a.statusFont)
		procSetBkMode.Call(hdc, 1) // TRANSPARENT
		setTextColor(hdc, statusText)
		drawText(hdc, i18n.T("Paused. Click or press a key to go on."), rc, dtCenter|dtVCenter|dtSingleLine)
		selectObject(hdc, old)
	case a.game != nil && a.lay != nil && a.pic != nil:
		a.drawCards(hdc, clip)
		a.drawHint(hdc, clip)
	}
	if a.cfg.StatusBar {
		a.drawStatus(hdc)
	}
}

func (a *App) drawCards(hdc uintptr, clip win.RECT) {
	for i, s := range a.game.Stacks {
		slot := art.SlotPlain
		switch {
		case s.Foundation && s.Kind != solitaire.GolfWaste:
			slot = art.SlotAce
		case s.Kind == solitaire.Deck && a.canDealAgain():
			slot = art.SlotDeck
		case s.Kind == solitaire.Deck:
			slot = art.SlotDone
		}
		at := a.lay.Stack(i).Min
		a.cell(hdc, clip, a.sheet.Place(slot), float64(at.X), float64(at.Y))
	}

	// The cards that the mouse holds are drawn last, with their shadow.
	held := func(sp *sprite) bool {
		return a.drag != nil && a.drag.moved && sp.stack == a.drag.stack && sp.index >= a.drag.index
	}
	now := a.now()
	var waiting, flying, inHand []*sprite
	for _, s := range a.game.Stacks {
		for _, card := range s.Cards {
			sp := &a.sprites[card.ID]
			switch {
			case sp.away:
			case held(sp):
				inHand = append(inHand, sp)
			case sp.dur > 0 && sp.start > now:
				waiting = append(waiting, sp)
			case sp.dur > 0:
				flying = append(flying, sp)
			default:
				a.cell(hdc, clip, a.face(sp), sp.x, sp.y)
			}
		}
	}
	// A card that waits lies where it lay, in the order that it had there.
	// Cards that close up in their stack stay under those that leave it,
	// and a card that left later lands on the cards that left before it.
	sort.SliceStable(waiting, func(i, j int) bool {
		if waiting[i].zStack != waiting[j].zStack {
			return waiting[i].zStack < waiting[j].zStack
		}
		return waiting[i].zIndex < waiting[j].zIndex
	})
	sort.SliceStable(flying, func(i, j int) bool {
		if flying[i].stay != flying[j].stay {
			return flying[i].stay
		}
		return flying[i].start < flying[j].start
	})
	for _, sp := range append(waiting, flying...) {
		a.cell(hdc, clip, a.face(sp), sp.x, sp.y)
	}
	lift := float64(max(2, a.lay.CardW/24))
	for _, sp := range inHand {
		a.cell(hdc, clip, a.sheet.Shadow(), sp.x+lift, sp.y+lift*1.5)
	}
	for _, sp := range inHand {
		a.cell(hdc, clip, a.face(sp), sp.x, sp.y)
	}
	if a.party != nil {
		for _, f := range a.party.flyers {
			a.cell(hdc, clip, a.face(&a.sprites[f.id]), f.x, f.y)
		}
	}
}

// canDealAgain tells whether a click on a stock without cards does
// something: in Solitaire the waste is turned over.
func (a *App) canDealAgain() bool { return a.game.Variant.Redeal }

func (a *App) drawStatus(hdc uintptr) {
	rc := a.statusRect()
	fillRect(hdc, &rc, statusColor)
	if a.game == nil {
		return
	}
	old := selectObject(hdc, a.statusFont)
	defer selectObject(hdc, old)
	pad := dpi(12)
	rc.Left, rc.Right = rc.Left+pad, rc.Right-pad
	left := i18n.T(a.game.Variant.Title) + "   " + i18n.T("Game %d", a.game.Number)
	if a.daily != "" {
		left += "   " + i18n.T("Game of the Day")
	}
	if a.cfg.Player > 1 {
		left += "   " + i18n.T("Player %d", a.cfg.Player)
	}
	right := i18n.T("Moves: %d", a.game.Count()) + "      " + i18n.T("Time: %s", clockText(a.seconds()))
	setTextColor(hdc, statusText)
	drawText(hdc, left, rc, dtVCenter)
	drawText(hdc, right, rc, dtVCenter|dtRight)
	if a.note != "" {
		// Between the two, where there is room for it.
		rc.Left += textWidth(hdc, utf16Of(left)) + pad
		rc.Right -= textWidth(hdc, utf16Of(right)) + pad
		if rc.Right-rc.Left >= textWidth(hdc, utf16Of(a.note)) {
			setTextColor(hdc, statusNote)
			drawText(hdc, a.note, rc, dtVCenter|dtCenter)
		}
	}
}

// ---- the mouse and the keyboard ----

func (a *App) boardEvents() {
	// The timers and the message are those of the window.
	main := a.wnd.On()
	main.WmTimer(timerMove, a.tick)
	main.WmTimer(timerClock, a.redrawStatus)
	main.WmTimer(timerSheet, a.drawSheet)
	main.WmTimer(timerNote, func() { a.setNote("") })
	main.WmTimer(timerDemo, a.demoMove)
	main.Wm(wmParty, func(_ ui.Wm) uintptr {
		if a.game.Won {
			a.congratulate()
		}
		return 0
	})
	// The back and forward buttons of the mouse, and those keys on a
	// keyboard, undo and redo. Other commands, like the volume keys, go on
	// to Windows.
	main.Wm(co.WM_APPCOMMAND, func(p ui.Wm) uintptr {
		cmd := ui.WmAppCommand{Raw: p}.AppCommand()
		if cmd != co.APPCOMMAND_BROWSER_BACKWARD && cmd != co.APPCOMMAND_BROWSER_FORWARD {
			return a.wnd.Hwnd().DefWindowProc(p.Msg, p.WParam, p.LParam)
		}
		if !a.skipParty() && !a.interrupt() && a.drag == nil {
			if cmd == co.APPCOMMAND_BROWSER_BACKWARD {
				a.undo()
			} else {
				a.redoMove()
			}
		}
		return 1
	})

	on := a.tbl.On()
	on.WmEraseBkgnd(func(_ ui.WmEraseBkgnd) int { return 1 })
	on.WmPaint(a.paint)
	on.WmLButtonDown(func(p ui.WmMouse) {
		a.focus()
		a.mouseDown(toPoint(p.Pos()))
	})
	on.WmLButtonDblClk(func(p ui.WmMouse) {
		// The second of two fast clicks. When it puts no card away it is a
		// click like any other: it may start a drag.
		if pt := toPoint(p.Pos()); !a.skipParty() && !a.interrupt() && !a.putAway(pt) {
			a.mouseDown(pt)
		}
	})
	on.WmMouseMove(func(p ui.WmMouse) { a.mouseMove(toPoint(p.Pos())) })
	on.WmLButtonUp(func(p ui.WmMouse) { a.mouseUp(toPoint(p.Pos())) })
	on.WmRButtonUp(func(p ui.WmMouse) {
		if !a.skipParty() && !a.interrupt() && a.drag == nil {
			a.putAway(toPoint(p.Pos()))
		}
	})
	on.WmCaptureChanged(func(_ ui.WmCaptureChanged) {
		// The mouse was taken away, by Alt+Tab for one: the cards go back.
		if a.drag != nil {
			a.drag = nil
			a.arrange(true, 0)
		}
		a.pressed.ok = false
	})
	on.WmKeyDown(func(p ui.WmKey) {
		key := p.VirtualKeyCode()
		if key == co.VK_SHIFT || key == co.VK_CONTROL || key == co.VK_MENU {
			return
		}
		if a.skipParty() || a.interrupt() {
			return
		}
		switch key {
		case co.VK_SPACE, co.VK('D'):
			if decks := a.game.Of(solitaire.Deck); len(decks) > 0 {
				a.click(decks[0])
			}
		case co.VK_ESCAPE:
			if a.drag != nil {
				win.ReleaseCapture() // the cards go back
			} else if a.full != nil {
				a.toggleFullScreen()
			}
		case co.VK_BACK:
			a.undo()
		case co.VK('H'):
			a.showHint()
		case co.VK('P'):
			a.togglePause()
		}
	})
}

// interrupt stops the demo or ends the pause, because of a click or a
// key, and reports whether it did: the click or the key is used up then.
func (a *App) interrupt() bool {
	switch {
	case a.demoRun:
		a.stopDemo("")
	case a.paused:
		a.togglePause()
	default:
		return false
	}
	return true
}

func (a *App) mouseDown(pt image.Point) {
	if a.skipParty() || a.interrupt() || a.lay == nil {
		return
	}
	a.pressed.ok = false
	stack, index, ok := a.lay.Hit(pt)
	if !ok {
		return
	}
	a.pressed.stack, a.pressed.ok = stack, true
	if index >= 0 && !a.game.Won && a.game.Stacks[stack].CanDrag(index) {
		a.drag = &dragging{stack: stack, index: index, grab: pt.Sub(a.lay.Card(stack, index)), from: pt}
	}
	a.tbl.Hwnd().SetCapture()
}

func (a *App) mouseMove(pt image.Point) {
	d := a.drag
	if d == nil {
		return
	}
	if far := int(dpi(4)); !d.moved {
		if move := pt.Sub(d.from); move.X > -far && move.X < far && move.Y > -far && move.Y < far {
			return
		}
		d.moved = true
	}
	// The cards keep the places that they have among each other.
	first := a.lay.Card(d.stack, d.index)
	for index, card := range a.game.Stacks[d.stack].Cards {
		if index >= d.index {
			sp := &a.sprites[card.ID]
			at := pt.Sub(d.grab).Add(a.lay.Card(d.stack, index).Sub(first))
			sp.x, sp.y, sp.dur, sp.next = float64(at.X), float64(at.Y), 0, nil
		}
	}
	a.redraw()
}

func (a *App) mouseUp(pt image.Point) {
	d, pressed := a.drag, a.pressed
	a.drag, a.pressed.ok = nil, false
	win.ReleaseCapture()
	if a.lay == nil {
		return
	}
	if d != nil && d.moved {
		a.drop(d)
		return
	}
	if stack, _, ok := a.lay.Hit(pt); ok && pressed.ok && stack == pressed.stack {
		a.click(stack)
	}
}

// dropDrag lets go of what the mouse holds, without a move.
func (a *App) dropDrag() {
	if a.drag != nil {
		win.ReleaseCapture() // the cards go back
	}
}

// drop puts the cards that the mouse holds on the stack that they are over
// and that takes them. When there is none they go back.
func (a *App) drop(d *dragging) {
	cards := a.game.Stacks[d.stack].Cards
	amount := len(cards) - d.index
	sp := &a.sprites[cards[d.index].ID]
	at := image.Pt(int(sp.x), int(sp.y))
	over := image.Rectangle{Min: at, Max: at.Add(image.Pt(a.lay.CardW, a.lay.CardH))}
	target, ok := a.lay.Drop(over, func(target int) bool { return a.game.CanMove(d.stack, amount, target) })
	if !ok || !a.play(solitaire.Move{Action: solitaire.Drag, Source: d.stack, Amount: amount, Target: target}) {
		a.playSound(soundRefused)
		a.arrange(true, 0)
	}
}

// click is a click on a stack: on the stock it deals, and on a closed card
// on top of a stack it turns it over, when the player does that.
func (a *App) click(stack int) {
	if a.game.Won {
		return
	}
	s := a.game.Stacks[stack]
	closed := len(s.Cards) > 0 && !s.Cards[len(s.Cards)-1].Open
	if s.Kind != solitaire.Deck && !(a.game.ByHand && closed) {
		return
	}
	if !a.play(solitaire.Move{Action: solitaire.Click, Stack: stack}) {
		if note := a.game.Refused(stack); note != "" {
			a.playSound(soundRefused)
			a.setNote(i18n.T(note))
		}
	}
}

// putAway is a double click or a right click: on the stock it deals, on
// the top card of a stack it puts that card away. It reports whether it
// did something.
func (a *App) putAway(pt image.Point) bool {
	if a.lay == nil || a.game.Won {
		return false
	}
	a.pressed.ok = false
	stack, index, ok := a.lay.Hit(pt)
	if !ok {
		return false
	}
	if a.game.Stacks[stack].Kind == solitaire.Deck {
		a.click(stack)
		return true
	}
	return index == len(a.game.Stacks[stack].Cards)-1 && a.play(solitaire.Move{Action: solitaire.DoubleClick, Stack: stack})
}
