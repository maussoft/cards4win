//go:build windows

package ui

// Select Game: every game in a list, by family, with the favorites first.
// Every row shows about how many games a good player wins. A click on a
// row plays that game, a click on its star makes it a favorite. The list
// is painted by the window itself.

import (
	"fmt"
	"math"
	"slices"
	"unsafe"

	"github.com/maussoft/cards4win/internal/solitaire"
	"github.com/rodrigocfd/windigo/co"
	"github.com/rodrigocfd/windigo/ui"
	"github.com/rodrigocfd/windigo/win"
)

// listRow is a row of the list of games: the head of a family, or a game.
type listRow struct {
	head    string
	variant *solitaire.Variant
}

// The colours of the win chance: easy, not so easy and hard.
var (
	easyColor   = rgb(46, 160, 67)
	mediumColor = rgb(230, 160, 0)
	hardColor   = rgb(210, 70, 60)
	starColor   = rgb(230, 170, 0)
)

// gameRows returns the rows of the list: the favorites, then every family
// with the games that are not favorites, the easiest first.
func (a *App) gameRows() []listRow {
	easiest := func(x, y *solitaire.Variant) int {
		switch {
		case x.WinRate > y.WinRate:
			return -1
		case x.WinRate < y.WinRate:
			return 1
		}
		return 0
	}
	var rows []listRow
	group := func(head string, keep func(v *solitaire.Variant) bool) {
		var list []*solitaire.Variant
		for _, v := range solitaire.Variants {
			if keep(v) {
				list = append(list, v)
			}
		}
		if len(list) == 0 {
			return
		}
		slices.SortStableFunc(list, easiest)
		rows = append(rows, listRow{head: head})
		for _, v := range list {
			rows = append(rows, listRow{variant: v})
		}
	}
	group("Favorites", a.favorite)
	for _, g := range solitaire.Groups {
		group(g, func(v *solitaire.Variant) bool { return v.Group == g && !a.favorite(v) })
	}
	return rows
}

func (a *App) favorite(v *solitaire.Variant) bool { return slices.Contains(a.cfg.Favorites, v.Name) }

func (a *App) toggleFavorite(v *solitaire.Variant) {
	if i := slices.Index(a.cfg.Favorites, v.Name); i >= 0 {
		a.cfg.Favorites = slices.Delete(a.cfg.Favorites, i, i+1)
	} else {
		a.cfg.Favorites = append(a.cfg.Favorites, v.Name)
	}
}

// selectGame shows the list of games, and plays the one that is chosen.
func (a *App) selectGame() {
	const pad, row, head, star, bar = 16, 24, 28, 28, 90 // at 96 dpi
	width := 400
	// Room for every game and for the heads of all families and the
	// favorites, whichever games are favorites.
	height := pad + len(solitaire.Variants)*row + (len(solitaire.Groups)+1)*head + 8 + 20 + 14 + 26 + pad
	wnd := newModal(a.wnd, ui.OptsModal().Title("Select Game").Size(ui.Dpi(width, height)))
	closeBtn := ui.NewButton(wnd, ui.OptsButton().Text("Close").Position(ui.Dpi(width-pad-80, height-pad-26)).Width(ui.DpiX(80)).
		CtrlId(uint16(co.ID_CANCEL)))

	rows := a.gameRows()
	hot := -1 // the row under the mouse or chosen with the keys
	for i, r := range rows {
		if r.variant == a.game.Variant {
			hot = i
		}
	}
	// rowRect is where a row is, in pixels.
	rowRect := func(i int) win.RECT {
		y := pad
		for _, r := range rows[:i] {
			y += map[bool]int{true: head, false: row}[r.head != ""]
		}
		h := map[bool]int{true: head, false: row}[rows[i].head != ""]
		return win.RECT{Left: int32(ui.DpiX(pad)), Top: int32(ui.DpiY(y)), Right: int32(ui.DpiX(width - pad)), Bottom: int32(ui.DpiY(y + h))}
	}
	at := func(pt win.POINT) int {
		for i, r := range rows {
			if r.variant != nil && inRect(rowRect(i), pt) {
				return i
			}
		}
		return -1
	}
	redraw := func() { wnd.Hwnd().InvalidateRect(nil, true) }
	var chosen *solitaire.Variant
	play := func(i int) {
		if i >= 0 && rows[i].variant != nil {
			chosen = rows[i].variant
			wnd.Hwnd().PostMessage(co.WM_CLOSE, 0, 0) // after the click is done
		}
	}
	toggle := func(i int) {
		if i < 0 || rows[i].variant == nil {
			return
		}
		v := rows[i].variant
		a.toggleFavorite(v)
		rows = a.gameRows()
		for j, r := range rows {
			if r.variant == v {
				hot = j
			}
		}
		redraw()
	}
	closeBtn.On().BnClicked(func() { closeModal(wnd) })
	wnd.On().WmCommandAccelMenu(uint16(co.ID_CANCEL), func() { closeModal(wnd) }) // Esc
	wnd.On().WmCommandAccelMenu(uint16(co.ID_OK), func() { play(hot) })           // Enter
	wnd.On().WmMouseMove(func(p ui.WmMouse) {
		if i := at(p.Pos()); i >= 0 && i != hot {
			hot = i
			redraw()
		}
	})
	wnd.On().WmLButtonUp(func(p ui.WmMouse) {
		i := at(p.Pos())
		if i < 0 {
			return
		}
		if p.Pos().X < rowRect(i).Left+int32(ui.DpiX(star)) {
			toggle(i)
		} else {
			play(i)
		}
	})
	wnd.On().WmKeyDown(func(p ui.WmKey) {
		step := 0
		switch p.VirtualKeyCode() {
		case co.VK_UP:
			step = -1
		case co.VK_DOWN:
			step = 1
		case co.VK_SPACE:
			toggle(hot)
			return
		case co.VK_RETURN:
			play(hot)
			return
		}
		for i := hot + step; step != 0 && i >= 0 && i < len(rows); i += step {
			if rows[i].variant != nil {
				hot = i
				redraw()
				return
			}
		}
	})

	normal := uiFont(-messageFont().Height, 400)
	bold := uiFont(-messageFont().Height, 600)
	wnd.On().WmCreate(func(_ ui.WmCreate) int {
		closeBtn.Hwnd().SendMessage(co.WM_SETFONT, win.WPARAM(normal), 1)
		wnd.UiThread(func() { wnd.Hwnd().SetFocus() }) // the keys go to the list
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
		line := uintptr(dtVCenter | dtSingleLine | dtNoPrefix)
		first := true
		for i, r := range rows {
			rc := rowRect(i)
			if r.head != "" {
				selectObject(hdc, bold)
				setTextColor(hdc, colors.textDim)
				drawText(hdc, r.head, win.RECT{Left: rc.Left, Top: rc.Top + int32(ui.DpiY(6)), Right: rc.Right, Bottom: rc.Bottom}, line)
				if first {
					selectObject(hdc, normal)
					drawText(hdc, "Win chance", win.RECT{Left: rc.Left, Top: rc.Top + int32(ui.DpiY(6)), Right: rc.Right, Bottom: rc.Bottom}, line|dtRight)
					first = false
				}
				selectObject(hdc, normal)
				continue
			}
			v := r.variant
			if i == hot {
				fillRect(hdc, &rc, colors.line)
			}
			x := func(px int) int32 { return rc.Left + int32(ui.DpiX(px)) }
			// The star: filled for a favorite.
			drawStar(hdc, x(10), (rc.Top+rc.Bottom)/2, int32(ui.DpiX(8)), a.favorite(v))
			setTextColor(hdc, colors.text)
			name := v.Title
			if v == a.game.Variant {
				name += "   (playing)"
			}
			drawText(hdc, name, win.RECT{Left: x(star), Top: rc.Top, Right: rc.Right, Bottom: rc.Bottom}, line)
			// The win chance, as a bar and a number.
			pct := max(1, int(v.WinRate*100+0.5))
			color := hardColor
			switch {
			case pct >= 40:
				color = easyColor
			case pct >= 10:
				color = mediumColor
			}
			mid := (rc.Top + rc.Bottom) / 2
			left := rc.Right - int32(ui.DpiX(bar+48))
			track := win.RECT{Left: left, Top: mid - int32(ui.DpiY(4)), Right: left + int32(ui.DpiX(bar)), Bottom: mid + int32(ui.DpiY(4))}
			fillRect(hdc, &track, colors.line)
			if i == hot {
				frameRect(hdc, track, colors.textOff, 1)
			}
			fill := track
			fill.Right = fill.Left + max(int32(ui.DpiX(3)), (track.Right-track.Left)*int32(pct)/100)
			fillRect(hdc, &fill, color)
			setTextColor(hdc, colors.textDim)
			drawText(hdc, fmt.Sprintf("%d%%", pct), win.RECT{Left: track.Right, Top: rc.Top, Right: rc.Right - int32(ui.DpiX(4)), Bottom: rc.Bottom}, line|dtRight)
		}
		if len(a.cfg.Favorites) == 0 {
			y := height - pad - 26 - 14 - 20
			setTextColor(hdc, colors.textDim)
			drawText(hdc, "Click a star to make a game a favorite: favorites come first.",
				win.RECT{Left: int32(ui.DpiX(pad)), Top: int32(ui.DpiY(y)), Right: int32(ui.DpiX(width - pad)), Bottom: int32(ui.DpiY(y + 20))}, line)
		}
	})
	wnd.ShowModal()
	deleteObject(normal)
	deleteObject(bold)
	if chosen != nil {
		a.setVariant(chosen)
	}
}

// drawStar draws a star around a point, filled for a favorite and as an
// outline for the others.
func drawStar(hdc uintptr, cx, cy, r int32, filled bool) {
	var pts [10]win.POINT
	for i := range pts {
		rr := float64(r)
		if i%2 == 1 {
			rr *= 0.45
		}
		angle := math.Pi * (float64(i)/5 - 0.5)
		pts[i] = win.POINT{X: cx + int32(math.Round(rr*math.Cos(angle))), Y: cy + int32(math.Round(rr*math.Sin(angle)))}
	}
	color := colors.textOff
	if filled {
		color = starColor
	}
	pen, _, _ := procCreatePen.Call(0, uintptr(max(1, r/6)), uintptr(color)) // PS_SOLID
	brush, _, _ := procGetStockObject.Call(5)                                // NULL_BRUSH
	if filled {
		brush = solidBrush(color)
	}
	oldPen, oldBrush := selectObject(hdc, pen), selectObject(hdc, brush)
	procPolygon.Call(hdc, uintptr(unsafe.Pointer(&pts[0])), uintptr(len(pts)))
	selectObject(hdc, oldPen)
	selectObject(hdc, oldBrush)
	deleteObject(pen)
}
