package solitaire

// Kind is the kind of a stack. A variant finds its stacks by their kind.
type Kind string

const (
	Deck        Kind = "deck"         // the stock, closed
	Waste       Kind = "waste"        // where the cards of the stock are turned over
	Ace         Kind = "ace"          // collects a suit from the ace up
	King        Kind = "king"         // builds down in turns of red and black, from a king
	Free        Kind = "free"         // a cell for one card
	FreeKing    Kind = "free-king"    // builds down in turns of red and black, from any card
	Spider      Kind = "spider"       // builds down, moves in runs of one suit
	SpiderAce   Kind = "spider-ace"   // takes a whole suit, from the king down
	YukonKing   Kind = "yukon-king"   // builds down in turns of red and black, from a king; any open card moves
	EightOff    Kind = "eight-off"    // builds down in suit, from any card
	BakersDozen Kind = "bakers-dozen" // builds down whatever the suit; an empty one takes nothing
	Fortress    Kind = "fortress"     // builds up or down whatever the suit, from a king
	Golf        Kind = "golf"         // takes nothing; its top card goes to the golf waste
	GolfWaste   Kind = "golf-waste"   // collects all cards, one up or down whatever the suit
)

// Stack is a pile of cards with a place on the table and a rule.
type Stack struct {
	Kind Kind
	// The place in the grid of stacks: the column and the row.
	X, Y float64
	// How far a card lies from the card under it when that one is open or
	// closed, as a part of the width and of the height of a card.
	OpenX, OpenY, ClosedX, ClosedY float64
	// Spread is how many of the top cards lie spread out; the others lie
	// straight on each other. 0 is all of them.
	Spread int
	// Bundle is how many cards lie straight on each other before the next
	// one lies further. 0 and 1 are every card.
	Bundle int
	// MaxDrag is how many cards can be taken off at once, MaxAccept how
	// many can be put on.
	MaxDrag, MaxAccept int
	// Foundation tells that the cards here are done: the game is won when
	// all cards are.
	Foundation bool
	Cards      []Card

	accept func(s *Stack, cards []Card) bool
}

// Accepts tells whether cards, the top one last, may be put on the stack.
func (s *Stack) Accepts(cards []Card) bool {
	return s.accept != nil && len(cards) > 0 && len(cards) <= s.MaxAccept && s.accept(s, cards)
}

// Top returns the top card.
func (s *Stack) Top() (Card, bool) {
	if len(s.Cards) == 0 {
		return Card{}, false
	}
	return s.Cards[len(s.Cards)-1], true
}

// CanDrag tells whether the card at an index can be taken off, with the
// cards on it.
func (s *Stack) CanDrag(index int) bool {
	return index >= 0 && index < len(s.Cards) && s.Cards[index].Open && len(s.Cards)-index <= s.MaxDrag
}

func (s *Stack) push(cards ...Card) { s.Cards = append(s.Cards, cards...) }

// pop takes cards off the top; the top one is the last.
func (s *Stack) pop(amount int) []Card {
	amount = min(amount, len(s.Cards))
	cards := append([]Card(nil), s.Cards[len(s.Cards)-amount:]...)
	s.Cards = s.Cards[:len(s.Cards)-amount]
	// A card that leaves the spread leaves a card less spread out.
	if s.Spread > 0 {
		s.Spread = max(1, s.Spread-amount)
	}
	return cards
}

// run tells whether cards are open and each follows the one before it.
func run(cards []Card, follows func(under, on Card) bool) bool {
	for i, c := range cards {
		if !c.Open || i > 0 && !follows(cards[i-1], c) {
			return false
		}
	}
	return true
}

// onTop tells whether cards are a run that follows the top card of a stack.
// On an empty stack the first card is tested with first.
func onTop(s *Stack, cards []Card, follows func(under, on Card) bool, first func(Card) bool) bool {
	if !run(cards, follows) {
		return false
	}
	top, ok := s.Top()
	if !ok {
		return first == nil || first(cards[0])
	}
	return top.Open && follows(top, cards[0])
}

// The rules of how a card follows another.
func upInSuit(under, on Card) bool     { return on.Rank == under.Rank+1 && on.Suit == under.Suit }
func downInSuit(under, on Card) bool   { return on.Rank == under.Rank-1 && on.Suit == under.Suit }
func downAnySuit(under, on Card) bool  { return on.Rank == under.Rank-1 }
func downInColors(under, on Card) bool { return on.Rank == under.Rank-1 && on.Red() != under.Red() }
func upOrDown(under, on Card) bool     { return on.Rank == under.Rank+1 || on.Rank == under.Rank-1 }

func isAce(c Card) bool  { return c.Rank == 1 }
func isKing(c Card) bool { return c.Rank == 13 }

// How far the cards of a column lie apart.
const (
	fanOpen   = 0.24
	fanClosed = 0.07
)

// DeckStack is the stock: closed cards that a click deals.
func DeckStack(x, y float64) *Stack {
	return &Stack{Kind: Deck, X: x, Y: y}
}

// WasteStack is where the cards of the stock go, face up. Only the top card
// can be taken.
func WasteStack(x, y float64) *Stack {
	return &Stack{Kind: Waste, X: x, Y: y, OpenX: 0.22, MaxDrag: 1}
}

// AceStack collects a suit, from the ace up to the king.
func AceStack(x, y float64) *Stack {
	return &Stack{Kind: Ace, X: x, Y: y, MaxAccept: 1, Foundation: true,
		accept: func(s *Stack, cards []Card) bool { return onTop(s, cards, upInSuit, isAce) }}
}

// KingStack builds down in turns of red and black. An empty one takes a
// king. All open cards can be taken at once.
func KingStack(x, y float64) *Stack {
	return &Stack{Kind: King, X: x, Y: y, OpenY: fanOpen, ClosedY: fanClosed, MaxDrag: 52, MaxAccept: 52,
		accept: func(s *Stack, cards []Card) bool { return onTop(s, cards, downInColors, isKing) }}
}

// FreeStack is a cell that holds one card.
func FreeStack(x, y float64) *Stack {
	return &Stack{Kind: Free, X: x, Y: y, MaxDrag: 1, MaxAccept: 1,
		accept: func(s *Stack, cards []Card) bool { return len(s.Cards) == 0 }}
}

// FreeKingStack builds down in turns of red and black. An empty one takes
// any card. How many cards move at once is set by the game, from the cells
// and the columns that are empty.
func FreeKingStack(x, y float64) *Stack {
	return &Stack{Kind: FreeKing, X: x, Y: y, OpenY: fanOpen, ClosedY: fanClosed, MaxDrag: 1, MaxAccept: 1,
		accept: func(s *Stack, cards []Card) bool { return onTop(s, cards, downInColors, nil) }}
}

// SpiderStack builds down whatever the suit. The cards that move at once
// are of one suit. An empty one takes any card.
func SpiderStack(x, y float64) *Stack {
	return &Stack{Kind: Spider, X: x, Y: y, OpenY: fanOpen, ClosedY: fanClosed, MaxDrag: 1, MaxAccept: 13,
		accept: func(s *Stack, cards []Card) bool {
			if !run(cards, downInSuit) {
				return false
			}
			top, ok := s.Top()
			return !ok || top.Open && downAnySuit(top, cards[0])
		}}
}

// SpiderAceStack takes a whole suit at once, from the king down to the ace.
func SpiderAceStack(x, y float64) *Stack {
	return &Stack{Kind: SpiderAce, X: x, Y: y, MaxAccept: 13, Foundation: true,
		accept: func(s *Stack, cards []Card) bool {
			return len(s.Cards) == 0 && len(cards) == 13 && isKing(cards[0]) && run(cards, downInSuit)
		}}
}

// YukonKingStack builds down in turns of red and black. An empty one takes
// a king. Any open card can be taken, with all cards on it: only the first
// of them has to follow the top card.
func YukonKingStack(x, y float64) *Stack {
	return &Stack{Kind: YukonKing, X: x, Y: y, OpenY: fanOpen, ClosedY: fanClosed, MaxDrag: 52, MaxAccept: 52,
		accept: func(s *Stack, cards []Card) bool {
			first := cards[0]
			top, ok := s.Top()
			if !ok {
				return first.Open && isKing(first)
			}
			return first.Open && top.Open && downInColors(top, first)
		}}
}

// EightOffStack builds down in suit. An empty one takes any card. How many
// cards move at once is set by the game, from the cells that are empty.
func EightOffStack(x, y float64) *Stack {
	return &Stack{Kind: EightOff, X: x, Y: y, OpenY: fanOpen, MaxDrag: 1, MaxAccept: 1,
		accept: func(s *Stack, cards []Card) bool { return onTop(s, cards, downInSuit, nil) }}
}

// BakersDozenStack builds down whatever the suit, one card at a time. An
// empty one takes nothing.
func BakersDozenStack(x, y float64) *Stack {
	return &Stack{Kind: BakersDozen, X: x, Y: y, OpenY: fanOpen, MaxDrag: 1, MaxAccept: 1,
		accept: func(s *Stack, cards []Card) bool {
			return len(s.Cards) > 0 && onTop(s, cards, downAnySuit, nil)
		}}
}

// FortressStack builds up or down whatever the suit, one card at a time. An
// empty one takes a king.
func FortressStack(x, y float64) *Stack {
	return &Stack{Kind: Fortress, X: x, Y: y, OpenY: fanOpen, MaxDrag: 1, MaxAccept: 1,
		accept: func(s *Stack, cards []Card) bool { return onTop(s, cards, upOrDown, isKing) }}
}

// GolfStack takes no cards. Its top card can be taken, to the golf waste.
func GolfStack(x, y float64) *Stack {
	return &Stack{Kind: Golf, X: x, Y: y, OpenY: fanOpen, MaxDrag: 1}
}

// GolfWasteStack collects all cards of Golf, one at a time: a card one
// higher or one lower than the top card, whatever the suit. An empty one
// takes nothing: its first card comes from the stock. Its cards are done.
func GolfWasteStack(x, y float64) *Stack {
	return &Stack{Kind: GolfWaste, X: x, Y: y, MaxAccept: 1, Foundation: true,
		accept: func(s *Stack, cards []Card) bool {
			return len(s.Cards) > 0 && onTop(s, cards, upOrDown, nil)
		}}
}
