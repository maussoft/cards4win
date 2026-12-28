//go:build windows

package ui

// Solitaire of the Day: a game for every day, the same for everybody, in a
// calendar that shows which days were played and won. The calendar is
// painted by the window itself.

import (
	"fmt"
	"time"

	"github.com/maussoft/cards4win/internal/solitaire"
	"github.com/rodrigocfd/windigo/co"
	"github.com/rodrigocfd/windigo/ui"
	"github.com/rodrigocfd/windigo/win"
)

const dayFormat = "2006-01-02"

// The colours of the calendar, the same in both modes.
var (
	wonColor    = rgb(46, 160, 67)
	playedColor = rgb(230, 160, 0)
)

// showDaily shows the calendar, and deals the game of the day that is
// chosen.
func (a *App) showDaily() {
	const pad, cell, row, top = 16, 40, 30, 74 // at 96 dpi
	width := 2*pad + 7*cell
	height := top + 6*row + 132
	wnd := newModal(a.wnd, ui.OptsModal().Title("Solitaire of the Day").Size(ui.Dpi(width, height)))

	today := time.Now()
	month := time.Date(today.Year(), today.Month(), 1, 0, 0, 0, 0, time.Local)
	selected := today.Format(dayFormat)

	prev := ui.NewButton(wnd, ui.OptsButton().Text("<").Position(ui.Dpi(pad, 12)).Width(ui.DpiX(32)))
	next := ui.NewButton(wnd, ui.OptsButton().Text(">").Position(ui.Dpi(width-pad-32, 12)).Width(ui.DpiX(32)))
	buttonY := height - pad - 26
	play := ui.NewButton(wnd, ui.OptsButton().Text("&Play").Position(ui.Dpi(width-pad-3*80-16, buttonY)).Width(ui.DpiX(80)).
		CtrlId(uint16(co.ID_OK)).CtrlStyle(co.BS_DEFPUSHBUTTON))
	todayBtn := ui.NewButton(wnd, ui.OptsButton().Text("&Today").Position(ui.Dpi(width-pad-2*80-8, buttonY)).Width(ui.DpiX(80)))
	closeBtn := ui.NewButton(wnd, ui.OptsButton().Text("Close").Position(ui.Dpi(width-pad-80, buttonY)).Width(ui.DpiX(80)).
		CtrlId(uint16(co.ID_CANCEL)))

	// first is the day in the left top cell: the Monday on or before the
	// first of the month.
	first := func() time.Time { return month.AddDate(0, 0, -((int(month.Weekday()) + 6) % 7)) }
	cellRect := func(i int) win.RECT {
		x, y := pad+i%7*cell, top+i/7*row
		return win.RECT{Left: int32(ui.DpiX(x)), Top: int32(ui.DpiY(y)), Right: int32(ui.DpiX(x + cell)), Bottom: int32(ui.DpiY(y + row))}
	}
	redraw := func() {
		wnd.Hwnd().InvalidateRect(nil, true)
		play.Hwnd().EnableWindow(selected <= today.Format(dayFormat))
	}
	prev.On().BnClicked(func() { month = month.AddDate(0, -1, 0); redraw() })
	next.On().BnClicked(func() { month = month.AddDate(0, 1, 0); redraw() })
	todayBtn.On().BnClicked(func() {
		month = time.Date(today.Year(), today.Month(), 1, 0, 0, 0, 0, time.Local)
		selected = today.Format(dayFormat)
		redraw()
	})
	closeBtn.On().BnClicked(func() { closeModal(wnd) })
	wnd.On().WmCommandAccelMenu(uint16(co.ID_CANCEL), func() { closeModal(wnd) }) // Esc
	chosen := ""
	play.On().BnClicked(func() {
		if selected <= today.Format(dayFormat) {
			chosen = selected
			closeModal(wnd)
		}
	})
	pick := func(p ui.WmMouse) bool {
		for i := range 42 {
			if inRect(cellRect(i), p.Pos()) {
				day := first().AddDate(0, 0, i)
				if day.Month() == month.Month() {
					selected = day.Format(dayFormat)
					redraw()
					return true
				}
			}
		}
		return false
	}
	wnd.On().WmLButtonDown(func(p ui.WmMouse) { pick(p) })
	wnd.On().WmLButtonDblClk(func(p ui.WmMouse) {
		if pick(p) && selected <= today.Format(dayFormat) {
			chosen = selected
			closeModal(wnd)
		}
	})

	normal := uiFont(-messageFont().Height, 400)
	bold := uiFont(-messageFont().Height, 600)
	wnd.On().WmCreate(func(_ ui.WmCreate) int {
		for _, c := range wnd.Hwnd().EnumChildWindows() {
			c.SendMessage(co.WM_SETFONT, win.WPARAM(normal), 1)
		}
		wnd.UiThread(func() { play.Focus() })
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
		old := selectObject(hdc, bold)
		defer selectObject(hdc, old)
		center := uintptr(dtCenter | dtVCenter | dtSingleLine)
		px := func(x, y, w, h int) win.RECT {
			return win.RECT{Left: int32(ui.DpiX(x)), Top: int32(ui.DpiY(y)), Right: int32(ui.DpiX(x + w)), Bottom: int32(ui.DpiY(y + h))}
		}

		setTextColor(hdc, colors.text)
		drawText(hdc, month.Format("January 2006"), px(pad+40, 12, width-2*pad-80, 26), center)
		selectObject(hdc, normal)
		setTextColor(hdc, colors.textDim)
		for i, name := range []string{"Mo", "Tu", "We", "Th", "Fr", "Sa", "Su"} {
			drawText(hdc, name, px(pad+i*cell, 48, cell, 22), center)
		}
		for i := range 42 {
			day := first().AddDate(0, 0, i)
			if day.Month() != month.Month() {
				continue
			}
			date := day.Format(dayFormat)
			rc := cellRect(i)
			inner := win.RECT{Left: rc.Left + 3, Top: rc.Top + 2, Right: rc.Right - 3, Bottom: rc.Bottom - 2}
			switch a.cfg.Daily[a.cfg.DailyKey(date)] {
			case "won":
				fillRect(hdc, &inner, wonColor)
			case "played":
				fillRect(hdc, &inner, playedColor)
			}
			if date == selected {
				frameRect(hdc, inner, colors.link, 2)
			} else if date == today.Format(dayFormat) {
				frameRect(hdc, inner, colors.textDim, 1)
			}
			setTextColor(hdc, colors.text)
			if date > today.Format(dayFormat) {
				setTextColor(hdc, colors.textOff)
			}
			drawText(hdc, fmt.Sprint(day.Day()), rc, center)
		}

		// The legend, and the game of the day that is chosen.
		y := top + 6*row + 6
		legend := func(x int, color uint32, text string) {
			box := px(x, y+4, 12, 12)
			fillRect(hdc, &box, color)
			setTextColor(hdc, colors.textDim)
			drawText(hdc, text, px(x+18, y, 120, 20), dtVCenter|dtSingleLine)
		}
		legend(pad, wonColor, "Won")
		legend(pad+70, playedColor, "Played, not won yet")
		day, _ := time.ParseInLocation(dayFormat, selected, time.Local)
		v, number := solitaire.Daily(selected)
		title := "?"
		if v != nil {
			title = v.Title
		}
		setTextColor(hdc, colors.text)
		drawText(hdc, day.Format("Monday 2 January 2006"), px(pad, y+26, width-2*pad, 20), dtVCenter|dtSingleLine)
		result := map[string]string{"won": "won", "played": "played, not won yet"}[a.cfg.Daily[a.cfg.DailyKey(selected)]]
		if result == "" {
			result = "not played yet"
		}
		setTextColor(hdc, colors.textDim)
		drawText(hdc, fmt.Sprintf("%s, game %d: %s", title, number, result), px(pad, y+46, width-2*pad, 20), dtVCenter|dtSingleLine)
	})
	wnd.ShowModal()
	deleteObject(normal)
	deleteObject(bold)
	if chosen != "" {
		a.playDaily(chosen)
	}
}

// playDaily deals the Solitaire of the Day of a day. The game that is
// left is kept, unless it is of the same game: then it is given up.
func (a *App) playDaily(day string) {
	v, number := solitaire.Daily(day)
	if v == nil {
		return
	}
	if v == a.game.Variant {
		a.giveUp()
	} else {
		a.keep()
	}
	a.cfg.Variant = v.Name
	a.show(a.deal(v, number), 0, false, true)
	a.daily = day
	a.redrawStatus()
}

// frameRect draws the edge of a rectangle, width pixels wide inside it.
func frameRect(hdc uintptr, rc win.RECT, color uint32, width int32) {
	for _, side := range []win.RECT{
		{Left: rc.Left, Top: rc.Top, Right: rc.Right, Bottom: rc.Top + width},
		{Left: rc.Left, Top: rc.Bottom - width, Right: rc.Right, Bottom: rc.Bottom},
		{Left: rc.Left, Top: rc.Top, Right: rc.Left + width, Bottom: rc.Bottom},
		{Left: rc.Right - width, Top: rc.Top, Right: rc.Right, Bottom: rc.Bottom},
	} {
		fillRect(hdc, &side, color)
	}
}
