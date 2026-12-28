package solitaire

// dailyGames are the games of the Solitaire of the Day, in the order of
// acecardgames, so that a day deals the same game there and here.
var dailyGames = []string{
	"klondike-3", "freecell", "bakers-dozen", "yukon", "carpet", "pas-seul",
	"golf", "eight-off", "fortress", "spider-4", "spider-2", "spider-1",
}

// Daily returns the Solitaire of the Day of a day, written like
// "2026-12-28": the same game for everybody.
func Daily(day string) (*Variant, int) {
	// A hash of the day as acecardgames makes it, in JavaScript: there the
	// xor gives a signed number and the product is a float64 that loses its
	// last bits, so it is here as well.
	h := uint32(2166136261)
	for i := range len(day) {
		x := int32(h ^ uint32(day[i]))
		h = uint32(int64(float64(x) * 16777619))
	}
	n := uint32(len(dailyGames))
	return Find(dailyGames[h%n]), int(h/n) % 1000000
}
