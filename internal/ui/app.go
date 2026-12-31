//go:build windows

package ui

import (
	"fmt"
	"math/rand/v2"
	"syscall"
	"time"

	"github.com/maussoft/cards4win/internal/art"
	"github.com/maussoft/cards4win/internal/config"
	"github.com/maussoft/cards4win/internal/i18n"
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
	cmdNumber
	cmdDaily
	cmdUndo
	cmdRedo
	cmdHint
	cmdDemo
	cmdPause
	cmdStatistics
	cmdExit
	cmdAutoOff
	cmdAutoSafe
	cmdAutoAll
	cmdAutoToggle
	cmdTurn
	cmdAnimate
	cmdParty
	cmdSound
	cmdStatusBar
	cmdConfirm
	cmdFullScreen
	cmdRules
	cmdKeys
	cmdHelp
	cmdUpdate
	cmdAbout
	cmdBack // and the ones after it, one for each of art.Backs
)

// cmdPlayer and the ones after it are one for each player.
const cmdPlayer = cmdBack + 8

// cmdLanguage is the language of Windows, and the ones after it are one
// for each of i18n.Languages.
const cmdLanguage = cmdPlayer + 8

// The timers of the window.
const (
	timerMove  = iota + 1 // moves the cards that are on their way
	timerClock            // shows the time of the game
	timerSheet            // draws the cards again when the window has a new size
	timerNote             // takes the remark in the status line away
	timerDemo             // makes the next move of the demo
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
	counted bool   // the game is in the statistics as a game played
	daily   string // the day of the Game of the Day that this game is, or ""
	// The moves that undo took back, the last last: redo makes them again.
	// Each is a move of the player with the moves that the game made after it.
	redo [][]solitaire.Move
	// The time of the game: what was played before, and since when the
	// clock runs now. The clock stands still when since is zero.
	elapsed time.Duration
	since   time.Time
	active  bool // the window is the one that is worked in

	board // the table with the cards
	extras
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
		a.stats = stats.LoadPlayer(a.cfgDir, a.cfg.Player)
	}
	initTheme()
	i18n.Use(a.cfg.Language)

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
	t := i18n.T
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
	ctrl := t("Ctrl")
	game := []any{
		cmdNew, t("&New Game") + "\tF2",
		cmdRestart, t("&Restart Game") + "\t" + ctrl + "+R",
		cmdSelect, t("&Select Game...") + "\tF3",
		cmdNumber, t("Game Nu&mber..."),
		cmdDaily, t("Game of the &Day..."),
		nil,
		cmdUndo, t("&Undo") + "\t" + ctrl + "+Z",
		cmdRedo, t("Red&o") + "\t" + ctrl + "+Y",
		cmdHint, t("&Hint") + "\tH",
		cmdDemo, t("D&emo"),
		cmdPause, t("&Pause") + "\tP",
		nil,
		cmdStatistics, t("S&tatistics...") + "\tF4",
		nil,
		cmdExit, t("E&xit"),
	}
	popup(t("&Game"), game...)

	backNames := map[string]string{"blue": t("&Blue"), "red": t("&Red")}
	var backs []any
	for i, name := range art.Backs {
		backs = append(backs, cmdBack+uint16(i), backNames[name])
	}
	var players []any
	for i := range config.Players {
		players = append(players, cmdPlayer+uint16(i), t("Player &%d", i+1))
	}
	// The languages by their own names, which are not translated.
	languages := []any{cmdLanguage, t("&Windows Language"), nil}
	for i, l := range i18n.Languages {
		languages = append(languages, cmdLanguage+1+uint16(i), "&"+l.Name)
	}
	popup(t("&Options"),
		cmdAutoOff, t("&No Automatic Moves"),
		cmdAutoSafe, t("Automatic Moves When &Safe")+"\tF7",
		cmdAutoAll, t("&Always Automatic Moves"),
		nil,
		cmdTurn, t("&Turn Cards Automatically"),
		cmdAnimate, t("&Card Animations"),
		cmdParty, t("&Winning Animation"),
		cmdSound, t("S&ounds"),
		cmdStatusBar, t("Show Status &Bar"),
		cmdConfirm, t("Ask Before &Restart and Exit"),
		nil,
		popup("", backs...), t("Card Bac&k"),
		popup("", players...), t("&Player"),
		popup("", languages...), t("&Language"),
		nil,
		cmdFullScreen, t("&Full Screen")+"\tF11")
	popup(t("&Help"),
		cmdRules, t("&Rules..."),
		cmdKeys, t("&Keys...")+"\tF1",
		cmdHelp, t("View &Help Online"),
		nil,
		cmdUpdate, t("Check for &Updates..."),
		nil,
		cmdAbout, t("&About %s", appName))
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
		{FVirt: ctrl, Key: co.VK('Y'), Cmd: cmdRedo},
		{FVirt: co.ACCELF_VIRTKEY, Key: co.VK_F4, Cmd: cmdStatistics},
		{FVirt: co.ACCELF_VIRTKEY, Key: co.VK_F7, Cmd: cmdAutoToggle},
		{FVirt: co.ACCELF_VIRTKEY, Key: co.VK_F11, Cmd: cmdFullScreen},
		{FVirt: co.ACCELF_VIRTKEY, Key: co.VK_F1, Cmd: cmdKeys},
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
		if a.underWay() && !a.ask(i18n.T("Stop playing? The game is kept, to go on with the next time."), i18n.T("Exit")) {
			return
		}
		a.stopDemo("")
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
		cmdNumber:     a.gameNumber,
		cmdDaily:      a.showDaily,
		cmdUndo:       a.undo,
		cmdRedo:       a.redoMove,
		cmdHint:       a.showHint,
		cmdDemo:       a.toggleDemo,
		cmdPause:      a.togglePause,
		cmdStatistics: a.showStatistics,
		cmdExit:       func() { a.wnd.Hwnd().PostMessage(co.WM_CLOSE, 0, 0) },
		cmdAutoOff:    func() { a.setAuto(false, a.cfg.AutoAlways) },
		cmdAutoSafe:   func() { a.setAuto(true, false) },
		cmdAutoAll:    func() { a.setAuto(true, true) },
		cmdAutoToggle: func() {
			a.setAuto(!a.cfg.AutoMoves, a.cfg.AutoAlways)
			a.setNote(map[bool]string{true: i18n.T("Automatic moves are on"), false: i18n.T("Automatic moves are off")}[a.cfg.AutoMoves])
		},
		cmdTurn: func() {
			a.cfg.TurnByHand = !a.cfg.TurnByHand
			a.setNote(i18n.T("This counts from the next game"))
		},
		cmdAnimate:    func() { a.cfg.Animate = !a.cfg.Animate },
		cmdParty:      func() { a.cfg.Party = !a.cfg.Party },
		cmdSound:      func() { a.cfg.Sound = !a.cfg.Sound },
		cmdStatusBar:  a.toggleStatusBar,
		cmdConfirm:    func() { a.cfg.Confirm = !a.cfg.Confirm },
		cmdFullScreen: a.toggleFullScreen,
		cmdRules:      a.showRules,
		cmdKeys:       a.showKeys,
		cmdHelp:       func() { shellOpen(a.wnd.Hwnd(), repoURL+"#readme") },
		cmdUpdate:     a.checkForUpdates,
		cmdAbout:      func() { showAbout(a) },
	}
	for i := range config.Players {
		commands[cmdPlayer+uint16(i)] = func() { a.setPlayer(i + 1) }
	}
	for i := range len(i18n.Languages) + 1 {
		commands[cmdLanguage+uint16(i)] = func() {
			if i == 0 {
				a.setLanguage("")
			} else {
				a.setLanguage(i18n.Languages[i-1].Code)
			}
		}
	}
	for i, name := range art.Backs {
		commands[cmdBack+uint16(i)] = func() {
			a.cfg.Back = name
			a.wantSheet()
		}
	}
	for id, fn := range commands {
		on.WmCommandAccelMenu(id, func() {
			a.endParty()
			if id != cmdDemo {
				a.stopDemo("")
			}
			if a.paused && id != cmdPause {
				a.togglePause()
			}
			fn()
		})
	}
}

func (a *App) updateMenu() {
	m := a.menu
	chooseItem(m, cmdPlayer, cmdPlayer+config.Players-1, cmdPlayer+uint16(a.cfg.Player-1))
	language := cmdLanguage
	for i, l := range i18n.Languages {
		if l.Code == a.cfg.Language {
			language = cmdLanguage + 1 + uint16(i)
		}
	}
	chooseItem(m, cmdLanguage, cmdLanguage+uint16(len(i18n.Languages)), language)
	auto := cmdAutoOff
	if a.cfg.AutoMoves {
		auto = map[bool]uint16{false: cmdAutoSafe, true: cmdAutoAll}[a.cfg.AutoAlways]
	}
	chooseItem(m, cmdAutoOff, cmdAutoAll, auto)
	m.CheckMenuItemByCmd(!a.cfg.TurnByHand, cmdTurn)
	m.CheckMenuItemByCmd(a.cfg.Party, cmdParty)
	m.CheckMenuItemByCmd(a.cfg.Sound, cmdSound)
	m.CheckMenuItemByCmd(a.cfg.StatusBar, cmdStatusBar)
	m.CheckMenuItemByCmd(a.cfg.Confirm, cmdConfirm)
	m.CheckMenuItemByCmd(a.full != nil, cmdFullScreen)
	m.CheckMenuItemByCmd(a.demoRun, cmdDemo)
	m.CheckMenuItemByCmd(a.paused, cmdPause)
	enableItems(m, len(a.redo) > 0 && !a.game.Won, cmdRedo)
	enableItems(m, !a.game.Won, cmdHint, cmdDemo, cmdPause)
	for i, name := range art.Backs {
		if name == a.cfg.Back {
			chooseItem(m, cmdBack, cmdBack+uint16(len(art.Backs)-1), cmdBack+uint16(i))
		}
	}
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
	if a.full != nil { // where the window was before it filled the screen
		rc := a.full.place.RcNormalPosition
		a.cfg.X, a.cfg.Y, a.cfg.Width, a.cfg.Height = int(rc.Left), int(rc.Top), int(rc.Right-rc.Left), int(rc.Bottom-rc.Top)
		a.cfg.Placed, a.cfg.Maximized = true, a.full.place.ShowCmd == co.SW_SHOWMAXIMIZED
	} else if wp, err := h.GetWindowPlacement(); err == nil {
		rc := wp.RcNormalPosition
		a.cfg.X, a.cfg.Y, a.cfg.Width, a.cfg.Height = int(rc.Left), int(rc.Top), int(rc.Right-rc.Left), int(rc.Bottom-rc.Top)
		a.cfg.Placed, a.cfg.Maximized = true, h.IsZoomed()
	}
	a.keep()
	a.cfg.Save(a.cfgDir)
}

func (a *App) saveStats() {
	if !a.demo {
		a.stats.SavePlayer(a.cfgDir, a.cfg.Player)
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
	if saved, ok := a.cfg.Games[a.cfg.GameKey(v.Name)]; ok {
		if g, err := solitaire.Parse(saved.Game); err == nil && g.Variant == v && !g.Won {
			a.show(g, time.Duration(saved.Seconds)*time.Second, saved.Counted, false)
			a.daily, a.demoUsed = saved.Daily, saved.Demo
			return
		}
	}
	a.show(a.deal(v, randomNumber()), 0, false, true)
}

// deal deals the game of a number, as the options say.
func (a *App) deal(v *solitaire.Variant, number int) *solitaire.Game {
	return solitaire.Deal(v, number, a.cfg.TurnByHand)
}

// show puts a game on the table. With deal the cards are dealt, which a
// game that was left is not.
func (a *App) show(g *solitaire.Game, elapsed time.Duration, counted, deal bool) {
	a.endParty()
	a.dropDrag()
	a.stopClock()
	a.stopDemo("")
	a.clearHint()
	a.game, a.elapsed, a.counted = g, elapsed, counted
	a.daily, a.demoUsed, a.redo = "", false, nil
	a.setTitle()
	a.setNote("")
	a.setCards(deal)
	if deal { // cards that can go up at once, like the aces in a cell
		delay := 0.0
		if a.cfg.Animate {
			delay = dealAll + dealTime
		}
		a.autoMoves(delay)
	}
	a.runClock()
}

// setTitle shows the game in the title bar.
func (a *App) setTitle() {
	a.wnd.Hwnd().SetWindowText(i18n.T(a.game.Variant.Title) + " - " + appName)
}

// setLanguage changes the language, or with "" follows Windows. The menu
// is made again in it.
func (a *App) setLanguage(code string) {
	a.cfg.Language = code
	i18n.Use(code)
	old := a.menu
	a.menu = buildMenu()
	a.wnd.Hwnd().SetMenu(a.menu)
	old.DestroyMenu()
	a.applyTheme()
	a.setTitle()
	a.setNote("")
}

// keep remembers the game for the next time that its variant is played.
func (a *App) keep() {
	a.cfg.Games[a.cfg.GameKey(a.game.Variant.Name)] = config.Saved{Game: a.game.String(), Seconds: a.seconds(),
		Counted: a.counted, Daily: a.daily, Demo: a.demoUsed}
}

// underWay tells whether a game was started and not won, and the options
// say to ask before it is left.
func (a *App) underWay() bool { return a.cfg.Confirm && a.counted && !a.game.Won }

// ask asks a question that is answered with OK or Cancel.
func (a *App) ask(text, title string) bool {
	ret, _ := a.wnd.Hwnd().MessageBox(text, title, co.MB_OKCANCEL|co.MB_ICONQUESTION)
	return ret == co.ID_OK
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
	a.show(a.deal(a.game.Variant, number), 0, false, true)
}

// restart deals the same game again. It stays the same game in the
// statistics, unless it was won: then it is a new one.
func (a *App) restart() {
	if len(a.game.Moves) == 0 || a.cfg.Confirm && !a.ask(i18n.T("Deal this game again from the start?"), i18n.T("Restart Game")) {
		return
	}
	daily, demoUsed := a.daily, a.demoUsed
	a.show(solitaire.Deal(a.game.Variant, a.game.Number, a.game.ByHand), 0, a.counted && !a.game.Won, true)
	a.daily, a.demoUsed = daily, demoUsed && a.counted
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
	before := a.game
	a.game = a.game.Undo()
	a.redo = append(a.redo, before.Moves[len(a.game.Moves):])
	a.clearHint()
	a.setNote("")
	a.playSound(soundMove)
	a.arrange(true, 0)
	a.runClock()
}

// redoMove makes the move again that undo took back last, with the moves
// that the game made after it.
func (a *App) redoMove() {
	if len(a.redo) == 0 || a.game.Won {
		beep()
		return
	}
	moves := a.redo[len(a.redo)-1]
	a.redo = a.redo[:len(a.redo)-1]
	for _, m := range moves {
		if !a.game.Do(m) {
			break
		}
	}
	a.clearHint()
	a.setNote("")
	a.playSound(soundMove)
	a.arrange(true, 0)
	a.autoMoves(autoStep)
	a.runClock()
}

// play makes a move of the player, and the moves that the game makes by
// itself after it. It reports whether the move was made.
func (a *App) play(m solitaire.Move) bool {
	up := m.Action == solitaire.Drag && a.game.Stacks[m.Target].Foundation
	deck := m.Action == solitaire.Click && a.game.Stacks[m.Stack].Kind == solitaire.Deck
	if !a.game.Do(m) {
		return false
	}
	a.redo = nil
	a.clearHint()
	if !a.demoRun { // the note tells how to stop the demo
		a.setNote("")
	}
	if !a.counted && !a.demoRun { // the demo does not start a game
		a.counted = true
		a.stats.Start(a.game.Variant.Name)
		a.saveStats()
		if a.daily != "" && a.cfg.Daily[a.cfg.DailyKey(a.game.Variant.Name, a.daily)] != "won" {
			a.cfg.Daily[a.cfg.DailyKey(a.game.Variant.Name, a.daily)] = "played"
		}
	}
	switch {
	case up || m.Action == solitaire.DoubleClick:
		a.playSound(soundUp)
	case deck:
		a.playSound(soundDeal)
	case m.Action == solitaire.Click:
		a.playSound(soundFlip)
	default:
		a.playSound(soundMove)
	}
	a.arrange(true, 0)
	a.autoMoves(autoStep)
	a.runClock()
	a.checkWon()
	return true
}

// autoMode is what the options say of the automatic moves.
func (a *App) autoMode() solitaire.AutoMode {
	switch {
	case !a.cfg.AutoMoves:
		return solitaire.AutoOff
	case a.cfg.AutoAlways:
		return solitaire.AutoAll
	}
	return solitaire.AutoSafe
}

// setAuto sets the automatic moves, and makes those that can be made now.
func (a *App) setAuto(on, always bool) {
	a.cfg.AutoMoves, a.cfg.AutoAlways = on, always
	a.autoMoves(0)
}

// autoMoves makes the moves that the game makes by itself, one after the
// other. The first one starts after a delay in milliseconds.
func (a *App) autoMoves(delay float64) {
	mode := a.autoMode()
	for {
		m, ok := a.game.Auto(mode)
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
	a.stopDemo("")
	if a.counted && !a.demoUsed {
		a.stats.Win(a.game.Variant.Name, a.seconds(), a.game.Count())
		a.saveStats()
		if a.daily != "" {
			a.cfg.Daily[a.cfg.DailyKey(a.game.Variant.Name, a.daily)] = "won"
		}
	}
	a.playSound(soundWin)
	a.partyDue = true
	a.startMoving()
}

// congratulate tells that the game is won, and asks for the next one.
func (a *App) congratulate() {
	r := a.stats.Of(a.game.Variant.Name)
	text := i18n.T("You won game %d of %s in %s, with %d moves.", a.game.Number, i18n.T(a.game.Variant.Title), clockText(a.seconds()), a.game.Count()) +
		"\n\n" + i18n.T("Games won: %d of %d (%d%%)", r.Won, r.Played, r.Percent()) +
		"\n" + i18n.T("Won in a row: %d", r.Streak) + "\n\n"
	if a.demoUsed {
		text += i18n.T("The demo played, so this game does not count.") + "\n\n"
	}
	text += i18n.T("Deal a new game?")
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
	run := a.game != nil && a.game.Count() > 0 && !a.game.Won && a.active && !a.paused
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
