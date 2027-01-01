# solver

A separate program that finds the moves that win the games of cards4win and
keeps them in a SQLite database. It is a module of its own, so that the
SQLite driver is not a dependency of cards4win. It uses the rules of
cards4win itself (`internal/solitaire`), so a way to win that it finds is
one that can be played in cards4win.

    cd solver
    go build
    ./solver solve                  # games 1 to 2000 of every game, what is not done yet
    ./solver stats                  # how many were won, per game
    ./solver winnable               # the numbers of the games that were won
    ./solver show -steps freecell 1 # the moves that win a game, in words
    ./solver verify                 # play every stored way to win again

    ./solver pack -to 32000 -o ../internal/solitaire/winnable.txt # the games that were won, as bitsets
    ./solver daily                  # fill in the Game of the Day of cards4win

`./solver help solve` lists the flags: which games (`-games
spider-2,golf`), which numbers (`-from`, `-to`), how many workers, and how
far a search looks before it gives up (`-nodes`, `-timeout`). A second run
skips the games that are in the database already, so a stopped run (Ctrl+C)
goes on where it was, and a run with a higher `-nodes` tries the games again
where the search gave up. `-retry` also tries the games again that have no
win found. A game that is won is never tried again, so a second run with
other scans only adds games.

A deep search takes a lot of memory: with `-nodes 2000000` a search of
Spider with four suits holds about 700 MB, and every worker runs one.
`-mem` is how much memory the solver aims to stay under, by default half of
the memory of the computer (or `GOMEMLIMIT` when that is set). Under the
limit it leaves the garbage collector more room, near it the collector
works harder. It is not a hard cap: when the searches themselves need more,
run fewer `-workers` or a lower `-nodes`.

## How it searches

It looks at the positions that look best first (a best-first search), with
the cards that go up by themselves when it is safe moved up after every move,
as cards4win does by default. Positions that look the same are looked at
once: two columns that swapped their cards are the same position. Moves that
only move cards about are not tried, like a whole column to an empty column.
The solver sees the closed cards, so it plays as if it can look under them.

A run that goes from a card that it fits on to another one is such a move in
Klondike, Yukon and Spider, and it is left out there. In FreeCell and Eight
Off it is not: it is how a long run is split when there are few free cells,
and FreeCell 1941 has no way to win without it.

What looks best depends on the game. In all of them cards on the
foundations count most. In Spider, runs of one suit, empty columns and few
cards out of order count. In FreeCell and the open games, cards that lie on
a lower card of their suit, or on the next card that a suit needs, count
against, and in Pas Seul so do such cards on the waste, which is gone
through once. In Golf a position is given up as soon as a card on a column
can never be played: all cards one higher and one lower are gone. The
weights are in `internal/search/heuristics.go`; `TestCalibrate` in
`calibrate_test.go` tells how the solver does with other weights.

No weights are good for every deal. A search that wins most deals in a few
hundred positions gets lost in some others, and more positions do not help
it much there, while another search sees the way at once. So most games have
a plan with a few searches (scans) that take turns, each with its own
weights and its own list of positions, and the first one that wins ends the
search. It is how the presets of
[Freecell Solver](https://fc-solve.shlomifish.org/) work. A scan can also go
deep first, and in the games with cells it can be strict: it leaves out the
run that goes from one card to another, which makes it fast. The plans are
in `internal/search/scans.go`. With them the solver wins all of the 32,000
deals of Microsoft FreeCell but 11982, the one that cannot be won (six of
them only with a higher `-nodes`).

The plans are measured. `TestTune` in `tune_test.go` runs every candidate
scan on its own on a sample of deals and writes the positions that it needs
for every deal. `TestPlan` works out from those numbers what any mix of
scans would do, without searching, and tells the best one:

    TUNE=fortress.csv GAME=fortress DEALS=101-200 go test ./internal/search -run Tune -timeout 0
    PLAN=fortress.csv go test ./internal/search -run Plan -v

Pick a plan on one sample of deals and see how it does on another one. A
plan that wins two deals in a hundred more on the deals that it was picked
on may win fewer elsewhere.

`TestReplayFC` in `replay_test.go` plays a way to win that Freecell Solver
found in the game of cards4win and tells the score of every position on the
way. That shows where the score sends a search the wrong way.

The way to win that it finds is then made shorter, so that it is the most
obvious one it can make of it: moves that lead back to a position that was
there before are left out, and then every single move that the game can be
won without. That counts for `-timeout` too: when the time is up, the way to
win is stored as short as it is by then.

A game ends as `won`, as `exhausted` (every move that the solver tries was
tried and none wins; as it leaves out some moves, a game like that may still
be won another way) or as `gave_up` (it ran into `-nodes` or `-timeout`).
Only a scan that is not strict can end a search as `exhausted`. All scans of
a game share the `-nodes` of a search.

## The database

One table, `games`, with a row for every game that was tried, and a view
`winnable` with the games that were won:

| column     | what it is                                              |
|------------|---------------------------------------------------------|
| variant    | the name of the game, like `klondike-3`                 |
| number     | the game number                                         |
| status     | `won`, `exhausted` or `gave_up`                         |
| moves      | the moves of the player that win it                     |
| solution   | those moves, packed                                     |
| nodes      | the positions that the search looked at                 |
| node_limit | how many it could look at                               |
| millis     | how long the search took                                |
| solved_at  | when                                                    |

The moves are stored small: only the moves of the player (the moves that the
game makes itself follow from them), each as its place in the list of moves
that the rules allow at that point, mostly one byte, and deflated when that
is smaller. That is about one byte for a move. `solver show` unpacks them to
the line that cards4win reads as a saved game, like `freecell_1:m1c0,M1c4,...`.

## The games that can be won

`solver pack` writes `internal/solitaire/winnable.txt`, which cards4win
embeds: New Game picks a number from it, so that a new game can always be
won. It is a line per game, with a bit for every number that the solver won.
acecardgames.com uses a copy of it.

## The Game of the Day

`solver daily` writes `internal/solitaire/daily.csv`, which cards4win embeds:
a row with `day` and the names of the games, and then a row for every day
with a number for each game. A run fills in the days from the first to the
last day in the file; `-first` and `-last` add days before or after them. The number is one that the
solver won, picked by a hash of the day and the game, and no number of a
game comes twice. When a game has no won game left the field stays empty,
and cards4win does not offer that day. What is in the file already stays as
it is, also when more games are won later: a second run only fills in what
is missing. So to fill in empty fields, solve more games first, like
`./solver solve -to 3000`, and run `./solver daily` again.
