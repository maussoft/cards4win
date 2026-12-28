// Package stats keeps the statistics of the games in
// %APPDATA%\cards4win\statistics.json: for every variant how many games
// were played and won, and the best of them.
package stats

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"github.com/maussoft/cards4win/internal/config"
)

const file = "statistics.json"

// Record is what is kept of a variant.
type Record struct {
	Played     int `json:"played"` // games in which a move was made
	Won        int `json:"won"`
	Streak     int `json:"streak"`     // games won in a row, until now
	BestStreak int `json:"bestStreak"` // the most games won in a row
	BestTime   int `json:"bestTime"`   // the shortest game that was won, in seconds
	BestMoves  int `json:"bestMoves"`  // the fewest moves of a game that was won
}

// Percent is the part of the games played that was won.
func (r Record) Percent() int {
	if r.Played == 0 {
		return 0
	}
	return (r.Won*100 + r.Played/2) / r.Played
}

// Stats holds a record for every variant, by its name.
type Stats map[string]*Record

// fileOf is the file of the statistics of a player, from 1. The first
// player has the statistics of the versions without players.
func fileOf(player int) string {
	if player <= 1 {
		return file
	}
	return fmt.Sprintf("statistics-%d.json", player)
}

// Load reads the statistics of the first player; without a readable file
// there are none.
func Load(dir string) Stats { return LoadPlayer(dir, 1) }

// LoadPlayer reads the statistics of a player, from 1.
func LoadPlayer(dir string, player int) Stats {
	s := Stats{}
	if data, err := os.ReadFile(filepath.Join(dir, fileOf(player))); err == nil && json.Unmarshal(data, &s) != nil {
		return Stats{}
	}
	for name, r := range s {
		if r == nil {
			delete(s, name)
		}
	}
	return s
}

// Save writes the statistics of the first player.
func (s Stats) Save(dir string) error { return s.SavePlayer(dir, 1) }

// SavePlayer writes the statistics of a player, from 1.
func (s Stats) SavePlayer(dir string, player int) error { return config.Write(dir, fileOf(player), s) }

// Of returns the record of a variant.
func (s Stats) Of(variant string) Record {
	if r := s[variant]; r != nil {
		return *r
	}
	return Record{}
}

func (s Stats) record(variant string) *Record {
	if s[variant] == nil {
		s[variant] = &Record{}
	}
	return s[variant]
}

// Start counts a game as played: when its first move is made.
func (s Stats) Start(variant string) { s.record(variant).Played++ }

// Win counts a game that was started as won.
func (s Stats) Win(variant string, seconds, moves int) {
	r := s.record(variant)
	r.Won++
	r.Played = max(r.Played, r.Won) // a file that was changed by hand
	r.Streak++
	r.BestStreak = max(r.BestStreak, r.Streak)
	if r.BestTime == 0 || seconds < r.BestTime {
		r.BestTime = seconds
	}
	if r.BestMoves == 0 || moves < r.BestMoves {
		r.BestMoves = moves
	}
}

// Lose ends the row of games won: a game that was started was given up.
func (s Stats) Lose(variant string) { s.record(variant).Streak = 0 }

// Reset forgets everything.
func (s Stats) Reset() {
	for name := range s {
		delete(s, name)
	}
}
