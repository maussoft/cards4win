//go:build windows

package ui

// The windows of the Game menu that ask or tell something: the number of a
// game to deal, and the statistics.

import (
	"strconv"
	"strings"

	"github.com/maussoft/cards4win/internal/i18n"
	"github.com/maussoft/cards4win/internal/solitaire"
	"github.com/rodrigocfd/windigo/co"
	"github.com/rodrigocfd/windigo/ui"
	"github.com/rodrigocfd/windigo/win"
)

// gameNumber asks for the number of a game and deals it. The same number
// is the same game every time, in every variant its own.
func (a *App) gameNumber() {
	label := i18n.T("&Game number (1 to %d):", solitaire.MaxNumber)
	dealExtra := max(0, measure(i18n.T("Deal"))+24-80) // a wider button for a long word
	width := max(270, measure(label)+28, 200+dealExtra)
	wnd := newModal(a.wnd, ui.OptsModal().Title(i18n.T("Game Number")).Size(ui.Dpi(width, 104)))
	ui.NewStatic(wnd, ui.OptsStatic().Text(label).Position(ui.Dpi(12, 12)).Size(ui.Dpi(width-24, 18)))
	edit := ui.NewEdit(wnd, ui.OptsEdit().Text(strconv.Itoa(a.game.Number)).Position(ui.Dpi(12, 34)).
		Width(ui.DpiX(width-24)).CtrlStyle(co.ES_AUTOHSCROLL|co.ES_NUMBER))
	ok := ui.NewButton(wnd, ui.OptsButton().Text(i18n.T("Deal")).Position(ui.Dpi(width-180-dealExtra, 68)).Width(ui.DpiX(80+dealExtra)).
		CtrlId(uint16(co.ID_OK)).CtrlStyle(co.BS_DEFPUSHBUTTON))
	cancel := ui.NewButton(wnd, ui.OptsButton().Text(i18n.T("Cancel")).Position(ui.Dpi(width-92, 68)).Width(ui.DpiX(80)).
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
			wnd.Hwnd().MessageBox(i18n.T("The games have the numbers 1 to %d.", solitaire.MaxNumber), appName, co.MB_OK|co.MB_ICONINFORMATION)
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
		{i18n.T("Game"), 150}, {i18n.T("Played"), 58}, {i18n.T("Won"), 52}, {i18n.T("Win %"), 56}, {i18n.T("Streak"), 56},
		{i18n.T("Best streak"), 82}, {i18n.T("Best time"), 76}, {i18n.T("Fewest moves"), 96},
	}
	for _, v := range solitaire.Variants {
		columns[0].width = max(columns[0].width, measure(i18n.T(v.Title), true)+12)
	}
	const pad, row, head = 16, 24, 26
	width := 2 * pad
	for i := range columns {
		columns[i].width = max(columns[i].width, measure(columns[i].title)+12)
		width += columns[i].width
	}
	rows := len(solitaire.Variants)
	height := pad + head + rows*row + 14 + 26 + pad
	title := i18n.T("Statistics")
	if a.cfg.Player > 1 {
		title = i18n.T("Statistics of Player %d", a.cfg.Player)
	}
	wnd := newModal(a.wnd, ui.OptsModal().Title(title).Size(ui.Dpi(width, height)))
	buttonY := height - pad - 26
	resetText := i18n.T("&Reset")
	reset := ui.NewButton(wnd, ui.OptsButton().Text(resetText).Position(ui.Dpi(pad, buttonY)).
		Width(ui.DpiX(max(80, measure(strings.Replace(resetText, "&", "", 1))+24))))
	closeBtn := ui.NewButton(wnd, ui.OptsButton().Text(i18n.T("Close")).Position(ui.Dpi(width-pad-80, buttonY)).Width(ui.DpiX(80)).
		CtrlId(uint16(co.ID_OK)).CtrlStyle(co.BS_DEFPUSHBUTTON))
	closeBtn.On().BnClicked(func() { closeModal(wnd) })
	wnd.On().WmCommandAccelMenu(uint16(co.ID_CANCEL), func() { closeModal(wnd) }) // Esc
	reset.On().BnClicked(func() {
		ret, _ := wnd.Hwnd().MessageBox(i18n.T("Set the statistics of all games back to zero?"), appName, co.MB_YESNO|co.MB_ICONQUESTION|co.MB_DEFBUTTON2)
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
			cells := []string{i18n.T(v.Title), strconv.Itoa(r.Played), strconv.Itoa(r.Won), "-", strconv.Itoa(r.Streak),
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
