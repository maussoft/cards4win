//go:build windows

package ui

// The windows of the Game menu that ask or tell something: the number of a
// game to deal, and the statistics.

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/maussoft/cards4win/internal/solitaire"
	"github.com/rodrigocfd/windigo/co"
	"github.com/rodrigocfd/windigo/ui"
	"github.com/rodrigocfd/windigo/win"
)

// gameNumber asks for the number of a game and deals it. The same number
// is the same game every time, in every variant its own.
func (a *App) gameNumber() {
	wnd := newModal(a.wnd, ui.OptsModal().Title("Game Number").Size(ui.Dpi(270, 104)))
	label := fmt.Sprintf("&Game number (1 to %d):", solitaire.MaxNumber)
	ui.NewStatic(wnd, ui.OptsStatic().Text(label).Position(ui.Dpi(12, 12)).Size(ui.Dpi(246, 18)))
	edit := ui.NewEdit(wnd, ui.OptsEdit().Text(strconv.Itoa(a.game.Number)).Position(ui.Dpi(12, 34)).
		Width(ui.DpiX(246)).CtrlStyle(co.ES_AUTOHSCROLL|co.ES_NUMBER))
	ok := ui.NewButton(wnd, ui.OptsButton().Text("Deal").Position(ui.Dpi(90, 68)).Width(ui.DpiX(80)).
		CtrlId(uint16(co.ID_OK)).CtrlStyle(co.BS_DEFPUSHBUTTON))
	cancel := ui.NewButton(wnd, ui.OptsButton().Text("Cancel").Position(ui.Dpi(178, 68)).Width(ui.DpiX(80)).
		CtrlId(uint16(co.ID_CANCEL)))
	cancel.On().BnClicked(func() { closeModal(wnd) })
	focus := func() {
		edit.Focus()
		edit.SetSelection(0, -1)
	}
	wnd.On().WmCreate(func(_ ui.WmCreate) int {
		wnd.UiThread(focus)
		return 0
	})
	number := 0
	ok.On().BnClicked(func() {
		n, err := strconv.Atoi(strings.TrimSpace(edit.Text()))
		if err != nil || n < 1 || n > solitaire.MaxNumber {
			wnd.Hwnd().MessageBox(fmt.Sprintf("The games have the numbers 1 to %d.", solitaire.MaxNumber), appName, co.MB_OK|co.MB_ICONINFORMATION)
			focus()
			return
		}
		number = n
		closeModal(wnd)
	})
	wnd.ShowModal()
	if number > 0 {
		a.newGame(number)
	}
}

// showStatistics shows what was played of every game, in a table that the
// window paints itself.
func (a *App) showStatistics() {
	columns := []struct {
		title string
		width int // at 96 dpi
	}{
		{"Game", 150}, {"Played", 58}, {"Won", 52}, {"Win %", 56}, {"Streak", 56},
		{"Best streak", 82}, {"Best time", 76}, {"Fewest moves", 96},
	}
	const pad, row, head = 16, 24, 26
	width := 2 * pad
	for _, c := range columns {
		width += c.width
	}
	rows := len(solitaire.Variants)
	height := pad + head + rows*row + 14 + 26 + pad
	title := "Statistics"
	if a.cfg.Player > 1 {
		title += fmt.Sprintf(" of Player %d", a.cfg.Player)
	}
	wnd := newModal(a.wnd, ui.OptsModal().Title(title).Size(ui.Dpi(width, height)))
	buttonY := height - pad - 26
	reset := ui.NewButton(wnd, ui.OptsButton().Text("&Reset").Position(ui.Dpi(pad, buttonY)).Width(ui.DpiX(80)))
	closeBtn := ui.NewButton(wnd, ui.OptsButton().Text("Close").Position(ui.Dpi(width-pad-80, buttonY)).Width(ui.DpiX(80)).
		CtrlId(uint16(co.ID_OK)).CtrlStyle(co.BS_DEFPUSHBUTTON))
	closeBtn.On().BnClicked(func() { closeModal(wnd) })
	wnd.On().WmCommandAccelMenu(uint16(co.ID_CANCEL), func() { closeModal(wnd) }) // Esc
	reset.On().BnClicked(func() {
		ret, _ := wnd.Hwnd().MessageBox("Set the statistics of all games back to zero?", appName, co.MB_YESNO|co.MB_ICONQUESTION|co.MB_DEFBUTTON2)
		if ret != co.ID_YES {
			return
		}
		a.stats.Reset()
		a.saveStats()
		// The game on the table counts again from its next move.
		a.counted = false
		for _, v := range solitaire.Variants {
			if saved, ok := a.cfg.Games[a.cfg.GameKey(v.Name)]; ok {
				saved.Counted = false
				a.cfg.Games[a.cfg.GameKey(v.Name)] = saved
			}
		}
		wnd.Hwnd().InvalidateRect(nil, true)
	})

	normal := uiFont(-messageFont().Height, 400)
	bold := uiFont(-messageFont().Height, 600)
	wnd.On().WmCreate(func(_ ui.WmCreate) int {
		for _, c := range wnd.Hwnd().EnumChildWindows() {
			c.SendMessage(co.WM_SETFONT, win.WPARAM(normal), 1)
		}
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

		// line draws a row of the table, the first cell in a font. All
		// cells but the first are numbers, which stand to the right.
		line := func(y int, first uintptr, cells []string) {
			x := pad
			for i, c := range columns {
				rc := win.RECT{Left: int32(ui.DpiX(x)), Top: int32(ui.DpiY(y)), Right: int32(ui.DpiX(x + c.width)), Bottom: int32(ui.DpiY(y + row))}
				if i == 0 {
					selectObject(hdc, first)
					drawText(hdc, cells[i], rc, dtVCenter)
					selectObject(hdc, normal)
				} else {
					drawText(hdc, cells[i], rc, dtVCenter|dtRight)
				}
				x += c.width
			}
		}
		var titles []string
		for _, c := range columns {
			titles = append(titles, c.title)
		}
		setTextColor(hdc, colors.textDim)
		line(pad, normal, titles)
		rule := win.RECT{Left: int32(ui.DpiX(pad)), Top: int32(ui.DpiY(pad + head - 2)), Right: int32(ui.DpiX(width - pad))}
		rule.Bottom = rule.Top + 1
		fillRect(hdc, &rule, colors.line)

		setTextColor(hdc, colors.text)
		for i, v := range solitaire.Variants {
			r := a.stats.Of(v.Name)
			cells := []string{v.Title, strconv.Itoa(r.Played), strconv.Itoa(r.Won), "-", strconv.Itoa(r.Streak),
				strconv.Itoa(r.BestStreak), "-", "-"}
			if r.Played > 0 {
				cells[3] = strconv.Itoa(r.Percent()) + "%"
			}
			if r.Won > 0 {
				cells[6], cells[7] = clockText(r.BestTime), strconv.Itoa(r.BestMoves)
			}
			// The game that is played now stands out.
			font := normal
			if v == a.game.Variant {
				font = bold
			}
			line(pad+head+i*row, font, cells)
		}
	})
	wnd.ShowModal()
	deleteObject(normal)
	deleteObject(bold)
}
