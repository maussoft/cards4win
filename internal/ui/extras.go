//go:build windows

package ui

// What the game does beside the moves of the player: hints, the demo,
// pause, full screen, the players, and the rules and keys under Help.

import (
	"image"

	"github.com/maussoft/cards4win/internal/i18n"
	"github.com/maussoft/cards4win/internal/solitaire"
	"github.com/maussoft/cards4win/internal/stats"
	"github.com/maussoft/cards4win/internal/table"
	"github.com/rodrigocfd/windigo/co"
	"github.com/rodrigocfd/windigo/ui"
	"github.com/rodrigocfd/windigo/win"
)

// Times in milliseconds.
const (
	demoStep  = 700  // between the moves of the demo
	hintFly   = 700  // a hint on its way to where it can go
	hintFade  = 1200 // when it has gone
	hintFrame = 1600 // when the frames around the cards go
)

// extras is the state of what is in this file.
type extras struct {
	// The hints of the game as it is, the next one to show, and the one
	// that is shown.
	hints    []solitaire.Hint
	hintKey  string
	hintNext int
	hint     *hintShow

	demoRun  bool            // the demo plays
	demoSeen map[string]bool // the games that the demo has made, by their key
	demoUsed bool            // the demo played in this game: it does not count as won

	paused bool
	full   *fullScreen // the window as it was before full screen
}

// hintShow is a hint on the table: a frame around the cards that can move
// and around where they can go, and a see-through copy of the cards that
// flies there.
type hintShow struct {
	move     solitaire.Move
	start    float64
	from, to image.Point // where the first card lies, and lands
	cards    []solitaire.Card
}

// showHint shows the next move that the player could make. Asked again in
// the same game it shows the one after it.
func (a *App) showHint() {
	if a.game.Won || a.lay == nil {
		return
	}
	if key := a.game.Key(); key != a.hintKey {
		a.hints, a.hintKey, a.hintNext = a.game.Hints(), key, 0
	}
	if len(a.hints) == 0 {
		a.noMoreMoves()
		return
	}
	m := a.hints[a.hintNext%len(a.hints)].Move
	a.hintNext++
	h := &hintShow{move: m, start: a.now()}
	if m.Action == solitaire.Drag {
		src := a.game.Stacks[m.Source]
		first := len(src.Cards) - m.Amount
		h.cards = src.Cards[first:]
		h.from = a.lay.Card(m.Source, first)
		// Where the cards land is where the game after the move puts them.
		if after, err := solitaire.Parse(a.game.String()); err == nil && after.Do(m) {
			w, hh := a.tableSize()
			lay := table.New(after, w, hh)
			if n := len(after.Stacks[m.Target].Cards); n >= m.Amount {
				h.to = lay.Card(m.Target, n-m.Amount)
			}
		}
	}
	a.hint = h
	a.playSound(soundHint)
	a.startMoving()
	a.redraw()
}

// noMoreMoves tells that there is nothing to play, and offers to undo the
// last move.
func (a *App) noMoreMoves() {
	if !a.canUndo() {
		a.setNote(i18n.T("There is nothing to play here"))
		return
	}
	if ret, _ := a.wnd.Hwnd().MessageBox(i18n.T("There are no more moves. Undo the last move?"), i18n.T("No More Moves"),
		co.MB_YESNO|co.MB_ICONQUESTION); ret == co.ID_YES {
		a.undo()
	}
}

// clearHint takes the hint off the table.
func (a *App) clearHint() {
	if a.hint != nil {
		a.hint = nil
		a.redraw()
	}
}

// hintBusy tells whether the hint is still shown at a time, and takes it
// away when it is not.
func (a *App) hintBusy(now float64) bool {
	if a.hint != nil && now-a.hint.start > hintFrame {
		a.hint = nil
	}
	return a.hint != nil
}

// hintColor is the frame of a hint.
var hintColor = rgb(255, 214, 64)

// drawHint draws the frames and the flying cards of the hint.
func (a *App) drawHint(hdc uintptr, clip win.RECT) {
	h := a.hint
	if h == nil {
		return
	}
	frame := func(r image.Rectangle) {
		t := int32(max(2, a.lay.CardW/30))
		rc := win.RECT{Left: int32(r.Min.X) - t, Top: int32(r.Min.Y) - t, Right: int32(r.Max.X) + t, Bottom: int32(r.Max.Y) + t}
		for _, side := range []win.RECT{
			{Left: rc.Left, Top: rc.Top, Right: rc.Right, Bottom: rc.Top + t},
			{Left: rc.Left, Top: rc.Bottom - t, Right: rc.Right, Bottom: rc.Bottom},
			{Left: rc.Left, Top: rc.Top, Right: rc.Left + t, Bottom: rc.Bottom},
			{Left: rc.Right - t, Top: rc.Top, Right: rc.Right, Bottom: rc.Bottom},
		} {
			fillRect(hdc, &side, hintColor)
		}
	}
	// The top card of a stack, or its place when it has none.
	top := func(stack int) image.Rectangle {
		if n := len(a.game.Stacks[stack].Cards); n > 0 {
			return a.lay.CardRect(stack, n-1)
		}
		return a.lay.Stack(stack)
	}
	m := h.move
	if m.Action != solitaire.Drag {
		frame(top(m.Stack))
		return
	}
	src := a.game.Stacks[m.Source]
	moved := a.lay.CardRect(m.Source, len(src.Cards)-m.Amount).Union(top(m.Source))
	frame(moved)
	frame(top(m.Target))
	t := (a.now() - h.start) / hintFly
	if t >= hintFade/hintFly || a.sheet == nil {
		return
	}
	ease := 1 - (1-min(t, 1))*(1-min(t, 1))*(1-min(t, 1))
	alpha := byte(150)
	if t > 1 {
		alpha = byte(150 * (1 - (t-1)/(hintFade/hintFly-1)))
	}
	dx := float64(h.to.X-h.from.X) * ease
	dy := float64(h.to.Y-h.from.Y) * ease
	for i, c := range h.cards {
		at := a.lay.Card(m.Source, len(src.Cards)-m.Amount+i)
		a.cellAlpha(hdc, clip, a.sheet.Face(int(c.Suit), c.Rank), float64(at.X)+dx, float64(at.Y)+dy, alpha)
	}
}

// ---- the demo ----

// toggleDemo starts the demo, which plays the game, or stops it.
func (a *App) toggleDemo() {
	if a.demoRun {
		a.stopDemo("")
		return
	}
	if a.game.Won {
		return
	}
	a.demoRun, a.demoUsed = true, true
	a.demoSeen = map[string]bool{a.game.Key(): true}
	a.wnd.Hwnd().SetTimer(timerDemo, demoStep)
	a.setNote(i18n.T("The demo plays: click or press a key to stop it"))
}

// stopDemo stops the demo, and tells why when there is a reason.
func (a *App) stopDemo(reason string) {
	if !a.demoRun {
		return
	}
	a.demoRun = false
	a.wnd.Hwnd().KillTimer(timerDemo)
	a.setNote("")
	if reason != "" {
		a.wnd.Hwnd().MessageBox(reason, i18n.T("Demo"), co.MB_OK|co.MB_ICONINFORMATION)
	}
}

// demoMove makes the next move of the demo.
func (a *App) demoMove() {
	if !a.demoRun || a.game.Won {
		a.stopDemo("")
		return
	}
	m, ok := a.game.DemoMove(a.demoSeen, a.autoMode())
	if !ok {
		a.stopDemo(i18n.T("The demo found no more moves."))
		return
	}
	a.play(m)
	a.demoSeen[a.game.Key()] = true
}

// ---- pause ----

// togglePause hides the cards and stops the clock, or goes on.
func (a *App) togglePause() {
	if !a.paused && a.game.Won {
		return
	}
	a.paused = !a.paused
	a.dropDrag()
	a.clearHint()
	a.runClock()
	a.redraw()
}

// ---- the window ----

// toggleStatusBar shows or hides the line at the bottom.
func (a *App) toggleStatusBar() {
	a.cfg.StatusBar = !a.cfg.StatusBar
	a.resized()
}

// fullScreen is the window as it was before it filled the screen.
type fullScreen struct {
	style uintptr
	place win.WINDOWPLACEMENT
}

// toggleFullScreen has the window fill the screen without its frame, or
// puts it back.
func (a *App) toggleFullScreen() {
	h := a.wnd.Hwnd()
	if f := a.full; f != nil {
		a.full = nil
		h.SetWindowLongPtr(co.GWLP_STYLE, f.style)
		h.SetWindowPlacement(&f.place)
		h.SetWindowPos(0, win.POINT{}, win.SIZE{}, co.SWP_NOMOVE|co.SWP_NOSIZE|co.SWP_NOZORDER|co.SWP_NOOWNERZORDER|co.SWP_FRAMECHANGED)
		return
	}
	wp, err := h.GetWindowPlacement()
	if err != nil {
		return
	}
	mi, err := h.MonitorFromWindow(co.MONITOR_DEFAULTTONEAREST).GetMonitorInfo()
	if err != nil {
		return
	}
	style, _ := h.GetWindowLongPtr(co.GWLP_STYLE)
	a.full = &fullScreen{style: style, place: wp}
	h.SetWindowLongPtr(co.GWLP_STYLE, style&^uintptr(co.WS_OVERLAPPEDWINDOW))
	rc := mi.RcMonitor
	h.SetWindowPos(win.HWND(0), win.POINT{X: rc.Left, Y: rc.Top}, win.SIZE{Cx: rc.Right - rc.Left, Cy: rc.Bottom - rc.Top},
		co.SWP_NOOWNERZORDER|co.SWP_FRAMECHANGED)
}

// ---- the players ----

// setPlayer changes to another player. The game of the player before is
// kept for them, and the new player goes on with theirs.
func (a *App) setPlayer(player int) {
	if player == a.cfg.Player {
		return
	}
	a.keep()
	a.saveStats()
	a.cfg.Player = player
	a.stats = stats.LoadPlayer(a.cfgDir, player)
	if a.demo {
		a.stats = stats.Stats{}
	}
	a.open(a.game.Variant)
	a.setNote(i18n.T("Player %d plays", player))
}

// ---- help ----

// showRules tells how the game on the table is played.
func (a *App) showRules() {
	v := a.game.Variant
	a.wnd.Hwnd().MessageBox(i18n.Rules(v.Name, v.Rules), i18n.T("Rules of %s", i18n.T(v.Title)), co.MB_OK|co.MB_ICONINFORMATION)
}

// gameKeys are the keys of the game, for Help, Keys.
func gameKeys() [][2]string {
	t, ctrl := i18n.T, i18n.T("Ctrl")
	return [][2]string{
		{t("F2 or %s+N", ctrl), t("New Game")},
		{ctrl + "+R", t("Restart Game")},
		{"F3", t("Select Game")},
		{"F4", t("Statistics")},
		{t("%s+Z or Backspace", ctrl), t("Undo")},
		{ctrl + "+Y", t("Redo")},
		{t("Mouse back button"), t("Undo")},
		{t("Mouse forward button"), t("Redo")},
		{"H", t("Hint, again for the next one")},
		{"P", t("Pause")},
		{t("Space or D"), t("Deal from the stock")},
		{"F7", t("Automatic moves on or off")},
		{"F11", t("Full screen")},
		{t("Esc"), t("Let go of the cards, or leave full screen")},
		{"F1", t("Keys")},
	}
}

// showKeys lists the keys, in a table that the window paints itself.
func (a *App) showKeys() {
	keys := gameKeys()
	footer := i18n.T("A double click or a right click puts a card away.")
	const pad, row = 16, 22 // at 96 dpi
	left, right := 150, 260
	for _, k := range keys {
		left = max(left, measure(k[0])+16)
		right = max(right, measure(k[1])+8)
	}
	right = max(right, measure(footer)-left+8)
	width := 2*pad + left + right
	height := pad + len(keys)*row + 12 + row + 14 + 26 + pad
	wnd := newModal(a.wnd, ui.OptsModal().Title(i18n.T("Keys")).Size(ui.Dpi(width, height)))
	closeBtn := ui.NewButton(wnd, ui.OptsButton().Text(i18n.T("Close")).Position(ui.Dpi(width-pad-80, height-pad-26)).Width(ui.DpiX(80)).
		CtrlId(uint16(co.ID_OK)).CtrlStyle(co.BS_DEFPUSHBUTTON))
	closeBtn.On().BnClicked(func() { closeModal(wnd) })
	wnd.On().WmCommandAccelMenu(uint16(co.ID_CANCEL), func() { closeModal(wnd) }) // Esc
	normal := uiFont(-messageFont().Height, 400)
	wnd.On().WmCreate(func(_ ui.WmCreate) int {
		closeBtn.Hwnd().SendMessage(co.WM_SETFONT, win.WPARAM(normal), 1)
		wnd.UiThread(func() { closeBtn.Focus() })
		return 0
	})
	wnd.On().WmPaint(func() {
		var ps win.PAINTSTRUCT
		hdcW, err := wnd.Hwnd().BeginPaint(&ps)
		if err != nil {
			return
		}
		defer wnd.Hwnd().EndPaint(&ps)
		hdc := uintptr(hdcW)
		procSetBkMode.Call(hdc, 1) // TRANSPARENT
		old := selectObject(hdc, normal)
		defer selectObject(hdc, old)
		px := func(x, y, w int) win.RECT {
			return win.RECT{Left: int32(ui.DpiX(x)), Top: int32(ui.DpiY(y)), Right: int32(ui.DpiX(x + w)), Bottom: int32(ui.DpiY(y + row))}
		}
		for i, k := range keys {
			y := pad + i*row
			setTextColor(hdc, colors.textDim)
			drawText(hdc, k[0], px(pad, y, left), dtVCenter|dtSingleLine|dtNoPrefix)
			setTextColor(hdc, colors.text)
			drawText(hdc, k[1], px(pad+left, y, right), dtVCenter|dtSingleLine|dtNoPrefix)
		}
		drawText(hdc, footer, px(pad, pad+len(keys)*row+12, left+right), dtVCenter|dtSingleLine|dtNoPrefix)
	})
	wnd.ShowModal()
	deleteObject(normal)
}
