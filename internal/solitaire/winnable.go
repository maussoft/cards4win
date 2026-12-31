package solitaire

// winnable is how many of the games 1 to 2000 of a variant the solver in
// solver/ won, in percent, rounded: "solver stats -to 2000" tells it.
var winnable = map[string]int{
	"klondike-1":   81,
	"klondike-3":   74,
	"pas-seul":     79,
	"yukon":        87,
	"freecell":     100,
	"eight-off":    100,
	"bakers-dozen": 80,
	"fortress":     99,
	"spider-1":     100,
	"spider-2":     99,
	"spider-4":     52,
	"carpet":       95,
	"golf":         66,
}

// Winnable is how many of the games of a variant can be won, in percent,
// as the solver found: the share of the games 1 to 2000 that it won.
func (v *Variant) Winnable() int { return winnable[v.Name] }
