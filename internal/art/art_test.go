package art

import (
	"image"
	"testing"
)

// alpha returns how opaque a pixel is.
func alpha(img *image.RGBA, at image.Point) uint8 { return img.RGBAAt(at.X, at.Y).A }

func TestSheet(t *testing.T) {
	w := 60
	h := Height(w)
	if h != 84 {
		t.Fatalf("a card of %d wide is %d high", w, h)
	}
	s := NewSheet(w, h, "red")
	cells := map[string]image.Rectangle{"back": s.Back(), "shadow": s.Shadow()}
	for suit := range 4 {
		for rank := 1; rank <= 13; rank++ {
			cells[Suits[suit]+" "+string(rune('a'+rank))] = s.Face(suit, rank)
		}
	}
	for slot := SlotPlain; slot <= SlotDone; slot++ {
		cells["place "+string(rune('0'+slot))] = s.Place(slot)
	}
	if len(cells) != 58 {
		t.Fatalf("%d cells", len(cells))
	}
	seen := map[image.Rectangle]string{}
	for name, r := range cells {
		if other, ok := seen[r]; ok {
			t.Errorf("%s and %s are in the same cell", name, other)
		}
		seen[r] = name
		if !r.In(s.Image.Rect) || r.Dx() != w || r.Dy() != h {
			t.Errorf("%s is at %v", name, r)
		}
		// See-through outside the round corners, of which the pixel in the
		// corner has a sliver at most, and something in the middle.
		if a := alpha(s.Image, r.Min); a > 40 {
			t.Errorf("%s: the corner is not see-through (%d)", name, a)
		}
		if a := alpha(s.Image, r.Min.Add(image.Pt(w/2, h/2))); a == 0 {
			t.Errorf("%s: nothing in the middle", name)
		}
	}
	// A face is white with a figure, and no two faces are the same.
	faces := map[string]string{}
	for suit := range 4 {
		for rank := 1; rank <= 13; rank++ {
			r := s.Face(suit, rank)
			if c := s.Image.RGBAAt(r.Min.X+w/2, r.Min.Y+3); c.R < 0xF0 || c.G < 0xF0 || c.B < 0xF0 || c.A != 0xFF {
				t.Errorf("%s %d: the top is %v", Suits[suit], rank, c)
			}
			pix := string(s.Image.SubImage(r).(*image.RGBA).Pix[:(h-1)*s.Image.Stride+w*4])
			name := Suits[suit] + " " + string(rune('a'+rank))
			if other, ok := faces[pix]; ok {
				t.Errorf("%s and %s look the same", name, other)
			}
			faces[pix] = name
		}
	}
}

func TestErrors(t *testing.T) {
	if _, err := Face(4, 1, 60, 84); err == nil {
		t.Error("a fifth suit")
	}
	if _, err := Face(0, 14, 60, 84); err == nil {
		t.Error("a card after the king")
	}
	if _, err := Back("green", 60, 84); err == nil {
		t.Error("a back that is not there")
	}
	if _, err := Face(0, 1, 0, 0); err == nil {
		t.Error("a card without a size")
	}
	for _, name := range Backs {
		if _, err := Back(name, 30, 42); err != nil {
			t.Error(err)
		}
	}
}

func BenchmarkSheet(b *testing.B) {
	for b.Loop() {
		NewSheet(120, Height(120), "blue")
	}
}
