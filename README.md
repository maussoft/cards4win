# cards4win

Thirteen classic solitaire card games for Windows, without ads, account or
subscription: Solitaire, FreeCell and Spider as Windows had them, and seven
more games, in one small program. Written in Go with
[Windigo](https://github.com/rodrigocfd/windigo).

Solitaire, FreeCell and Spider came with Windows up to Windows 7. Windows 8
replaced them with the Microsoft Solitaire Collection, which plays video ads,
asks you to sign in with an Xbox account and sells a subscription to get rid
of the ads. cards4win is a collection like that one without the extras: the
games of Windows and seven more from
[AceCardGames](https://github.com/maussoft/acecardgames) in one exe, with a
menu bar. There are no ads, no account, no levels and no coins, and nothing is
sent anywhere.

![Klondike in cards4win](screenshot.png)

## Features

- 13 games: Klondike (the Solitaire of Windows) with one or three cards from
  the stock, Pas Seul, Yukon, FreeCell, Eight Off, Baker's Dozen, Fortress,
  Spider with one, two or four suits, Carpet and Golf. Select Game (F3) lists
  them by family.
- Drag cards with the mouse. A double click or a right click puts a card
  away, and a click on the stock or the space bar deals.
- Undo and redo without a limit, back to the first card, and Restart Game to
  play the same deal again.
- A hint (H) shows a move that you could make, and the next one when you ask
  again. The demo plays the game for you; a game that the demo played in does
  not count as won.
- Pause (P) hides the cards and stops the clock.
- Automatic moves: off, when safe (a card goes up when no card can need it
  any more, and a game in which all cards are open finishes itself), or
  always (every card that can go up). F7 turns them on and off. A complete
  suit of Spider always leaves the table.
- Closed cards turn over by themselves, or with a click when Options, Turn
  Cards Automatically is off.
- A new game can always be won: New Game picks one of the first 32,000 deals
  that the program in [solver](solver) won. Game Number deals any number, also
  one that cannot be won.
- Every deal has a number, from 1 to 1000000. Game, Game Number deals a number
  again, so you can retry a game or give its number to someone else. The
  numbers of FreeCell are those of the FreeCell of Windows: game 1 is the
  same game there, and so is every other one. Every number deals the same
  game as on acecardgames.com.
- Game of the Day: a deal for every game on every day from 31 December 2026
  to the end of 2032, the same for everybody, in a calendar of the game on the
  table that shows the days you played and won. Every Game of the Day can be
  won: the deals are picked from the games that the solver won, and no deal of
  a game comes twice. Days to come can be played in advance, a day without a
  deal cannot be played.
- A game that you leave is kept, one for each game, also when you close the
  window. It goes on where it was, with its time and its moves.
- Four players, each with their own games and statistics (Options, Player).
- Statistics for each game: played, won, the row of games won, the best time
  and the fewest moves.
- The cards are drawn from SVG in the size of the window, so they are sharp
  in a small window and on a large screen. There is a blue and a red back.
- Cards glide to their place, and a game that is won ends with the cards
  leaving the table. Both can be turned off (Options, Card Animations and
  Winning Animation). Short sounds, made by the program itself, can be turned
  off as well.
- Full screen (F11), and the status line can be hidden.
- Help, Rules tells how the game on the table is played, and Help, Keys lists
  the keys.
- Eight languages: English, Dutch, German, French, Spanish, Italian,
  Portuguese and Polish, the same as on acecardgames.com. It follows the
  language of Windows, or the one chosen under Options, Language.
- Follows the light and dark app mode of Windows.
- Checks for a newer release on request (Help, Check for Updates) and installs
  it, or opens the download page in a portable copy. Nothing is checked
  automatically.

Where it differs from the Solitaire Collection on purpose: there are no
scores, only the time and the number of moves, no themes and no challenges.
Hearts is not in it: that is a game against three others, which is another
kind of program.

## The games

### Klondike

Seven columns that build down in turns of red and black, and four stacks that
collect a suit from the ace up. An empty column takes a king. A click on the
stock turns one card over, or three; when the stock is empty a click turns the
waste over, as often as you like. A card can come back from the stacks at the
top.

### Pas Seul

Klondike with one pass through the stock, one card at a time, and six
columns. Any card goes on an empty column.

### Yukon

Looks like Klondike, but all cards are dealt at the start and there is no
stock. Any open card can move to another column with all cards on it, also
when those are not in order. An empty column takes a king.

### FreeCell

All cards are open in eight columns, which build down in turns of red and
black. Four cells hold one card each. One card moves at a time, but a run
moves in one go when there are enough empty cells and columns to do it card by
card. A double click puts a card away, or in a cell when it does not fit.

### Eight Off

Like FreeCell, but the columns build down in suit and there are eight cells.

### Baker's Dozen

All cards are open in thirteen columns, which build down whatever the suit.
Only the top card moves, and nothing goes on an empty column.

### Fortress

All cards are open in ten columns, which build up or down whatever the suit.
Only the top card moves, and an empty column takes a king.

### Spider

Two decks in ten columns, which build down whatever the suit. Only a run of
one suit moves in one go, and a run from the king down to the ace leaves the
table. A click on the stock deals a card on every column, which needs a card
in every column first. The fewer suits, the
easier it is to win.

### Carpet

The aces start on the stacks at the top, and the other cards go up on them.
The stock deals one card at a time to the waste, and a card from the waste can
go up or into one of the twenty cells of the carpet. There is no redeal.

### Golf

All cards go to the pile next to the stock, one higher or one lower than its
top card, whatever the suit. Only the top cards of the columns move, and
nothing is built on them. A click on the stock turns a card over when you are
stuck. There is no redeal.

## Keyboard

| Key                 | Action                                    |
| ------------------- | ----------------------------------------- |
| F2 or Ctrl+N        | New Game                                  |
| Ctrl+R              | Restart Game                              |
| F3                  | Select Game                               |
| Ctrl+Z or Backspace | Undo                                      |
| Ctrl+Y              | Redo                                      |
| H                   | Hint, again for the next one              |
| P                   | Pause                                     |
| Space or D          | Deal from the stock                       |
| F4                  | Statistics                                |
| F7                  | Automatic moves on or off                 |
| F11                 | Full screen                               |
| Esc                 | Let go of the cards, or leave full screen |
| F1                  | Keys                                      |

## Install

Download `cards4win-<version>-amd64.msi` from the
[releases](https://github.com/maussoft/cards4win/releases) and run it. It
installs `cards4win.exe` in `%LOCALAPPDATA%\Programs\cards4win` and adds a
"cards4win" shortcut to the Start menu. It installs for the current user only,
so it does not need admin rights. Newer versions replace older ones. The
installer is signed by Maussoft B.V., see "Code signing" below.

After the install `cards4win` works in the Run box. The Solitaire Collection
of Windows stays where it is.

To use it without installing, download `cards4win-<version>-amd64.exe`
instead and run it from anywhere. It is the same program the installer
installs. For Windows on ARM there is `cards4win-<version>-arm64.exe`, a
native build that is only available as a portable exe; the installer works
there too, but runs the amd64 build emulated. The settings still go to
`%APPDATA%\cards4win`, and Check for Updates opens the download page instead
of installing.

Each release has a `SHA256SUMS` file. To check a download, compare its hash
with the one listed there, for example in PowerShell:

    Get-FileHash cards4win-<version>-amd64.exe

### Code signing

The installer and the exes are signed with a Certum code signing certificate
issued to Maussoft B.V. To check, right-click the file in Explorer, choose
Properties and open the "Digital Signatures" tab. SmartScreen may still warn
about a new release until enough people have downloaded it ("More info", "Run
anyway"). Do not run a file that is not signed by Maussoft B.V. The source and
the build script are in this repository, so you can also build the exe
yourself.

It runs on 64-bit Windows 10 and 11.

## Data

Settings (the game, the options, the card back, the language, the window position, the
game in progress of each game and the days of the Game of the Day) are in
`%APPDATA%\cards4win\settings.json`, and the statistics in `statistics.json`
next to it. Players 2 to 4 have their statistics in `statistics-2.json` to
`statistics-4.json`. A game is kept as its number and its moves, as one line of text.
The only network access is the update check you start yourself.

cards4win keeps no log. When you record a problem in bugs4win, cards4win sends to
it what you do and what it does, with pictures of its windows, until you stop the
recording. What you type in password boxes is left out.

## Build (on Linux)

Install the tools once:

    sudo apt install jq wixl msitools wine
    go install github.com/tc-hib/go-winres@latest

The icon, manifest (visual styles, DPI awareness) and version info are compiled
from `winres/` into `cmd/cards4win/rsrc_windows_<arch>.syso`, which is not
committed. `run.sh` and `release.sh` generate it.

    go test ./...
    ./run.sh

`run.sh` builds `cards4win.exe` and runs it with Wine. Wine has its own
`%APPDATA%`, so the settings there are kept apart from a real install.
`./run.sh --demo` opens it with a game that is under way, for screenshots: the
settings are the defaults, and nothing is read or saved.
`CARDS4WIN_THEME=dark ./run.sh` shows the dark colours. Wine draws the menu bar
itself, always white, and has no dark menus.

`./screenshot.sh` makes the picture in this readme, with `--demo`
in Wine and the title bar of Windows 11 drawn around it.

The games, the layout of the table and the drawing of the cards have no
Windows in them, so their tests run anywhere. One of the tests wins a game of
Solitaire, FreeCell and Spider from the first card to the last, and another
deals games 1 and 617 of FreeCell and compares them with the deals of Windows.
To look at the cards or at a table without Windows:

    go run ./tools/preview cards cards.png
    go run ./tools/preview table table.png "freecell_1:"

The cards are the SVG files in `internal/art/svg`, named by suit and rank
(`hearts-12.svg` is the queen of hearts) and built into the exe. They are
drawn in the size that is needed while the program runs.

The icon is `winres/icon.svg`. After changing it, run `go run ./tools/genicon`
(needs Inkscape) to render the PNG files next to it.

## Release

    ./release.sh          # 0.1.0 -> 0.1.1 (build, the default)
    ./release.sh minor    # 0.1.1 -> 0.2.0
    ./release.sh major    # 0.2.0 -> 1.0.0
    ./release.sh msi      # only build the MSI of the current version

`release.sh` needs a clean working tree. It raises the version in
`winres/winres.json` (`file_version`, as `major.minor.build.revision`; the
revision goes up on every release), runs the tests, builds
`dist/cards4win-<version>-amd64.msi`, the portable
`dist/cards4win-<version>-amd64.exe` and `dist/cards4win-<version>-arm64.exe`
and `dist/SHA256SUMS`, commits and pushes the version bump and creates the
GitHub release with those four files. wixl cannot build an arm64 MSI, so arm64
is only a portable exe. Besides the build tools above it needs the GitHub CLI
(`gh`). The installer is defined in `installer/cards4win.wxs`. `release.sh`
signs the exes and the MSI with
[ssctl](https://github.com/mevdschee/simplysign-go) and the Certum certificate
in SimplySign; run `ssctl login` first and log in with a token from the
SimplySign mobile app. SimplySign Desktop is not needed.

## Layout

- `internal/solitaire`: the games. A game is a list of stacks, each with a
  place on the table and a rule for the cards it takes, and a few functions
  that tell what a click does and which moves the game makes itself.
  `klondike.go`, `freecell.go` and `spider.go` are no more than that. A game
  is its number and its moves: undo plays the moves again without the last
  one. No user interface, tested on any platform. `winnable.txt` has the deals
  that can be won, for New Game, and `daily.csv` the Game of the Day.
- `solver`: a program of its own that finds the moves that win a deal and
  writes those two files, see its [readme](solver/README.md).
- `internal/table`: where the stacks and the cards lie in a window of a size,
  which card is under the mouse and which stack cards are dropped on.
- `internal/art`: the cards, drawn from SVG in any size.
- `internal/ui`: the window. `board.go` is the table with the cards, the
  mouse and the animations, `party.go` the end of a game that is won,
  `app.go` the menus and the commands, `gamelist.go` Select Game, `daily.go`
  the Game of the Day, `dialogs.go` Game Number and Statistics, `theme.go`
  light and dark.
- `internal/stats`, `internal/config`, `internal/update`: the statistics, the
  settings and the update check.
- `internal/i18n`: the languages. `lang/<code>.json` has the texts of the
  program and the rules of the games, by their English text. `lang/en.json`
  lists every text to translate; `go test ./internal/i18n -update` writes it
  from the code, and the tests tell what a language misses.

## Credits

The cards are the [Public Domain and CC0 Playing
Cards](https://github.com/AustinGabriel/Public-Domain-and-CC0-Playing-Cards)
of Austin Gabriel, which are in the public domain (CC0); the licence is in
`internal/art/svg`. The files have other names here, and the jokers are left
out.

The games are built the way
[acecardgames](https://github.com/maussoft/acecardgames) builds them, a solitaire
engine in which a game is put together from kinds of stacks. A number deals the same game in both. The cards are shuffled as the
FreeCell of Windows shuffles them, which is how the numbers of FreeCell come
to be the same.

The SVG files are drawn with [oksvg](https://github.com/srwiley/oksvg) and
[rasterx](https://github.com/srwiley/rasterx) of Steven R Wiley (BSD
3-Clause).
