package search

import (
	"bytes"
	"compress/flate"
	"encoding/binary"
	"errors"
	"fmt"
	"io"

	"github.com/maussoft/cards4win/internal/solitaire"
)

// A way to win is stored small. Only the moves of the player are kept, as
// the moves that the game makes itself follow from them (see Play). A move
// is written as its place in the list of the moves that the rules allow at
// that point of the game, see legal, which is mostly below 128: one byte.
// That is deflated when that makes it smaller.
//
// The first byte tells which of the two it is. The places are unsigned
// varints. To read the moves back the game is played again, so the list
// depends on the rules of the game only, not on the solver.

const (
	indexed  = 1 // varints
	deflated = 2 // varints, deflated
)

// legal returns the moves that the rules allow, in a fixed order: a click
// on every stock, and then every drag by source, amount and target.
func legal(g *solitaire.Game) []solitaire.Move {
	var moves []solitaire.Move
	for i, s := range g.Stacks {
		if s.Kind == solitaire.Deck {
			moves = append(moves, solitaire.Move{Action: solitaire.Click, Stack: i})
		}
	}
	for i, s := range g.Stacks {
		for amount := 1; amount <= len(s.Cards) && s.CanDrag(len(s.Cards)-amount); amount++ {
			for j := range g.Stacks {
				if g.CanMove(i, amount, j) {
					moves = append(moves, solitaire.Move{Action: solitaire.Drag, Source: i, Amount: amount, Target: j})
				}
			}
		}
	}
	return moves
}

func same(a, b solitaire.Move) bool {
	if a.Action != b.Action {
		return false
	}
	if a.Action == solitaire.Drag {
		return a.Source == b.Source && a.Amount == b.Amount && a.Target == b.Target
	}
	return a.Stack == b.Stack
}

// Encode packs the moves of the player that win a game.
func Encode(v *solitaire.Variant, number int, moves []solitaire.Move) ([]byte, error) {
	g := solitaire.New(v, number)
	finish(g)
	raw := []byte{}
	for n, m := range moves {
		index := -1
		for i, l := range legal(g) {
			if same(l, m) {
				index = i
				break
			}
		}
		m.Auto = false
		if index < 0 || !g.Do(m) {
			return nil, fmt.Errorf("move %d cannot be made", n+1)
		}
		finish(g)
		raw = binary.AppendUvarint(raw, uint64(index))
	}
	var b bytes.Buffer
	b.WriteByte(deflated)
	w, _ := flate.NewWriter(&b, flate.BestCompression)
	w.Write(raw)
	w.Close()
	if b.Len() < len(raw)+1 {
		return b.Bytes(), nil
	}
	return append([]byte{indexed}, raw...), nil
}

// Decode unpacks the moves of Encode, for the same game.
func Decode(v *solitaire.Variant, number int, data []byte) ([]solitaire.Move, error) {
	if len(data) == 0 {
		return nil, errors.New("no moves")
	}
	raw := data[1:]
	switch data[0] {
	case indexed:
	case deflated:
		var err error
		if raw, err = io.ReadAll(flate.NewReader(bytes.NewReader(raw))); err != nil {
			return nil, err
		}
	default:
		return nil, fmt.Errorf("unknown encoding %d", data[0])
	}
	g := solitaire.New(v, number)
	finish(g)
	var moves []solitaire.Move
	for len(raw) > 0 {
		index, n := binary.Uvarint(raw)
		if n <= 0 {
			return nil, errors.New("a move is cut off")
		}
		raw = raw[n:]
		l := legal(g)
		if index >= uint64(len(l)) {
			return nil, fmt.Errorf("move %d is not allowed", len(moves)+1)
		}
		m := l[index]
		g.Do(m)
		finish(g)
		moves = append(moves, m)
	}
	return moves, nil
}
