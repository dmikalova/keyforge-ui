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

// Step is one box of a flow: a name and its icon. A step without an icon
// shows its name only.
type Step struct {
	Text string
	Icon image.Image
}

// Flow draws the rows of steps from the top down, with an arrow from each
// box to each box of the next row. Each box has its icon above its name.
// The boxes of the row hi have the title color.
func Flow(rows [][]Step, hi int) preview.Art {
	return func(c *preview.Canvas, box image.Rectangle) {
		n := float64(len(rows))
		cols := 1.0
		for _, r := range rows {
			cols = math.Max(cols, float64(len(r)))
		}

		gap := 44 * c.Scale
		hgap := 16 * c.Scale
		bh := math.Min(118*c.Scale, (float64(box.Dy())-gap*(n-1))/n)
		bw := math.Min(190*c.Scale, (float64(box.Dx())-hgap*(cols-1))/cols)
		top := float64(box.Min.Y) + (float64(box.Dy())-(n*bh+(n-1)*gap))/2

		rects := make([][]image.Rectangle, len(rows))
		for i, row := range rows {
			w := float64(len(row))*bw + float64(len(row)-1)*hgap
			x := float64(box.Min.X) + (float64(box.Dx())-w)/2
			y := top + float64(i)*(bh+gap)

			for j := range row {
				x0 := x + float64(j)*(bw+hgap)
				rects[i] = append(rects[i], image.Rect(int(x0), int(y), int(x0+bw), int(y+bh)))
			}
		}

		for i := 0; i+1 < len(rects); i++ {
			for _, a := range rects[i] {
				for _, b := range rects[i+1] {
					c.Arrow(
						float64(a.Min.X+a.Max.X)/2,
						float64(a.Max.Y)+6*c.Scale,
						float64(b.Min.X+b.Max.X)/2,
						float64(b.Min.Y)-6*c.Scale,
						5*c.Scale,
						arrowInk,
					)
				}
			}
		}

		for i, row := range rows {
			fill := paper
			if i == hi {
				fill = c.Palette.Title
			}

			for j, st := range row {
				drawStep(c, rects[i][j], st, fill)
			}
		}
	}
}

// drawStep draws one box of a flow: the icon at the top and the name under
// it, or the name alone.
func drawStep(c *preview.Canvas, r image.Rectangle, st Step, fill color.RGBA) {
	c.Box(r, 14*c.Scale, fill, 6)

	pad := int(10 * c.Scale)
	text := r.Inset(pad)

	if st.Icon != nil {
		size := int(44 * c.Scale)
		x := (r.Min.X + r.Max.X - size) / 2
		y := r.Min.Y + pad
		c.Image(st.Icon, image.Rect(x, y, x+size, y+size))
		text.Min.Y = y + size + int(4*c.Scale)
	}

	c.TextIn(st.Text, text, 2, preview.TextStyle{Size: 22, Ink: ink})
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

// The torn edge of TornPicture, as fractions of the short side of the
// picture.
const (
	// tornDepth is the deepest tear into the picture.
	tornDepth = 0.07
	// tornStep sets the widest wave of the edge: 8 steps.
	tornStep = 0.02
	// tornBurn is the width of the dark band along the edge.
	tornBurn = 0.12
)

// tornBurnDark is how dark the outer line of the burn band gets: 0 keeps
// the color, 1 is black.
const tornBurnDark = 0.9

// tornGrain is the weight of each finer octave of the tear over the one
// before it. A high value gives the chipped edge of the Local groups map.
const tornGrain = 0.72

// TornPicture draws one image as large as fits, as Picture does, with torn
// paper edges: a jagged clear cut on each side and a dark band inside it,
// as the map of the Local groups tile has. The tear is the same on each run.
func TornPicture(img image.Image) preview.Art {
	return func(c *preview.Canvas, box image.Rectangle) {
		r := box.Inset(int(10 * c.Scale))
		b := img.Bounds()
		s := math.Min(float64(r.Dx())/float64(b.Dx()), float64(r.Dy())/float64(b.Dy()))
		w, h := int(float64(b.Dx())*s), int(float64(b.Dy())*s)

		if w <= 0 || h <= 0 {
			return
		}

		scaled := image.NewRGBA(image.Rect(0, 0, w, h))
		draw.CatmullRom.Scale(scaled, scaled.Bounds(), img, b, draw.Src, nil)
		tear(scaled)

		x, y := r.Min.X+(r.Dx()-w)/2, r.Min.Y+(r.Dy()-h)/2
		draw.Draw(c.Dst, image.Rect(x, y, x+w, y+h), scaled, image.Point{}, draw.Over)
	}
}

// tornBurn is the color that the burn band of TornPicture blends to: the
// charred edge of the paper.
var tornBurnColor = [3]float64{0, 0, 0}

// tear cuts the torn edges into m and burns the band inside them. The burn
// follows a blur of the cut, so it has no lines, and a soft noise makes it
// wider in some places, as on scorched parchment. The colors stay
// premultiplied, so a clear pixel is all zero.
func tear(m *image.RGBA) {
	w, h := m.Bounds().Dx(), m.Bounds().Dy()
	short := float64(min(w, h))
	rng := rand.New(rand.NewPCG(7, 11))
	top, bottom := tornEdge(rng, w, short), tornEdge(rng, w, short)
	left, right := tornEdge(rng, h, short), tornEdge(rng, h, short)

	inside := make([]float64, w*h)
	edge := make([]float64, w*h)

	for py := range h {
		for px := range w {
			d := min(
				float64(px)-left[py], float64(w-1-px)-right[py],
				float64(py)-top[px], float64(h-1-py)-bottom[px],
			)
			// Soften the cut over one pixel.
			inside[py*w+px] = max(0, min(d, 1))
		}
	}

	copy(edge, inside)
	r := max(1, int(tornBurn*short/2))

	for range 3 {
		boxBlur(edge, w, h, r)
	}

	spots := valueNoise(rng, w, h, max(8, int(short/5)))

	for py := range h {
		for px := range w {
			j := py*w + px
			a := inside[j]
			i := m.PixOffset(px, py)

			if a == 0 {
				clear(m.Pix[i : i+4])

				continue
			}

			// The blur is 0.5 at the cut and 1 deep inside.
			t := max(0, min(1, (1-edge[j])*2*(0.55+0.9*spots[j])))
			t = tornBurnDark * t * t

			for k := range 3 {
				v := float64(m.Pix[i+k])
				m.Pix[i+k] = uint8((v*(1-t) + tornBurnColor[k]*t) * a)
			}

			m.Pix[i+3] = uint8(float64(m.Pix[i+3]) * a)
		}
	}
}

// boxBlur blurs v, a w by h grid, with a box of radius r, in place: first
// the rows, then the columns. Three passes are close to a Gaussian blur.
func boxBlur(v []float64, w, h, r int) {
	tmp := make([]float64, max(w, h))
	line := func(get func(int) float64, set func(int, float64), n int) {
		for i := range n {
			tmp[i] = get(i)
		}

		sum := 0.0
		for i := -r; i <= r; i++ {
			sum += tmp[max(0, min(n-1, i))]
		}

		for i := range n {
			set(i, sum/float64(2*r+1))
			sum += tmp[min(n-1, i+r+1)] - tmp[max(0, i-r)]
		}
	}

	for y := range h {
		line(func(i int) float64 { return v[y*w+i] }, func(i int, x float64) { v[y*w+i] = x }, w)
	}

	for x := range w {
		line(func(i int) float64 { return v[i*w+x] }, func(i int, x2 float64) { v[i*w+x] = x2 }, h)
	}
}

// valueNoise returns smooth noise from 0 to 1 on a w by h grid, with
// knots every cell pixels.
func valueNoise(rng *rand.Rand, w, h, cell int) []float64 {
	kw, kh := w/cell+2, h/cell+2
	knots := make([]float64, kw*kh)

	for i := range knots {
		knots[i] = rng.Float64()
	}

	smooth := func(t float64) float64 { return t * t * (3 - 2*t) }
	out := make([]float64, w*h)

	for y := range h {
		ky, ty := y/cell, smooth(float64(y%cell)/float64(cell))
		for x := range w {
			kx, tx := x/cell, smooth(float64(x%cell)/float64(cell))
			a := knots[ky*kw+kx] + (knots[ky*kw+kx+1]-knots[ky*kw+kx])*tx
			b := knots[(ky+1)*kw+kx] + (knots[(ky+1)*kw+kx+1]-knots[(ky+1)*kw+kx])*tx
			out[y*w+x] = a + (b-a)*ty
		}
	}

	return out
}

// tornEdge returns the depth of the tear at each of n points along one
// side. It adds octaves of smooth noise, from wide waves to pixel grain,
// so the edge is uneven at each scale as torn paper is.
func tornEdge(rng *rand.Rand, n int, short float64) []float64 {
	depth := tornDepth * short
	out := make([]float64, n)
	total := 0.0

	for o, span := 0, max(4, int(tornStep*short*8)); span >= 1; o, span = o+1, span/2 {
		amp := math.Pow(tornGrain, float64(o))
		total += amp
		knots := make([]float64, n/span+2)

		for i := range knots {
			knots[i] = rng.Float64()
		}

		for i := range out {
			k, t := i/span, float64(i%span)/float64(span)
			// Smoothstep between two knots keeps the wide waves round.
			t = t * t * (3 - 2*t)
			out[i] += amp * (knots[k] + (knots[k+1]-knots[k])*t)
		}
	}

	for i := range out {
		out[i] = out[i] / total * depth
	}

	return out
}
