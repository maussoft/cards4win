// Package config keeps the settings of cards4win in
// %APPDATA%\cards4win\settings.json.
package config

import (
	"encoding/json"
	"os"
	"path/filepath"
)

// Saved is a game that was left, to go on with later.
type Saved struct {
	Game    string `json:"game"`    // the game as text: variant, number and moves
	Seconds int    `json:"seconds"` // how long it was played
	Counted bool   `json:"counted"` // it is in the statistics as a game played
}

// Settings is everything that is remembered between runs.
type Settings struct {
	Variant   string `json:"variant"`   // the game that is played, like "klondike-3"
	AutoMoves bool   `json:"autoMoves"` // the game makes the moves that are never a mistake
	Animate   bool   `json:"animations"`
	Back      string `json:"cardBack"` // "blue" or "red"

	// Games holds the game that was left of every variant.
	Games map[string]Saved `json:"games"`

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
	return &Settings{Variant: "klondike-1", AutoMoves: true, Animate: true, Back: "blue", Games: map[string]Saved{}}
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
