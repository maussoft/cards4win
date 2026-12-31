// Package config keeps the settings of cards4win in
// %APPDATA%\cards4win\settings.json.
package config

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

// Saved is a game that was left, to go on with later.
type Saved struct {
	Game    string `json:"game"`            // the game as text: variant, number and moves
	Seconds int    `json:"seconds"`         // how long it was played
	Counted bool   `json:"counted"`         // it is in the statistics as a game played
	Daily   string `json:"daily,omitempty"` // the day, like "2026-12-28", of a Game of the Day
	Demo    bool   `json:"demo,omitempty"`  // the demo played in it: it does not count as won
}

// Players is how many players there are, each with their own games and
// statistics.
const Players = 4

// Settings is everything that is remembered between runs.
type Settings struct {
	Variant    string `json:"variant"`    // the game that is played, like "klondike-3"
	AutoMoves  bool   `json:"autoMoves"`  // the game puts cards up by itself
	AutoAlways bool   `json:"autoAlways"` // every card that can go up, not only those that no card needs
	TurnByHand bool   `json:"turnByHand"` // closed cards are turned over by a click, not by the game
	Animate    bool   `json:"animations"` // cards glide to their place
	Party      bool   `json:"winningAnimation"`
	Sound      bool   `json:"sounds"`
	StatusBar  bool   `json:"statusBar"`
	Confirm    bool   `json:"confirm"`  // ask before Restart Game and Exit
	Back       string `json:"cardBack"` // "blue" or "red"
	Player     int    `json:"player"`   // 1 to Players
	Language   string `json:"language"` // like "nl", or "" for the language of Windows

	// Games holds the game that was left of every variant, by GameKey.
	Games map[string]Saved `json:"games"`
	// Daily holds what became of the Game of the Day, by DailyKey:
	// "played" or "won".
	Daily map[string]string `json:"daily"`

	// The window, in pixels; without Placed it is where Windows puts it.
	X         int  `json:"x"`
	Y         int  `json:"y"`
	Width     int  `json:"width"`
	Height    int  `json:"height"`
	Placed    bool `json:"placed"`
	Maximized bool `json:"maximized"`
}

// Default returns the settings of a first run.
func Default() *Settings {
	return &Settings{Variant: "klondike-1", AutoMoves: true, Animate: true, Party: true, Sound: true, StatusBar: true,
		Confirm: true, Back: "blue", Player: 1, Games: map[string]Saved{}, Daily: map[string]string{}}
}

// GameKey is the key in Games of the game of a variant that the player
// left. The first player has the games of the versions without players.
func (s *Settings) GameKey(variant string) string {
	if s.Player <= 1 {
		return variant
	}
	return fmt.Sprintf("%s/%d", variant, s.Player)
}

// DailyKey is the key in Daily of the Game of the Day of a game on a day,
// of the player.
func (s *Settings) DailyKey(variant, day string) string {
	return fmt.Sprintf("%d/%s/%s", s.Player, variant, day)
}

// Dir returns the folder of the settings file.
func Dir() (string, error) {
	base, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(base, "cards4win"), nil
}

// Load reads the settings; without a readable file it returns the defaults.
func Load(dir string) *Settings {
	s := Default()
	data, err := os.ReadFile(filepath.Join(dir, "settings.json"))
	if err != nil {
		return s
	}
	if json.Unmarshal(data, s) != nil {
		return Default()
	}
	d := Default()
	if s.Variant == "" {
		s.Variant = d.Variant
	}
	if s.Back != "blue" && s.Back != "red" {
		s.Back = d.Back
	}
	if s.Games == nil {
		s.Games = d.Games
	}
	if s.Daily == nil {
		s.Daily = d.Daily
	}
	if s.Player < 1 || s.Player > Players {
		s.Player = d.Player
	}
	if s.Width < 0 || s.Height < 0 {
		s.Width, s.Height = 0, 0
	}
	return s
}

// Save writes the settings.
func (s *Settings) Save(dir string) error {
	return Write(dir, "settings.json", s)
}

// Write writes a value as JSON to a file in the folder, in one piece: the
// file is whole or it is the old one.
func Write(dir, name string, v any) error {
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	data, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}
	tmp := filepath.Join(dir, name+".tmp")
	if err := os.WriteFile(tmp, data, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, filepath.Join(dir, name))
}
