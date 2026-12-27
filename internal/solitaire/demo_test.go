package solitaire

import (
	"os"
	"regexp"
	"strings"
	"testing"
)

// The game of --demo is in internal/ui, which only builds for Windows.
func TestDemoGame(t *testing.T) {
	src, err := os.ReadFile("../ui/demo.go")
	if err != nil {
		t.Fatal(err)
	}
	_, rest, _ := strings.Cut(string(src), "const demoGame =")
	rest, _, _ = strings.Cut(rest, "\n\n")
	var text string
	for _, m := range regexp.MustCompile(`"([^"]*)"`).FindAllStringSubmatch(rest, -1) {
		text += m[1]
	}
	g, err := Parse(text)
	if err != nil {
		t.Fatal(err)
	}
	if g.Won || g.Count() != 37 || g.String() != text {
		t.Errorf("won %v, %d moves, %s", g.Won, g.Count(), g)
	}
}
