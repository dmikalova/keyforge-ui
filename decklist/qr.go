package decklist

import (
	"image"
	"math"
	"slices"
	"strings"

	"golang.org/x/image/vector"
	"rsc.io/qr"
)

// qrQuiet is the blank border, in modules, that a scanner needs.
const qrQuiet = 2

// finderSide is the side of a finder pattern, in modules.
const finderSide = 7

// The colors of the QR code: the dark of the name plate on the parchment of
// the panel. Every scanner reads a dark-on-light code.
var (
	qrBack = paperTop
	qrInk  = bannerFill
)

// drawQR draws text as a QR code that fills r. The caller fills r with qrBack. The
// modules join into round strokes, and the three finder patterns are round
// rings with a dot. A module can be a fraction of a pixel, so the code
// fills r the same way at every size.
func drawQR(dst *image.RGBA, r image.Rectangle, text string) error {
	// Capitals and level L make the smallest code: QR codes store capitals in
	// the compact alphanumeric mode, and a screen or a print needs little
	// error correction. The scheme and the host are not case sensitive, and
	// the deck site sends an upper case deck path to its lower case path.
	code, err := qr.Encode(strings.ToUpper(text), qr.L)
	if err != nil {
		return err
	}

	n := code.Size
	m := float32(min(r.Dx(), r.Dy())) / float32(n+2*qrQuiet)
	q := &qrPath{
		r: vector.NewRasterizer(r.Dx(), r.Dy()),
		m: m,
		x: (float32(r.Dx()) - m*float32(n)) / 2,
		y: (float32(r.Dy()) - m*float32(n)) / 2,
	}

	black := func(x, y int) bool {
		return x >= 0 && y >= 0 && x < n && y < n && !inFinder(x, y, n) && code.Black(x, y)
	}

	for y := range n {
		for x := range n {
			if !black(x, y) {
				continue
			}

			q.dot(float32(x)+0.5, float32(y)+0.5, 0.5)

			if black(x+1, y) {
				q.rect(float32(x)+0.5, float32(y), float32(x)+1.5, float32(y)+1)
			}

			if black(x, y+1) {
				q.rect(float32(x), float32(y)+0.5, float32(x)+1, float32(y)+1.5)
			}
		}
	}

	for _, f := range [][2]int{{0, 0}, {n - finderSide, 0}, {0, n - finderSide}} {
		q.finder(float32(f[0]), float32(f[1]))
	}

	q.r.Draw(dst, r, image.NewUniform(qrInk), image.Point{})

	return nil
}

// inFinder reports whether module x, y is in one of the finder patterns.
func inFinder(x, y, n int) bool {
	left, top := x < finderSide, y < finderSide
	right, bottom := x >= n-finderSide, y >= n-finderSide

	return (left && top) || (right && top) || (left && bottom)
}

// qrPath gathers the shapes of a QR code in module units.
type qrPath struct {
	r *vector.Rasterizer
	// m is the side of a module in pixels; x, y is the top left of the
	// code in the rasterizer.
	m, x, y float32
}

func (q *qrPath) pt(x, y float32) (float32, float32) { return q.x + x*q.m, q.y + y*q.m }

// rect adds a rectangle, clockwise.
func (q *qrPath) rect(x0, y0, x1, y1 float32) {
	q.r.MoveTo(q.pt(x0, y0))
	q.r.LineTo(q.pt(x1, y0))
	q.r.LineTo(q.pt(x1, y1))
	q.r.LineTo(q.pt(x0, y1))
	q.r.ClosePath()
}

// dot adds a circle of radius rad around cx, cy, clockwise.
func (q *qrPath) dot(cx, cy, rad float32) {
	q.round(cx-rad, cy-rad, cx+rad, cy+rad, rad, false)
}

// cornerSteps is the count of lines of a round corner.
const cornerSteps = 8

// round adds a rectangle with round corners of radius rad. Clockwise adds
// to the shape and counterclockwise (ccw) cuts a hole in it.
func (q *qrPath) round(x0, y0, x1, y1, rad float32, ccw bool) {
	corners := [4][3]float32{
		{x1 - rad, y0 + rad, -math.Pi / 2},
		{x1 - rad, y1 - rad, 0},
		{x0 + rad, y1 - rad, math.Pi / 2},
		{x0 + rad, y0 + rad, math.Pi},
	}

	pts := make([][2]float32, 0, 4*(cornerSteps+1))

	for _, c := range corners {
		for i := range cornerSteps + 1 {
			a := float64(c[2]) + float64(i)/cornerSteps*math.Pi/2
			pts = append(pts, [2]float32{
				c[0] + rad*float32(math.Cos(a)),
				c[1] + rad*float32(math.Sin(a)),
			})
		}
	}

	if ccw {
		slices.Reverse(pts)
	}

	q.r.MoveTo(q.pt(pts[0][0], pts[0][1]))

	for _, p := range pts[1:] {
		q.r.LineTo(q.pt(p[0], p[1]))
	}

	q.r.ClosePath()
}

// finder adds a finder pattern at module x, y: a round ring one module
// wide and a dot of three modules in it.
func (q *qrPath) finder(x, y float32) {
	const s = finderSide

	q.round(x, y, x+s, y+s, 2, false)
	q.round(x+1, y+1, x+s-1, y+s-1, 1.4, true)
	q.dot(x+s/2.0, y+s/2.0, 1.5)
}
