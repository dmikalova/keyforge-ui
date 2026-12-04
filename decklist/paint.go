package decklist

import (
	"image"
	"image/color"
	"math"
	"strconv"
	"strings"
	"sync"

	"github.com/srwiley/rasterx"
	"golang.org/x/image/draw"
	"golang.org/x/image/math/fixed"

	kfui "github.com/dmikalova/keyforge-ui"
)

// fillRoundRect fills a rectangle with round corners of radius r.
func fillRoundRect(dst draw.Image, x0, y0, x1, y1, r float64, c color.Color) {
	fill(dst, c, func(f *rasterx.Filler) {
		rasterx.AddRoundRect(x0, y0, x1, y1, r, r, 0, rasterx.RoundGap, f)
	})
}

// fillPolygon fills the polygon of the points.
func fillPolygon(dst draw.Image, c color.Color, pts [][2]float64) {
	fill(dst, c, func(f *rasterx.Filler) {
		for i, pt := range pts {
			p := fixed.Point26_6{X: fixed.Int26_6(pt[0] * 64), Y: fixed.Int26_6(pt[1] * 64)}
			if i == 0 {
				f.Start(p)
			} else {
				f.Line(p)
			}
		}

		f.Stop(true)
	})
}

func fill(dst draw.Image, c color.Color, shape func(*rasterx.Filler)) {
	b := dst.Bounds()
	sc := rasterx.NewScannerGV(b.Dx(), b.Dy(), dst, b)
	f := rasterx.NewFiller(b.Dx(), b.Dy(), sc)
	f.SetColor(c)
	shape(f)
	f.Draw()
}

// fillVertical fills dst with a vertical gradient from top to bottom.
func fillVertical(dst *image.RGBA, top, bottom color.RGBA) {
	b := dst.Bounds()
	for y := range b.Dy() {
		c := mix(top, bottom, float64(y)/float64(max(b.Dy()-1, 1)))
		draw.Draw(dst, image.Rect(0, y, b.Dx(), y+1), image.NewUniform(c), image.Point{}, draw.Src)
	}
}

// mix returns a+(b-a)*t, opaque.
func mix(a, b color.RGBA, t float64) color.RGBA {
	m := func(x, y uint8) uint8 {
		return uint8(math.Round(float64(x) + (float64(y)-float64(x))*t))
	}

	return color.RGBA{m(a.R, b.R), m(a.G, b.G), m(a.B, b.B), 0xff}
}

// houseSeeds are the seed colors of the house themes by house slug.
var houseSeeds = sync.OnceValue(func() map[string]color.RGBA {
	out := map[string]color.RGBA{}

	cfg, err := kfui.ThemeConfig()
	if err != nil {
		return out
	}

	for _, t := range cfg.Themes {
		if c, ok := parseHex(t.Seed); ok {
			out[t.Name] = c
		}
	}

	return out
})

// houseColor returns the seed color of a house, or a neutral color for a
// house without a theme.
func houseColor(slug string) color.RGBA {
	if c, ok := houseSeeds()[slug]; ok {
		return c
	}

	return neutral
}

// houseInk returns the house color made dark enough for a rule on the
// parchment: a contrast of 3 or more, the minimum of a graphic.
func houseInk(slug string) color.RGBA {
	c := houseColor(slug)
	for range 20 {
		if contrast(c, paperBottom) >= 3 {
			return c
		}

		c = mix(c, dark, 0.15)
	}

	return c
}

// contrast is the WCAG contrast ratio of two colors.
func contrast(a, b color.RGBA) float64 {
	la, lb := luminance(a), luminance(b)

	return (max(la, lb) + 0.05) / (min(la, lb) + 0.05)
}

func luminance(c color.RGBA) float64 {
	ch := func(v uint8) float64 {
		s := float64(v) / 255
		if s <= 0.04045 {
			return s / 12.92
		}

		return math.Pow((s+0.055)/1.055, 2.4)
	}

	return 0.2126*ch(c.R) + 0.7152*ch(c.G) + 0.0722*ch(c.B)
}

// parseHex reads a #rrggbb color.
func parseHex(s string) (color.RGBA, bool) {
	h, ok := strings.CutPrefix(s, "#")
	if !ok || len(h) != 6 {
		return color.RGBA{}, false
	}

	v, err := strconv.ParseUint(h, 16, 32)
	if err != nil {
		return color.RGBA{}, false
	}

	return color.RGBA{uint8(v >> 16), uint8(v >> 8), uint8(v), 0xff}, true
}
