package stats

import (
	"os"
	"path/filepath"
	"testing"
)

func TestStats(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "sub")
	s := Load(dir)
	if len(s) != 0 || s.Of("freecell") != (Record{}) || s.Of("freecell").Percent() != 0 {
		t.Fatalf("without a file: %+v", s)
	}
	for i, seconds := range []int{300, 200, 250} {
		s.Start("freecell")
		s.Win("freecell", seconds, 100-i)
	}
	s.Start("freecell")
	s.Lose("freecell")
	s.Start("freecell")
	s.Win("freecell", 400, 150)
	s.Start("spider-1")
	want := Record{Played: 5, Won: 4, Streak: 1, BestStreak: 3, BestTime: 200, BestMoves: 98}
	if got := s.Of("freecell"); got != want || got.Percent() != 80 {
		t.Fatalf("got %+v, %d%%", got, got.Percent())
	}
	if err := s.Save(dir); err != nil {
		t.Fatal(err)
	}
	back := Load(dir)
	if back.Of("freecell") != want || back.Of("spider-1").Played != 1 || len(back) != 2 {
		t.Fatalf("read back %+v", back)
	}
	back.Reset()
	if len(back) != 0 {
		t.Error("reset")
	}
	os.WriteFile(filepath.Join(dir, file), []byte(`{"freecell":null,"x":{"played":2}}`), 0o600)
	if s := Load(dir); len(s) != 1 || s.Of("x").Played != 2 {
		t.Errorf("with an empty record: %+v", s)
	}
	os.WriteFile(filepath.Join(dir, file), []byte("{broken"), 0o600)
	if s := Load(dir); len(s) != 0 {
		t.Errorf("with a broken file: %+v", s)
	}
}

func TestPlayers(t *testing.T) {
	dir := t.TempDir()
	one, two := Stats{}, Stats{}
	one.Start("freecell")
	two.Start("golf")
	two.Start("golf")
	if one.SavePlayer(dir, 1) != nil || two.SavePlayer(dir, 2) != nil {
		t.Fatal("save")
	}
	if Load(dir).Of("freecell").Played != 1 || LoadPlayer(dir, 2).Of("golf").Played != 2 || len(LoadPlayer(dir, 3)) != 0 {
		t.Error("the players have each other's statistics")
	}
	if _, err := os.Stat(filepath.Join(dir, "statistics-2.json")); err != nil {
		t.Error(err)
	}
}
