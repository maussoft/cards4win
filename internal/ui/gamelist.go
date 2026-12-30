//go:build windows

package ui

// Select Game: every game in a list view of Windows, by family and the
// easiest first in a family, with about how many games a good player wins.
// A double click or Enter plays the chosen game.

import (
	"fmt"
	"slices"
	"unsafe"

	"github.com/maussoft/cards4win/internal/i18n"
	"github.com/maussoft/cards4win/internal/solitaire"
	"github.com/rodrigocfd/windigo/co"
	"github.com/rodrigocfd/windigo/ui"
	"github.com/rodrigocfd/windigo/win"
)

// listedGames returns the games in the order of the list: by family, and
// within a family the easiest first.
func listedGames() []*solitaire.Variant {
	var list []*solitaire.Variant
	for _, g := range solitaire.Groups {
		var family []*solitaire.Variant
		for _, v := range solitaire.Variants {
			if v.Group == g {
				family = append(family, v)
			}
		}
		slices.SortStableFunc(family, func(x, y *solitaire.Variant) int {
			switch {
			case x.WinRate > y.WinRate:
				return -1
			case x.WinRate < y.WinRate:
				return 1
			}
			return 0
		})
		list = append(list, family...)
	}
	return list
}

// selectGame shows the list of games, and plays the one that is chosen.
func (a *App) selectGame() {
	const pad, height = 12, 360 // at 96 dpi
	games := listedGames()
	// The columns of the game and its family, wide enough for their names.
	nameW, familyW, chanceW := 400-2*pad-4-20-100-90, 100, max(90, measure(i18n.T("Win chance"))+16)
	for _, v := range games {
		nameW = max(nameW, measure(i18n.T("%s (playing)", i18n.T(v.Title)))+16)
		familyW = max(familyW, measure(i18n.T(v.Group))+16)
	}
	width := 2*pad + 4 + 20 + nameW + familyW + chanceW
	wnd := newModal(a.wnd, ui.OptsModal().Title(i18n.T("Select Game")).Size(ui.Dpi(width, height)))
	list := ui.NewListView(wnd, ui.OptsListView().
		Position(ui.Dpi(pad, pad)).Size(ui.Dpi(width-2*pad, height-3*pad-26)).
		CtrlStyle(co.LVS_REPORT|co.LVS_NOSORTHEADER|co.LVS_SHOWSELALWAYS|co.LVS_SINGLESEL).
		CtrlExStyle(co.LVS_EX_FULLROWSELECT|co.LVS_EX_DOUBLEBUFFER).
		WndExStyle(co.WS_EX_CLIENTEDGE))
	buttonY := height - pad - 26
	play := ui.NewButton(wnd, ui.OptsButton().Text(i18n.T("Play")).Position(ui.Dpi(width-2*pad-160, buttonY)).Width(ui.DpiX(80)).
		CtrlId(uint16(co.ID_OK)).CtrlStyle(co.BS_DEFPUSHBUTTON))
	cancel := ui.NewButton(wnd, ui.OptsButton().Text(i18n.T("Cancel")).Position(ui.Dpi(width-pad-80, buttonY)).Width(ui.DpiX(80)).
		CtrlId(uint16(co.ID_CANCEL)))

	var chosen *solitaire.Variant
	choose := func() {
		if items := list.SelectedItems(); len(items) > 0 {
			chosen = games[items[0].Index()]
			closeModal(wnd)
		}
	}
	play.On().BnClicked(choose)
	cancel.On().BnClicked(func() { closeModal(wnd) })
	wnd.On().WmCommandAccelMenu(uint16(co.ID_CANCEL), func() { closeModal(wnd) }) // Esc
	list.On().LvnItemActivate(func(_ *win.NMITEMACTIVATE) { choose() })           // double click or Enter

	font := uiFont(-messageFont().Height, 400)
	wnd.On().WmCreate(func(_ ui.WmCreate) int {
		for _, c := range wnd.Hwnd().EnumChildWindows() {
			c.SendMessage(co.WM_SETFONT, win.WPARAM(font), 1)
		}
		if darkMode {
			list.Hwnd().SendMessage(co.LVM_SETBKCOLOR, 0, win.LPARAM(colors.field))
			list.Hwnd().SendMessage(co.LVM_SETTEXTBKCOLOR, 0, win.LPARAM(colors.field))
			list.Hwnd().SendMessage(co.LVM_SETTEXTCOLOR, 0, win.LPARAM(colors.text))
		}
		// The border and room for a scroll bar are left over.
		list.AddCol(i18n.T("Game"), ui.DpiX(nameW))
		list.AddCol(i18n.T("Family"), ui.DpiX(familyW))
		list.AddCol(i18n.T("Win chance"), ui.DpiX(chanceW))
		current := 0
		for i, v := range games {
			name := i18n.T(v.Title)
			if v == a.game.Variant {
				name = i18n.T("%s (playing)", name)
				current = i
			}
			list.AddItem(name, i18n.T(v.Group), fmt.Sprintf("%d%%", max(1, int(v.WinRate*100+0.5))))
		}
		// The game on the table is chosen. The message is sent here
		// directly, as the Select and Focus of windigo panicked on its
		// result under Wine.
		lvi := win.LVITEM{State: co.LVIS_SELECTED | co.LVIS_FOCUSED, StateMask: co.LVIS_SELECTED | co.LVIS_FOCUSED}
		list.Hwnd().SendMessage(co.LVM_SETITEMSTATE, win.WPARAM(current), win.LPARAM(unsafe.Pointer(&lvi)))
		list.Hwnd().SendMessage(co.LVM_ENSUREVISIBLE, win.WPARAM(current), 0)
		wnd.UiThread(func() { list.Focus() })
		return 0
	})
	wnd.ShowModal()
	deleteObject(font)
	if chosen != nil {
		a.setVariant(chosen)
	}
}
