// Package art draws the playing cards. The faces and the backs are the SVG
// files in svg/, from the Public Domain and CC0 Playing Cards of Austin
// Gabriel (github.com/AustinGabriel/Public-Domain-and-CC0-Playing-Cards,
// CC0, see svg/LICENSE). They are embedded and drawn at the size that the
// window asks for, so a card is sharp at any size. The places of the table
// where a stack of cards goes are drawn here as well.
//
// There is no user interface in this package: it draws to images, on any
// platform.
package art

import (
	"bytes"
	"embed"
	"fmt"
	"image"
	"image/color"
	"math"

	"github.com/srwiley/oksvg"
	"github.com/srwiley/rasterx"
	"golang.org/x/image/math/fixed"
)

//go:embed svg/*.svg
var files embed.FS

// A card is 5 wide and 7 high, as the SVG files are.
const (
	AspectW = 5
	AspectH = 7
)

// Height returns the height of a card of a width.
func Height(w int) int { return (w*AspectH + AspectW/2) / AspectW }

// Suits are the names of the suits in the files, in the order of the game.
var Suits = [4]string{"clubs", "diamonds", "hearts", "spades"}

// Backs are the names of the backs that there are.
var Backs = []string{"blue", "red"}

// corner is the radius of the corners of a card, as a part of its width.
const corner = 0.05

// frameScale is how much the groups around the frame of a court card scale
// it: matrix(2,0,0,2) and matrix(1.244563,0,0,1.119486) in every file.
const frameScale = 2 * 1.18

// Face draws the face of a card: suit 0 to 3 as in Suits, rank 1 (ace) to
// 13 (king). The image has premultiplied alpha and is see-through outside
// the round corners.
func Face(suit, rank, w, h int) (*image.RGBA, error) {
	if suit < 0 || suit >= len(Suits) || rank < 1 || rank > 13 {
		return nil, fmt.Errorf("no card of suit %d and rank %d", suit, rank)
	}
	return card(fmt.Sprintf("%s-%d", Suits[suit], rank), w, h)
}

// Back draws the back of a card, in one of Backs.
func Back(name string, w, h int) (*image.RGBA, error) {
	return card("back-"+name, w, h)
}

// card draws a file and a thin line around it. A card is white up to its
// edge, so without the line a card would not stand out on the card under
// it.
func card(name string, w, h int) (*image.RGBA, error) {
	if w <= 0 || h <= 0 {
		return nil, fmt.Errorf("no card of %d by %d", w, h)
	}
	data, err := files.ReadFile("svg/" + name + ".svg")
	if err != nil {
		return nil, err
	}
	// The files have a width and a height of 100%, which oksvg cannot read
	// and which makes it skip the view box that follows.
	data = bytes.Replace(data, []byte(`width="100%" height="100%" `), nil, 1)
	icon, err := oksvg.ReadIconStream(bytes.NewReader(data), oksvg.IgnoreErrorMode)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", name, err)
	}
	if icon.ViewBox.W <= 0 || icon.ViewBox.H <= 0 {
		return nil, fmt.Errorf("%s: no view box", name)
	}
	icon.SetTarget(0, 0, float64(w), float64(h))
	// oksvg draws a line as wide as the file says, whatever the size of the
	// drawing. The only lines in the files are the frames of the court
	// cards, which lie in groups that make them frameScale times as wide.
	for i := range icon.SVGPaths {
		icon.SVGPaths[i].LineWidth *= frameScale * float64(w) / icon.ViewBox.W
	}
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	scanner := rasterx.NewScannerGV(w, h, img, img.Bounds())
	d := rasterx.NewDasher(w, h, scanner)
	icon.Draw(d, 1)
	outline(d, w, h, 1, 0.5, color.NRGBA{0, 0, 0, 0x80})
	return img, nil
}

// outline draws a line along the edge of a card, a number of pixels inside
// it.
func outline(d *rasterx.Dasher, w, h int, width, inset float64, c color.Color) {
	r := corner*float64(w) - inset
	d.Clear()
	d.SetStroke(fixed.Int26_6(width*64), 0, nil, nil, nil, rasterx.Round, nil, 0)
	d.SetColor(c)
	rasterx.AddRoundRect(inset, inset, float64(w)-inset, float64(h)-inset, r, r, 0, rasterx.RoundGap, d)
	d.Draw()
	d.Clear()
}

// fill draws the shape of a card in a colour.
func fill(d *rasterx.Dasher, w, h int, c color.Color) {
	f := &d.Filler
	f.Clear()
	f.SetColor(c)
	r := corner * float64(w)
	rasterx.AddRoundRect(0, 0, float64(w), float64(h), r, r, 0, rasterx.RoundGap, f)
	f.Draw()
	f.Clear()
}

// Slot is what a place for a stack of cards looks like when it is empty.
type Slot int

const (
	SlotPlain Slot = iota // a place for any card
	SlotAce               // where the cards are collected: a ring
	SlotDeck              // the stock when it has run out: an arrow around, to deal again
	SlotDone              // the stock when nothing can be dealt again
)

// Place draws an empty place: a see-through shape that takes the colour of
// the table.
func Place(slot Slot, w, h int) *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	if w <= 0 || h <= 0 {
		return img
	}
	scanner := rasterx.NewScannerGV(w, h, img, img.Bounds())
	d := rasterx.NewDasher(w, h, scanner)
	fw, fh := float64(w), float64(h)
	dark := color.NRGBA{0, 0, 0, 0x30}
	line := color.NRGBA{0xFF, 0xFF, 0xFF, 0x58}
	pen := max(1.5, fw/60)

	fill(d, w, h, dark)
	outline(d, w, h, pen, pen/2, line)

	cx, cy, ring := fw/2, fh/2, fw*0.26
	d.SetStroke(fixed.Int26_6(pen*1.5*64), 0, rasterx.RoundCap, rasterx.RoundCap, nil, rasterx.Round, nil, 0)
	d.SetColor(line)
	switch slot {
	case SlotAce:
		rasterx.AddCircle(cx, cy, ring, d)
	case SlotDeck:
		// An arrow that goes around, which says "again". The angles are in
		// degrees, clockwise from 3 o'clock.
		const arcFrom, arcTo = -3, -45
		on := func(angle float64) (x, y float64) {
			sin, cos := math.Sincos(angle * math.Pi / 180)
			return cx + ring*cos, cy + ring*sin
		}
		// The line ends a little inside the head.
		x, y := on(arcFrom)
		ex, ey := on(arcTo + 6)
		d.Start(rasterx.ToFixedP(x, y))
		rasterx.AddArc([]float64{ring, ring, 0, 1, 1, ex, ey}, cx, cy, x, y, d)
		d.Stop(false)
		// The head is half a square, cut from corner to corner. The line
		// comes in at the middle of the long side, square to it, and the
		// point lies straight ahead. At this angle and size the short sides
		// are level and upright, in the corner of the square around the
		// circle. The head is filled together with the line: they are
		// see-through, and drawn apart the line would show through the
		// head.
		head := ring * (math.Sqrt2 - 1)
		sin, cos := math.Sincos(arcTo * math.Pi / 180)
		x, y = on(arcTo)
		f := &d.Filler
		f.Start(rasterx.ToFixedP(x-head*cos, y-head*sin))
		f.Line(rasterx.ToFixedP(x+head*cos, y+head*sin))
		f.Line(rasterx.ToFixedP(x-head*sin, y+head*cos))
		f.Stop(true)
	case SlotDone:
		// A cross: there is nothing more to deal.
		a := ring * 0.7
		d.Start(rasterx.ToFixedP(cx-a, cy-a))
		d.Line(rasterx.ToFixedP(cx+a, cy+a))
		d.Stop(false)
		d.Start(rasterx.ToFixedP(cx+a, cy-a))
		d.Line(rasterx.ToFixedP(cx-a, cy+a))
		d.Stop(false)
	}
	d.Draw()
	d.Clear()
	return img
}

// Shade draws the shape of a card in one colour, which is see-through: laid
// under a card it is its shadow, laid over a card it marks it.
func Shade(w, h int, c color.NRGBA) *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	if w <= 0 || h <= 0 {
		return img
	}
	scanner := rasterx.NewScannerGV(w, h, img, img.Bounds())
	fill(rasterx.NewDasher(w, h, scanner), w, h, c)
	return img
}
