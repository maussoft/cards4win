// Package solitaire is a card engine for patience games that is put
// together from parts, after github.com/mevdschee/acecardgames-typescript.
// A game is a list of stacks on a table. A stack has a kind, a place and a
// rule that says which cards it accepts. A variant deals the cards and says
// what a click does. Klondike, FreeCell and Spider are variants of a few
// lines each.
//
// A game is its number, which shuffles the cards, and the moves that were
// made. Undo plays the moves again without the last one, and a game is
// saved as one line of text. The numbers are those of the FreeCell of
// Windows, see shuffle.
//
// There is no user interface in this package: it is tested on any platform.
package solitaire

// Suit is the suit of a card.
type Suit int

const (
	Clubs Suit = iota
	Diamonds
	Hearts
	Spades
)

// Card is a playing card.
type Card struct {
	ID   int // which card of the game it is: no two have the same
	Suit Suit
	Rank int  // 1 is the ace, 13 the king
	Open bool // the face is up
}

// Red tells the colour of a card.
func (c Card) Red() bool { return c.Suit == Diamonds || c.Suit == Hearts }

// newCards returns a number of decks of 52 cards, closed and in order. The
// suits are those of the decks: with one suit every card is a spade.
func newCards(decks int, suits []Suit) []Card {
	cards := make([]Card, 0, decks*52)
	for i := range decks * 52 {
		cards = append(cards, Card{ID: i, Suit: suits[i%len(suits)], Rank: i%52/4 + 1})
	}
	return cards
}

// shuffle puts cards in the order of a game number, the way the FreeCell
// of Windows does it: with its random numbers, and from the last card to
// the first. The cards are dealt from the last one as well. That makes game
// 1 of FreeCell the game 1 that is known from Windows, and every game the
// one that acecardgames deals for its number.
func shuffle(cards []Card, number int) {
	seed := uint32(number)
	next := func(n int) int {
		seed = (seed*214013 + 2531011) & 0x7FFFFFFF
		return int(seed>>16) % n
	}
	for i := len(cards) - 1; i > 0; i-- {
		j := next(i + 1)
		cards[i], cards[j] = cards[j], cards[i]
	}
}
