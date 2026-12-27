//go:build windows

package ui

import (
	"fmt"
	"math/rand/v2"
	"syscall"
	"time"

	"github.com/maussoft/cards4win/internal/art"
	"github.com/maussoft/cards4win/internal/config"
	"github.com/maussoft/cards4win/internal/solitaire"
	"github.com/maussoft/cards4win/internal/stats"
	"github.com/rodrigocfd/windigo/co"
	"github.com/rodrigocfd/windigo/ui"
	"github.com/rodrigocfd/windigo/win"
)

const (
	appName = "cards4win"
	repoURL = "https://github.com/maussoft/cards4win"
	author  = "Maussoft B.V."
	iconId  = 1 // RT_GROUP_ICON "#1" in winres/winres.json
)

// Menu and accelerator commands.
const (
	cmdNew uint16 = 0x9000 + iota
	cmdRestart
	cmdSelect
	cmdUndo
	cmdStatistics
	cmdExit
	cmdAutoMoves
	cmdAnimate
	cmdHelp
	cmdUpdate
	cmdAbout
	cmdBack // and the ones after it, one for each of art.Backs
)

// cmdVariant and the ones after it are one for each of solitaire.Variants.
const cmdVariant = cmdBack + 8

// The timers of the window.
const (
	timerMove  = iota + 1 // moves the cards that are on their way
	timerClock            // shows the time of the game
	timerSheet            // draws the cards again when the window has a new size
	timerNote             // takes the remark in the status line away
)

// App is the main window with its game.
type App struct {
	wnd     *ui.Main
	menu    win.HMENU
	cfg     *config.Settings
	cfgDir  string
	demo    bool // a made-up game, and nothing is kept
	stats   stats.Stats
	version string

	game    *solitaire.Game
	counted bool // the game is in the statistics as a game played
	// The time of the game: what was played before, and since when the
	// clock runs now. The clock stands still when since is zero.
	elapsed time.Duration
	since   time.Time
	active  bool // the window is the one that is worked in

	board // the table with the cards
}

// Options are the arguments of the program.
type Options struct {
	Demo bool // open with a game that is under way, and keep no settings
}

// Run shows the main window and returns the exit code.
func Run(version string, opts Options) int {
	a := &App{version: version, demo: opts.Demo}
	a.epoch = time.Now()
	if a.demo {
		a.cfg, a.stats = demoSettings(), stats.Stats{}
	} else {
		a.cfgDir, _ = config.Dir()
		a.cfg = config.Load(a.cfgDir)
		a.stats = stats.Load(a.cfgDir)
	}
	initTheme()

	a.menu = buildMenu()
	show := showCommand()
	if a.cfg.Maximized && show == co.SW_SHOWNORMAL {
		show = co.SW_SHOWMAXIMIZED
	}
	a.wnd = ui.NewMain(ui.OptsMain().
		Title(appName).
		ClassIconId(iconId).
		ClassBrush(win.HBRUSH(0)).
		Menu(a.menu).
		AccelTable(accelerators()).
		Size(int(dpi(1040)), int(dpi(760))).
		Center(true).
		CmdShow(show).
		ProcessDlgMsgs(false). // Space and Enter are keys of the game
		Style(co.WS_OVERLAPPEDWINDOW | co.WS_CLIPCHILDREN))
	a.newTable()
	a.events()
	return a.wnd.RunAsMain()
}

func buildMenu() win.HMENU {
	bar, _ := win.CreateMenu()
	popup := func(title string, items ...any) win.HMENU {
		m, _ := win.CreatePopupMenu()
		for i := 0; i < len(items); i++ {
			switch v := items[i].(type) {
			case nil:
				appendMenu(m, mfSeparator, 0, "")
			case uint16:
				i++
				appendMenu(m, mfString, uintptr(v), items[i].(string))
			case win.HMENU:
				i++
				appendMenu(m, mfPopup, uintptr(v), items[i].(string))
			}
		}
		if title != "" {
			appendMenu(bar, mfPopup, uintptr(m), title)
		}
		return m
	}
	game := []any{
		cmdNew, "&New Game\tF2",
		cmdRestart, "&Restart Game\tCtrl+R",
		cmdSelect, "&Select Game...\tF3",
		nil,
		cmdUndo, "&Undo\tCtrl+Z",
		nil,
	}
	for i, v := range solitaire.Variants {
		game = append(game, cmdVariant+uint16(i), fmt.Sprintf("%s\tCtrl+%d", v.Title, i+1))
	}
	game = append(game, nil, cmdStatistics, "S&tatistics...\tF4", nil, cmdExit, "E&xit")
	popup("&Game", game...)

	var backs []any
	for i, name := range art.Backs {
		backs = append(backs, cmdBack+uint16(i), "&"+string(name[0]-'a'+'A')+name[1:])
	}
	popup("&Options",
		cmdAutoMoves, "&Automatic Moves",
		cmdAnimate, "A&nimations",
		nil,
		popup("", backs...), "Card &Back")
	popup("&Help",
		cmdHelp, "View &Help\tF1",
		cmdUpdate, "Check for &Updates...",
		nil,
		cmdAbout, "&About "+appName)
	return bar
}

// accelerators are the keys of the menus. The space bar, which deals, is in
// onKeyDown: as an accelerator it would be taken from the dialogs.
func accelerators() win.HACCEL {
	const ctrl = co.ACCELF_VIRTKEY | co.ACCELF_CONTROL
	keys := []win.ACCEL{
		{FVirt: co.ACCELF_VIRTKEY, Key: co.VK_F2, Cmd: cmdNew},
		{FVirt: ctrl, Key: co.VK('N'), Cmd: cmdNew},
		{FVirt: ctrl, Key: co.VK('R'), Cmd: cmdRestart},
		{FVirt: co.ACCELF_VIRTKEY, Key: co.VK_F3, Cmd: cmdSelect},
		{FVirt: ctrl, Key: co.VK('Z'), Cmd: cmdUndo},
		{FVirt: co.ACCELF_VIRTKEY, Key: co.VK_F4, Cmd: cmdStatistics},
		{FVirt: co.ACCELF_VIRTKEY, Key: co.VK_F1, Cmd: cmdHelp},
	}
	for i := range solitaire.Variants {
		keys = append(keys, win.ACCEL{FVirt: ctrl, Key: co.VK('1' + i), Cmd: cmdVariant + uint16(i)})
	}
	h, _ := win.CreateAcceleratorTable(keys...)
	return h
}

func (a *App) events() {
	on := a.wnd.On()
	on.WmCreate(func(_ ui.WmCreate) int {
		a.restoreWindow()
		a.statusFont = uiFont(dpi(13), 400)
		a.applyTheme()
		a.open(a.variant())
		return 0
	})
	on.WmDestroy(func() {
		a.cv.free()
		a.pic.free()
		deleteObject(a.statusFont)
	})
	on.WmSize(func(p ui.WmSize) {
		if p.Request() != co.SIZE_REQ_MINIMIZED {
			a.resized()
		}
	})
	on.WmEraseBkgnd(func(p ui.WmEraseBkgnd) int {
		// All that shows of the window itself is the line under the menu bar.
		if rc, err := a.wnd.Hwnd().GetClientRect(); err == nil {
			fillRect(uintptr(p.Hdc()), &rc, colors.line)
		}
		return 1
	})
	on.WmActivate(func(p ui.WmActivate) {
		a.active = p.Event() != co.WA_INACTIVE && !p.IsMinimized()
		if a.active {
			a.focus()
		}
		a.runClock()
	})
	on.WmClose(func() {
		a.saveSettings()
		a.wnd.Hwnd().DestroyWindow()
	})
	on.Wm(co.WM_QUERYENDSESSION, func(_ ui.Wm) uintptr {
		a.saveSettings()
		return 1
	})
	on.WmInitMenuPopup(func(_ ui.WmInitMenuPopup) { a.updateMenu() })
	on.WmGetMinMaxInfo(func(p ui.WmGetMinMaxInfo) {
		p.Info().PtMinTrackSize = win.POINT{X: dpi(480), Y: dpi(400)}
	})
	for _, msg := range []co.WM{wmSettingChange, co.WM_SYSCOLORCHANGE, co.WM_THEMECHANGED} {
		on.Wm(msg, func(p ui.Wm) uintptr {
			if loadTheme() || p.Msg != wmSettingChange {
				a.applyTheme()
			}
			return a.wnd.Hwnd().DefWindowProc(p.Msg, p.WParam, p.LParam)
		})
	}
	a.menuBarEvents()

	commands := map[uint16]func(){
		cmdNew:        func() { a.newGame(0) },
		cmdRestart:    a.restart,
		cmdSelect:     a.selectGame,
		cmdUndo:       a.undo,
		cmdStatistics: a.showStatistics,
		cmdExit:       func() { a.wnd.Hwnd().PostMessage(co.WM_CLOSE, 0, 0) },
		cmdAutoMoves: func() {
			a.cfg.AutoMoves = !a.cfg.AutoMoves
			a.autoMoves(0)
		},
		cmdAnimate: func() { a.cfg.Animate = !a.cfg.Animate },
		cmdHelp:    func() { shellOpen(a.wnd.Hwnd(), repoURL+"#readme") },
		cmdUpdate:  a.checkForUpdates,
		cmdAbout:   func() { showAbout(a) },
	}
	for i, name := range art.Backs {
		commands[cmdBack+uint16(i)] = func() {
			a.cfg.Back = name
			a.wantSheet()
		}
	}
	for i, v := range solitaire.Variants {
		commands[cmdVariant+uint16(i)] = func() { a.setVariant(v) }
	}
	for id, fn := range commands {
		on.WmCommandAccelMenu(id, func() {
			a.endParty()
			fn()
		})
	}
}

func (a *App) updateMenu() {
	m := a.menu
	for i, v := range solitaire.Variants {
		id := cmdVariant + uint16(i)
		m.CheckMenuItemByCmd(false, id)
		if v == a.game.Variant {
			chooseItem(m, cmdVariant, cmdVariant+uint16(len(solitaire.Variants)-1), id)
		}
	}
	for i, name := range art.Backs {
		if name == a.cfg.Back {
			chooseItem(m, cmdBack, cmdBack+uint16(len(art.Backs)-1), cmdBack+uint16(i))
		}
	}
	m.CheckMenuItemByCmd(a.cfg.AutoMoves, cmdAutoMoves)
	m.CheckMenuItemByCmd(a.cfg.Animate, cmdAnimate)
	enableItems(m, a.canUndo(), cmdUndo)
	enableItems(m, len(a.game.Moves) > 0, cmdRestart)
}

// ---- the window ----

// menuLine is the height of the line between the menu bar and the table in
// dark mode, at the top of the client area: the table starts under it. In
// light mode Windows draws a line under the menu bar.
func (a *App) menuLine() int32 {
	if ownBar {
		return 1
	}
	return 0
}

// restoreWindow puts the window, which is still hidden, where it was.
func (a *App) restoreWindow() {
	h := a.wnd.Hwnd()
	wp, err := h.GetWindowPlacement()
	if err != nil || !a.cfg.Placed || a.cfg.Width < 100 || a.cfg.Height < 100 {
		return
	}
	wp.RcNormalPosition = win.RECT{Left: int32(a.cfg.X), Top: int32(a.cfg.Y),
		Right: int32(a.cfg.X + a.cfg.Width), Bottom: int32(a.cfg.Y + a.cfg.Height)}
	wp.ShowCmd = co.SW_HIDE
	wp.SetLength()
	h.SetWindowPlacement(&wp) // moves it back on screen when needed
}

// showCommand tells how the window appears: as a shortcut asks for.
func showCommand() co.SW {
	var si syscall.StartupInfo
	if syscall.GetStartupInfo(&si) == nil && si.Flags&1 != 0 { // STARTF_USESHOWWINDOW
		switch co.SW(si.ShowWindow) {
		case co.SW_SHOWMINIMIZED, co.SW_SHOWMAXIMIZED, co.SW_MINIMIZE, co.SW_SHOWMINNOACTIVE:
			return co.SW(si.ShowWindow)
		}
	}
	return co.SW_SHOWNORMAL
}

func (a *App) saveSettings() {
	if a.demo {
		return
	}
	h := a.wnd.Hwnd()
	if wp, err := h.GetWindowPlacement(); err == nil {
		rc := wp.RcNormalPosition
		a.cfg.X, a.cfg.Y, a.cfg.Width, a.cfg.Height = int(rc.Left), int(rc.Top), int(rc.Right-rc.Left), int(rc.Bottom-rc.Top)
		a.cfg.Placed, a.cfg.Maximized = true, h.IsZoomed()
	}
	a.keep()
	a.cfg.Save(a.cfgDir)
}

func (a *App) saveStats() {
	if !a.demo {
		a.stats.Save(a.cfgDir)
	}
}

// ---- the game ----

// variant is the game of the settings.
func (a *App) variant() *solitaire.Variant {
	if v := solitaire.Find(a.cfg.Variant); v != nil {
		return v
	}
	return solitaire.Variants[0]
}

func randomNumber() int { return 1 + rand.IntN(solitaire.MaxNumber) }

// open shows the game of a variant that was left, or deals a new one.
func (a *App) open(v *solitaire.Variant) {
	a.cfg.Variant = v.Name
	if saved, ok := a.cfg.Games[v.Name]; ok {
		if g, err := solitaire.Parse(saved.Game); err == nil && g.Variant == v && !g.Won {
			a.show(g, time.Duration(saved.Seconds)*time.Second, saved.Counted, false)
			return
		}
	}
	a.show(solitaire.New(v, randomNumber()), 0, false, true)
}

// show puts a game on the table. With deal the cards are dealt, which a
// game that was left is not.
func (a *App) show(g *solitaire.Game, elapsed time.Duration, counted, deal bool) {
	a.endParty()
	a.dropDrag()
	a.stopClock()
	a.game, a.elapsed, a.counted = g, elapsed, counted
	a.wnd.Hwnd().SetWindowText(g.Variant.Title + " - " + appName)
	a.setNote("")
	a.setCards(deal)
	a.runClock()
}

// keep remembers the game for the next time that its variant is played.
func (a *App) keep() {
	a.cfg.Games[a.game.Variant.Name] = config.Saved{Game: a.game.String(), Seconds: a.seconds(), Counted: a.counted}
}

// giveUp ends the game. A game that was started and not won is lost.
func (a *App) giveUp() {
	if a.counted && !a.game.Won {
		a.stats.Lose(a.game.Variant.Name)
		a.saveStats()
	}
}

// newGame deals a game: the one of a number, or with 0 any game.
func (a *App) newGame(number int) {
	a.giveUp()
	if number == 0 {
		number = randomNumber()
	}
	a.show(solitaire.New(a.game.Variant, number), 0, false, true)
}

// restart deals the same game again. It stays the same game in the
// statistics, unless it was won: then it is a new one.
func (a *App) restart() {
	if len(a.game.Moves) == 0 {
		return
	}
	a.show(solitaire.New(a.game.Variant, a.game.Number), 0, a.counted && !a.game.Won, true)
}

// setVariant changes to another game. The game that is left is kept, to
// go on with later.
func (a *App) setVariant(v *solitaire.Variant) {
	if v == a.game.Variant {
		return
	}
	a.keep()
	a.open(v)
}

func (a *App) canUndo() bool { return !a.game.Won && a.game.Count() > 0 }

func (a *App) undo() {
	if !a.canUndo() {
		beep()
		return
	}
	a.dropDrag()
	a.game = a.game.Undo()
	a.setNote("")
	a.arrange(true, 0)
	a.runClock()
}

// play makes a move of the player, and the moves that the game makes by
// itself after it. It reports whether the move was made.
func (a *App) play(m solitaire.Move) bool {
	if !a.game.Do(m) {
		return false
	}
	a.setNote("")
	if !a.counted {
		a.counted = true
		a.stats.Start(a.game.Variant.Name)
		a.saveStats()
	}
	a.arrange(true, 0)
	a.autoMoves(autoStep)
	a.runClock()
	a.checkWon()
	return true
}

// autoMoves makes the moves that are never a mistake, one after the other.
// The first one starts after a delay in milliseconds.
func (a *App) autoMoves(delay float64) {
	for a.cfg.AutoMoves {
		m, ok := a.game.Auto()
		if !ok || !a.game.Do(m) {
			break
		}
		a.arrange(true, delay)
		delay += autoStep
	}
	a.checkWon()
	a.redrawStatus()
}

// checkWon counts a game that was just won, and has it celebrated when the
// cards have come to rest.
func (a *App) checkWon() {
	if !a.game.Won || a.celebrated {
		return
	}
	a.celebrated = true
	a.stopClock()
	a.stats.Win(a.game.Variant.Name, a.seconds(), a.game.Count())
	a.saveStats()
	a.partyDue = true
	a.startMoving()
}

// congratulate tells that the game is won, and asks for the next one.
func (a *App) congratulate() {
	r := a.stats.Of(a.game.Variant.Name)
	text := fmt.Sprintf("You won game %d of %s in %s, with %d moves.\n\nGames won: %d of %d (%d%%)\nWon in a row: %d\n\nDeal a new game?",
		a.game.Number, a.game.Variant.Title, clockText(a.seconds()), a.game.Count(), r.Won, r.Played, r.Percent(), r.Streak)
	if ret, _ := a.wnd.Hwnd().MessageBox(text, appName, co.MB_YESNO|co.MB_ICONINFORMATION); ret == co.ID_YES {
		a.newGame(0)
	}
}

// ---- the clock ----

// seconds is how long the game was played.
func (a *App) seconds() int {
	d := a.elapsed
	if !a.since.IsZero() {
		d += time.Since(a.since)
	}
	return int(d / time.Second)
}

// runClock starts or stops the clock. It runs from the first move until
// the game is won, while the window is the one that is worked in.
func (a *App) runClock() {
	run := a.game != nil && a.game.Count() > 0 && !a.game.Won && a.active
	switch {
	case run && a.since.IsZero():
		a.since = time.Now()
		a.wnd.Hwnd().SetTimer(timerClock, 1000)
	case !run:
		a.stopClock()
	}
	a.redrawStatus()
}

func (a *App) stopClock() {
	if !a.since.IsZero() {
		a.elapsed += time.Since(a.since)
		a.since = time.Time{}
		a.wnd.Hwnd().KillTimer(timerClock)
	}
}

// clockText writes seconds as minutes and seconds, like 3:07.
func clockText(seconds int) string {
	if seconds >= 3600 {
		return fmt.Sprintf("%d:%02d:%02d", seconds/3600, seconds/60%60, seconds%60)
	}
	return fmt.Sprintf("%d:%02d", seconds/60, seconds%60)
}
