package config

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestSaveAndLoad(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "sub")
	if got := Load(dir); !reflect.DeepEqual(got, Default()) {
		t.Fatalf("without a file: %+v", got)
	}
	s := Default()
	s.Variant, s.AutoMoves, s.Back, s.Width, s.Placed = "spider-2", false, "red", 900, true
	s.Games["freecell"] = Saved{Game: "freecell_12:m18c", Seconds: 75, Counted: true}
	if err := s.Save(dir); err != nil {
		t.Fatal(err)
	}
	if got := Load(dir); !reflect.DeepEqual(got, s) {
		t.Fatalf("got %+v, want %+v", got, s)
	}
	os.WriteFile(filepath.Join(dir, "settings.json"), []byte("{broken"), 0o600)
	if got := Load(dir); !reflect.DeepEqual(got, Default()) {
		t.Fatalf("with a broken file: %+v", got)
	}
	os.WriteFile(filepath.Join(dir, "settings.json"), []byte(`{"variant":"","cardBack":"pink","games":null,"width":-5,"animations":false}`), 0o600)
	if got := Load(dir); got.Variant != "klondike-1" || got.Back != "blue" || got.Games == nil || got.Width != 0 || got.Animate || !got.AutoMoves {
		t.Fatalf("with values out of range: %+v", got)
	}
	// A file of a version without the newer options gets their defaults.
	os.WriteFile(filepath.Join(dir, "settings.json"), []byte(`{"variant":"freecell","autoMoves":false,"player":9}`), 0o600)
	if got := Load(dir); got.AutoMoves || !got.Party || !got.Sound || !got.StatusBar || !got.Confirm || got.Player != 1 || got.Daily == nil {
		t.Fatalf("an older file: %+v", got)
	}
}

func TestKeys(t *testing.T) {
	s := Default()
	if s.GameKey("freecell") != "freecell" || s.DailyKey("golf", "2027-12-28") != "1/golf/2027-12-28" {
		t.Error("the first player")
	}
	s.Player = 3
	if s.GameKey("freecell") != "freecell/3" || s.DailyKey("golf", "2027-12-28") != "3/golf/2027-12-28" {
		t.Error("the third player")
	}
}
