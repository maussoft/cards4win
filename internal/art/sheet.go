package art

import (
	"image"
	"image/color"
	"image/draw"
	"runtime"
	"sync"
)

// Sheet is one image with all the cards of a size next to each other, with
// a back, the places and a shadow: everything that a table is drawn with.
type Sheet struct {
	Image *image.RGBA
	W, H  int // of a card
}

// The sheet has a row for every suit and a row for what is not a face.
const (
	sheetColumns = 13
	sheetRows    = 5
	shadowColumn = int(SlotDone) + 2
)

// NewSheet draws all cards of w by h pixels, with a back of Backs. The
// cards are drawn at the same time, on all processors.
func NewSheet(w, h int, back string) *Sheet {
	s := &Sheet{Image: image.NewRGBA(image.Rect(0, 0, sheetColumns*w, sheetRows*h)), W: w, H: h}
	var wg sync.WaitGroup
	busy := make(chan struct{}, runtime.NumCPU())
	cell := func(column, row int, draw func() *image.RGBA) {
		wg.Add(1)
		busy <- struct{}{}
		go func() {
			defer func() { <-busy; wg.Done() }()
			if img := draw(); img != nil {
				s.put(img, column, row)
			}
		}()
	}
	for suit := range 4 {
		for rank := 1; rank <= 13; rank++ {
			cell(rank-1, suit, func() *image.RGBA { img, _ := Face(suit, rank, w, h); return img })
		}
	}
	cell(0, 4, func() *image.RGBA { img, _ := Back(back, w, h); return img })
	for slot := SlotPlain; slot <= SlotDone; slot++ {
		cell(int(slot)+1, 4, func() *image.RGBA { return Place(slot, w, h) })
	}
	cell(shadowColumn, 4, func() *image.RGBA { return Shade(w, h, color.NRGBA{0, 0, 0, 0x48}) })
	wg.Wait()
	return s
}

func (s *Sheet) cell(column, row int) image.Rectangle {
	return image.Rect(column*s.W, row*s.H, (column+1)*s.W, (row+1)*s.H)
}

// put copies a card to its cell. The cells do not overlap, so cards can be
// put at the same time.
func (s *Sheet) put(img *image.RGBA, column, row int) {
	draw.Draw(s.Image, s.cell(column, row), img, image.Point{}, draw.Src)
}

// Face returns where the face of a card is on the sheet.
func (s *Sheet) Face(suit, rank int) image.Rectangle { return s.cell(rank-1, suit) }

// Back returns where the back of a card is.
func (s *Sheet) Back() image.Rectangle { return s.cell(0, 4) }

// Place returns where an empty place is.
func (s *Sheet) Place(slot Slot) image.Rectangle { return s.cell(int(slot)+1, 4) }

// Shadow returns where the shadow of a card is.
func (s *Sheet) Shadow() image.Rectangle { return s.cell(shadowColumn, 4) }
