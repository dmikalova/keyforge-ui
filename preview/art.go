package kfpreview

import (
	"image"
	"image/color"
	"math"
	"math/rand/v2"

	"github.com/dmikalova/mklv-ui/preview"
	"github.com/dmikalova/mklv-ui/theme"
	"golang.org/x/image/draw"
	"golang.org/x/image/vector"
)

// cardRatio is the width over the height of a card image.
const cardRatio = 300.0 / 420.0

// The fixed colors of the art. They stay the same in each theme, as the
// colors of the cards do.
var (
	ink       = color.RGBA{0x1d, 0x14, 0x22, 0xff}
	paper     = color.RGBA{0xf7, 0xf1, 0xe6, 0xff}
	backFill  = color.RGBA{0x2b, 0x1d, 0x33, 0xff}
	backEdge  = color.RGBA{0xf5, 0xa6, 0x23, 0xff}
	backInner = color.RGBA{0x45, 0x2e, 0x52, 0xff}
	gold      = color.RGBA{0xff, 0xc8, 0x50, 0xff}
	// arrowInk is the color of the arrows of a flow: a strong mid purple,
	// so an arrow shows on the light and the dark themes of the landing
	// page, which shows a tile on its own background.
	arrowInk = color.RGBA{0x8e, 0x4f, 0xd0, 0xff}
)

// Callout is a label that points at a part of a card.
type Callout struct {
	Text string
	// X and Y are the pin on the card, as fractions of its width and height.
	X, Y float64
	// Right puts the label at the right of the card.
	Right bool
	// Row is the height of the label, as a fraction of the card height. The
	// default is the height of the pin.
	Row float64
}

// Anatomy draws one card with labels that point at its parts.
func Anatomy(card image.Image, labels []Callout) preview.Art {
	return func(c *preview.Canvas, box image.Rectangle) {
		st := preview.TextStyle{Size: 21, Ink: ink}

		// The card is as large as fits with the widest label at each side.
		left, right := 0.0, 0.0
		for _, l := range labels {
			w := c.PillWidth(l.Text, st) + 24*c.Scale
			if l.Right {
				right = max(right, w)
			} else {
				left = max(left, w)
			}
		}

		// The left labels may reach a little past the box, into the margin.
		left = max(0, left-min(50*c.Scale, float64(box.Min.X)-8*c.Scale))
		h := min(float64(box.Dy())*0.96, (float64(box.Dx())-left-right)/cardRatio)
		w := h * cardRatio
		cx := float64(box.Min.X) + left + (float64(box.Dx())-left-right)/2
		cy := float64(box.Min.Y) + float64(box.Dy())/2
		x0, y0 := cx-w/2, cy-h/2
		c.Card(card, cx, cy, h, 0)

		for _, l := range labels {
			px, py := x0+l.X*w, y0+l.Y*h
			row := l.Y
			if l.Row > 0 {
				row = l.Row
			}

			ly := y0 + row*h
			if l.Right {
				c.Label(l.Text, x0+w+18*c.Scale, ly, 0, px, py, st, c.Palette.Title)
			} else {
				c.Label(l.Text, x0-18*c.Scale, ly, 1, px, py, st, c.Palette.Title)
			}
		}
	}
}

// Picture draws one image as large as fits.
func Picture(img image.Image) preview.Art {
	return func(c *preview.Canvas, box image.Rectangle) {
		r := box.Inset(int(10 * c.Scale))
		c.Image(img, r)
	}
}

// pictureRound is the corner radius of RoundPicture, as a fraction of the
// short side of the image.
const pictureRound = 0.045

// RoundPicture draws one image as large as fits, as Picture does, with
// round corners. The corners are clear, so the mask of a tile has the same
// round shape.
func RoundPicture(img image.Image) preview.Art {
	return func(c *preview.Canvas, box image.Rectangle) {
		r := box.Inset(int(10 * c.Scale))
		b := img.Bounds()
		s := math.Min(float64(r.Dx())/float64(b.Dx()), float64(r.Dy())/float64(b.Dy()))
		w, h := int(float64(b.Dx())*s), int(float64(b.Dy())*s)

		if w <= 0 || h <= 0 {
			return
		}

		x, y := r.Min.X+(r.Dx()-w)/2, r.Min.Y+(r.Dy()-h)/2

		scaled := image.NewRGBA(image.Rect(0, 0, w, h))
		draw.CatmullRom.Scale(scaled, scaled.Bounds(), img, b, draw.Src, nil)
		draw.DrawMask(c.Dst, image.Rect(x, y, x+w, y+h), scaled, image.Point{},
			roundMask(w, h, pictureRound*float64(min(w, h))), image.Point{}, draw.Over)
	}
}

// roundMask returns the alpha of a w by h box with round corners of radius
// rad.
func roundMask(w, h int, rad float64) *image.Alpha {
	fw, fh, q := float32(w), float32(h), float32(rad)
	// k places the control points of a cubic curve close to a quarter
	// circle.
	k := q * 0.4477

	z := vector.NewRasterizer(w, h)
	z.MoveTo(q, 0)
	z.LineTo(fw-q, 0)
	z.CubeTo(fw-k, 0, fw, k, fw, q)
	z.LineTo(fw, fh-q)
	z.CubeTo(fw, fh-k, fw-k, fh, fw-q, fh)
	z.LineTo(q, fh)
	z.CubeTo(k, fh, 0, fh-k, 0, fh-q)
	z.LineTo(0, q)
	z.CubeTo(0, k, k, 0, q, 0)
	z.ClosePath()

	m := image.NewAlpha(image.Rect(0, 0, w, h))
	z.Draw(m, m.Bounds(), image.Opaque, image.Point{})

	return m
}

// Flow draws boxes from left to right with arrows between them: the steps
// of a tool. Each step is one or more boxes, one under the other. The step
// at hi is in the title color.
func Flow(steps [][]string, hi int) preview.Art {
	return func(c *preview.Canvas, box image.Rectangle) {
		n := float64(len(steps))
		gap := 40 * c.Scale
		bw := (float64(box.Dx()) - gap*(n-1)) / n
		bh := 96 * c.Scale
		cy := float64(box.Min.Y) + float64(box.Dy())/2

		for i, step := range steps {
			x := float64(box.Min.X) + float64(i)*(bw+gap)
			fill, text := paper, ink

			if i == hi {
				fill = c.Palette.Title
			}

			total := float64(len(step))*bh + float64(len(step)-1)*bh*0.3
			for j, s := range step {
				y := cy - total/2 + float64(j)*bh*1.3
				r := image.Rect(int(x), int(y), int(x+bw), int(y+bh))
				c.Box(r, 14*c.Scale, fill, 6)
				c.TextIn(s, r.Inset(int(10*c.Scale)), 2, preview.TextStyle{Size: 27, Ink: text})

				if i+1 < len(steps) {
					c.Arrow(
						x+bw+6*c.Scale,
						y+bh/2,
						x+bw+gap-6*c.Scale,
						cy,
						5*c.Scale,
						arrowInk,
					)
				}
			}
		}
	}
}

// Chip is a clue: a short text in a colored box, such as "House ✓".
type Chip struct {
	Text string
	Fill color.RGBA
}

// CardBack draws a face-down card with a "?", and a row of clue chips under
// it.
func CardBack(chips []Chip) preview.Art {
	return func(c *preview.Canvas, box image.Rectangle) {
		chipH := 0.0
		if len(chips) > 0 {
			chipH = 70 * c.Scale
		}

		h := (float64(box.Dy()) - chipH) * 0.96
		w := h * cardRatio
		cx := float64(box.Min.X) + float64(box.Dx())/2
		top := float64(box.Min.Y) + (float64(box.Dy())-chipH-h)/2
		drawBack(c, image.Rect(int(cx-w/2), int(top), int(cx+w/2), int(top+h)))

		if len(chips) == 0 {
			return
		}

		drawChips(c, chips, cx, top+h+chipH*0.62)
	}
}

// drawBack draws a card back in r: a frame and a "?".
func drawBack(c *preview.Canvas, r image.Rectangle) {
	rad := float64(r.Dx()) * 0.06
	c.Box(r, rad, backFill, 10)
	in := r.Inset(int(float64(r.Dx()) * 0.07))
	c.Box(in, rad*0.6, backInner, 0)
	c.Outline(in, rad*0.6, 3*c.Scale, backEdge)

	size := float64(r.Dy()) * 0.5 / c.Scale
	c.Text("?", float64(r.Min.X+r.Dx()/2), float64(r.Min.Y)+float64(r.Dy())*0.68, 0.5,
		preview.TextStyle{Size: size, Title: true, Ink: gold})
}

// drawChips draws the chips in a row with its middle at cx, cy.
func drawChips(c *preview.Canvas, chips []Chip, cx, cy float64) {
	st := preview.TextStyle{Size: 24, Ink: color.RGBA{0xff, 0xff, 0xff, 0xff}}
	gap := 12 * c.Scale

	total := -gap
	for _, ch := range chips {
		total += c.PillWidth(ch.Text, st) + gap
	}

	x := cx - total/2
	for _, ch := range chips {
		r := c.Pill(ch.Text, x, cy, 0, st, ch.Fill)
		x = float64(r.Max.X) + gap
	}
}

// CardGrid draws the cards upright in rows of cols.
func CardGrid(cards []image.Image, cols int) preview.Art {
	return func(c *preview.Canvas, box image.Rectangle) {
		c.Grid(cards, box, cols, cardRatio)
	}
}

// BoardCell is one spot of a bingo board.
type BoardCell struct {
	Text string
	// Free is a spot that starts marked.
	Free   bool
	Marked bool
}

// BoardStyle is the look of a bingo board: the colors of the board page.
type BoardStyle struct {
	// Cell, Ink and Edge are a spot: its fill, its text and its border.
	Cell, Ink, Edge color.RGBA
	// Mark, MarkInk and MarkEdge are a marked spot.
	Mark, MarkInk, MarkEdge color.RGBA
}

// PageBoardStyle returns the look of the board of the Bingo page in the
// default dark theme: the surface for a spot, and the primary container
// with a check for a marked spot.
func PageBoardStyle() (BoardStyle, error) {
	r, err := Roles()
	if err != nil {
		return BoardStyle{}, err
	}

	return BoardStyle{
		Cell:     r[theme.SurfaceContainerHigh],
		Ink:      r[theme.OnSurface],
		Edge:     r[theme.OutlineVariant],
		Mark:     r[theme.PrimaryContainer],
		MarkInk:  r[theme.OnPrimaryContainer],
		MarkEdge: r[theme.Primary],
	}, nil
}

// Board draws a bingo board as the Bingo page shows it: a grid of spots in
// the title font, a marked spot in the mark colors, and a check on a spot
// that a player marked.
func Board(cells []BoardCell, cols int, st BoardStyle) preview.Art {
	return func(c *preview.Canvas, box image.Rectangle) {
		rects := preview.GridCells(len(cells), box, cols, 1, 0.04)
		for i, cell := range cells {
			r := rects[i]
			rad := float64(r.Dx()) * 0.06
			fill, text, edge := st.Cell, st.Ink, st.Edge

			if cell.Marked {
				fill, text, edge = st.Mark, st.MarkInk, st.MarkEdge
			}

			c.Box(r, rad, edge, 0)
			c.Box(r.Inset(max(1, int(2*c.Scale))), rad, fill, 0)
			c.TextIn(cell.Text, r.Inset(int(float64(r.Dx())*0.09)), 4,
				preview.TextStyle{Size: float64(r.Dx()) * 0.2 / c.Scale, Title: true, Ink: text})

			if cell.Marked && !cell.Free {
				s := float64(r.Dx()) * 0.2 / c.Scale
				c.Text(
					"✓",
					float64(r.Max.X)-float64(r.Dx())*0.06,
					float64(r.Min.Y)+float64(r.Dx())*0.22,
					1,
					preview.TextStyle{Size: s, Ink: text},
				)
			}
		}
	}
}

// OneAway marks the cells of a board of cols columns so that it is one spot
// away from a bingo: all but one spot of a row, and a few spots elsewhere.
// A free spot is always marked. The marks depend only on the seed.
func OneAway(cells []BoardCell, cols int, seed uint64) []BoardCell {
	out := append([]BoardCell(nil), cells...)
	for i := range out {
		out[i].Marked = out[i].Free
	}

	rng := rand.New(rand.NewPCG(seed, seed^0x9e3779b97f4a7c15))
	rows := len(out) / cols

	for _, row := range rng.Perm(rows) {
		if markRow(out, cols, row, rng) {
			break
		}
	}

	for range len(out) / 6 {
		i := rng.IntN(len(out))
		if out[i].Marked {
			continue
		}

		out[i].Marked = true
		if Bingo(out, cols) {
			out[i].Marked = false
		}
	}

	return out
}

// Bingo reports whether a row, a column or a diagonal of the board is all
// marked.
func Bingo(cells []BoardCell, cols int) bool {
	rows := len(cells) / cols
	full := func(at func(int) int, n int) bool {
		for i := range n {
			if !cells[at(i)].Marked {
				return false
			}
		}

		return true
	}

	for r := range rows {
		if full(func(i int) int { return r*cols + i }, cols) {
			return true
		}
	}

	for x := range cols {
		if full(func(i int) int { return i*cols + x }, rows) {
			return true
		}
	}

	if rows != cols {
		return false
	}

	return full(func(i int) int { return i*cols + i }, cols) ||
		full(func(i int) int { return i*cols + cols - 1 - i }, cols)
}

// markRow marks all but one spot of a row, the gap being a spot that is not
// free. It undoes the marks and reports false if the row has no such spot
// or if the marks make a bingo in another line.
func markRow(cells []BoardCell, cols, row int, rng *rand.Rand) bool {
	var open []int

	for x := range cols {
		if !cells[row*cols+x].Free {
			open = append(open, x)
		}
	}

	if len(open) == 0 {
		return false
	}

	gap := open[rng.IntN(len(open))]
	before := append([]BoardCell(nil), cells[row*cols:row*cols+cols]...)

	for x := range cols {
		cells[row*cols+x].Marked = x != gap || cells[row*cols+x].Free
	}

	if Bingo(cells, cols) {
		copy(cells[row*cols:row*cols+cols], before)

		return false
	}

	return true
}
