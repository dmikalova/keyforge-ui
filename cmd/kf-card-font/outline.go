package main

import (
	"math"
	"slices"
)

// vec is a point of a center line, in font units.
type vec struct{ x, y float64 }

// arc returns n+1 points of a circle arc from angle a0 to a1, in degrees.
func arc(c vec, r, a0, a1 float64, n int) []vec {
	out := make([]vec, 0, n+1)

	for i := range n + 1 {
		a := (a0 + (a1-a0)*float64(i)/float64(n)) * math.Pi / 180
		out = append(out, vec{c.x + r*math.Cos(a), c.y + r*math.Sin(a)})
	}

	return out
}

// stroke returns the outline of a stroke of width w along the center line
// path, with flat ends. All points are on the curve. The outline runs
// clockwise, the direction of a TrueType outer contour.
func stroke(path []vec, w float64) contour {
	left := make([]pt, 0, len(path))
	right := make([]pt, 0, len(path))

	for i, p := range path {
		a, b := path[max(i-1, 0)], path[min(i+1, len(path)-1)]
		dx, dy := b.x-a.x, b.y-a.y
		l := math.Hypot(dx, dy)
		nx, ny := -dy/l*w/2, dx/l*w/2
		left = append(left, pt{int(math.Round(p.x + nx)), int(math.Round(p.y + ny)), true})
		right = append(right, pt{int(math.Round(p.x - nx)), int(math.Round(p.y - ny)), true})
	}

	slices.Reverse(right)

	return clockwise(append(left, right...))
}

// clockwise returns c in the clockwise direction.
func clockwise(c contour) contour {
	area := 0

	for i, p := range c {
		q := c[(i+1)%len(c)]
		area += p.x*q.y - q.x*p.y
	}

	if area > 0 {
		c = slices.Clone(c)
		slices.Reverse(c)
	}

	return c
}

// rect returns a clockwise rectangle.
func rect(x0, y0, x1, y1 int) contour {
	return contour{{x0, y0, true}, {x0, y1, true}, {x1, y1, true}, {x1, y0, true}}
}

// hookAbove returns the hook above of Vietnamese: the top of a question
// mark, with its arc centered at c.
func hookAbove(c vec, r, w, tail float64) contour {
	path := arc(c, r, 160, -90, 16)

	return stroke(append(path, vec{c.x, c.y - r - tail}), w)
}

// horn returns the horn of Vietnamese Ơ and Ư. It starts at the origin,
// inside the stroke of the base letter, goes right and bends up.
func horn(r, rise, w float64) contour {
	path := []vec{{0, 0}}
	path = append(path, arc(vec{20, r}, r, -90, 0, 10)...)

	return stroke(append(path, vec{20 + r, r + rise}), w)
}

// withoutDot returns the contours of g without the ones above top, such as
// the dot of j.
func withoutDot(g *glyph, top int) []contour {
	var out []contour

	for _, c := range g.contours {
		low := slices.MinFunc(c, func(a, b pt) int { return a.y - b.y })
		if low.y <= top {
			out = append(out, c)
		}
	}

	return out
}
