// Command preview draws cards or a table to a PNG file, to look at the art
// and at how a game is laid out without Windows.
//
//	go run ./tools/preview cards out.png [width]
//	go run ./tools/preview table out.png [game [width [height]]]
//
// A game is the text of a saved game, like "klondike-3_12:c0,c0".
package main

import (
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"log"
	"os"
	"strconv"
	"time"

	"github.com/mevdschee/cards4win/internal/art"
	"github.com/mevdschee/cards4win/internal/solitaire"
	"github.com/mevdschee/cards4win/internal/table"
)

var felt = color.RGBA{0x12, 0x6B, 0x3F, 0xFF}

func main() {
	if len(os.Args) < 3 {
		log.Fatal("usage: preview cards|table out.png ...")
	}
	arg := func(i int, fallback string) string {
		if len(os.Args) > i {
			return os.Args[i]
		}
		return fallback
	}
	number := func(i, fallback int) int {
		n, err := strconv.Atoi(arg(i, ""))
		if err != nil {
			return fallback
		}
		return n
	}
	var img *image.RGBA
	switch os.Args[1] {
	case "cards":
		img = cards(number(3, 120))
	case "table":
		g, err := solitaire.Parse(arg(3, "klondike-3_1"))
		if err != nil {
			log.Fatal(err)
		}
		img = scene(g, number(4, 1000), number(5, 700))
	default:
		log.Fatal("cards or table")
	}
	f, err := os.Create(os.Args[2])
	if err != nil {
		log.Fatal(err)
	}
	defer f.Close()
	if err := png.Encode(f, img); err != nil {
		log.Fatal(err)
	}
}

func must(img *image.RGBA, err error) *image.RGBA {
	if err != nil {
		log.Fatal(err)
	}
	return img
}

func put(dst, src *image.RGBA, at image.Point) {
	draw.Draw(dst, src.Bounds().Add(at), src, image.Point{}, draw.Over)
}

// cards draws all cards, the backs and the places.
func cards(w int) *image.RGBA {
	h := art.Height(w)
	gap := w / 8
	sheet := image.NewRGBA(image.Rect(0, 0, 13*(w+gap)+gap, 5*(h+gap)+gap))
	draw.Draw(sheet, sheet.Bounds(), image.NewUniform(felt), image.Point{}, draw.Src)
	at := func(col, row int) image.Point { return image.Pt(gap+col*(w+gap), gap+row*(h+gap)) }
	start := time.Now()
	for suit := range 4 {
		for rank := 1; rank <= 13; rank++ {
			put(sheet, must(art.Face(suit, rank, w, h)), at(rank-1, suit))
		}
	}
	fmt.Println("52 faces:", time.Since(start))
	for i, name := range art.Backs {
		put(sheet, must(art.Back(name, w, h)), at(i, 4))
	}
	for i, slot := range []art.Slot{art.SlotPlain, art.SlotAce, art.SlotDeck, art.SlotDone} {
		put(sheet, art.Place(slot, w, h), at(3+i, 4))
	}
	put(sheet, art.Shade(w, h, color.NRGBA{0, 0, 0, 0x50}), at(8, 4))
	return sheet
}

// scene draws a game on a table.
func scene(g *solitaire.Game, w, h int) *image.RGBA {
	l := table.New(g, w, h)
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	draw.Draw(img, img.Bounds(), image.NewUniform(felt), image.Point{}, draw.Src)
	back := must(art.Back(art.Backs[0], l.CardW, l.CardH))
	faces := map[[2]int]*image.RGBA{}
	for i, s := range g.Stacks {
		slot := art.SlotPlain
		switch {
		case s.Foundation:
			slot = art.SlotAce
		case s.Kind == solitaire.Deck:
			slot = art.SlotDeck
		}
		put(img, art.Place(slot, l.CardW, l.CardH), l.Stack(i).Min)
		for index, c := range s.Cards {
			face := back
			if c.Open {
				key := [2]int{int(c.Suit), c.Rank}
				if faces[key] == nil {
					faces[key] = must(art.Face(int(c.Suit), c.Rank, l.CardW, l.CardH))
				}
				face = faces[key]
			}
			put(img, face, l.Card(i, index))
		}
	}
	fmt.Printf("%s: cards of %d by %d\n", g, l.CardW, l.CardH)
	return img
}
