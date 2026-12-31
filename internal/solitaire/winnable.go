package solitaire

// winnable is how many of the games 1 to 10000 of a variant the solver in
// solver/ won, in percent, rounded, and 100 only when it won all of them:
// "solver stats -to 10000" tells it.
var winnable = map[string]int{
	"klondike-1":   80,
	"klondike-3":   74,
	"pas-seul":     78,
	"yukon":        86,
	"freecell":     100,
	"eight-off":    100,
	"bakers-dozen": 90,
	"fortress":     99,
	"spider-1":     100,
	"spider-2":     99,
	"spider-4":     72,
	"carpet":       95,
	"golf":         64,
}

// Winnable is how many of the games of a variant can be won, in percent,
// as the solver found: the share of the games 1 to 10000 that it won.
func (v *Variant) Winnable() int { return winnable[v.Name] }
