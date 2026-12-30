//go:build windows

package ui

import "github.com/maussoft/cards4win/internal/config"

// With --demo cards4win opens with a game that is under way, to make a
// screenshot. The settings, games and statistics of the user are not read,
// and nothing is saved.

// demoGame is game 3907 of Solitaire after 37 moves, as in the settings.
const demoGame = "klondike-1_3907:" +
	"m1ab,m2b9,m1cb,dc,d8,m1ac,da,da,c0,c0,c0,m11b,c0,c0,c0,c0,c0,d1,d6," +
	"db,m2c6,m2bc,db,m1b9,m17b,m497,c0,m118,m198,c0,m116,c0,c0,m116,c0,m11b,c0"

func demoSettings() *config.Settings {
	s := config.Default()
	s.Variant = "klondike-1"
	s.Language = "en" // the screenshot in the readme is English
	s.Games[s.Variant] = config.Saved{Game: demoGame, Seconds: 164}
	return s
}
