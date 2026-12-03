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
}
