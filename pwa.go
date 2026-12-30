package kfui

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"io"
	"math"
	"regexp"
	"strconv"
	"sync"

	"github.com/dmikalova/mklv-ui/theme"
	"github.com/srwiley/oksvg"
	"github.com/srwiley/rasterx"
)

func defaultDark() (theme.Theme, error) {
	b, err := Themes()
	if err != nil {
		return theme.Theme{}, err
	}

	def := b.Config().Default
	for _, t := range b.Themes() {
		if t.Name == def && t.Mode == theme.Dark {
			return t, nil
		}
	}

	return theme.Theme{}, fmt.Errorf("kfui: no dark %q theme", def)
}

var iconCache sync.Map

// pwaIconPNG draws the MKLV key in the colors of the default dark theme. A
// maskable icon has the color of the key background all around, so a
// launcher can crop it.
func pwaIconPNG(size int, maskable bool) ([]byte, error) {
	key := fmt.Sprintf("%d-%t", size, maskable)
	if b, ok := iconCache.Load(key); ok {
		return b.([]byte), nil
	}

	b, err := drawIcon(size, maskable)
	if err != nil {
		return nil, err
	}

	iconCache.Store(key, b)

	return b, nil
}

func drawIcon(size int, maskable bool) ([]byte, error) {
	bundle, err := Themes()
	if err != nil {
		return nil, err
	}

	dark, err := defaultDark()
	if err != nil {
		return nil, err
	}

	f, err := bundle.FS().Open("favicon/" + dark.Name + "-" + string(theme.Dark) + ".svg")
	if err != nil {
		return nil, fmt.Errorf("kfui: favicon: %w", err)
	}

	defer func() { _ = f.Close() }()

	svg, err := io.ReadAll(f)
	if err != nil {
		return nil, err
	}

	img := image.NewRGBA(image.Rect(0, 0, size, size))
	box := float64(size)

	// The mark covers the whole icon, or the middle of a maskable one.
	pad := 0.0
	if maskable {
		pad = box * (maskInset + 0.05)
	}

	icon, err := oksvg.ReadIconStream(
		bytes.NewReader(scaleLengths(svg, (box-2*pad)/faviconViewBox)), oksvg.IgnoreErrorMode)
	if err != nil {
		return nil, fmt.Errorf("kfui: favicon: %w", err)
	}

	if maskable {
		bg, err := parseHex(dark.Colors[theme.PrimaryContainer])
		if err != nil {
			return nil, err
		}

		for i := 0; i < len(img.Pix); i += 4 {
			img.Pix[i], img.Pix[i+1], img.Pix[i+2], img.Pix[i+3] = bg.R, bg.G, bg.B, 0xff
		}

	}

	icon.SetTarget(pad, pad, box-2*pad, box-2*pad)

	icon.Draw(rasterx.NewDasher(size, size, rasterx.NewScannerGV(size, size, img, img.Bounds())), 1)

	if !maskable {
		roundCorners(img, faviconRadius/faviconViewBox*box)
	}

	var out bytes.Buffer
	if err := png.Encode(&out, img); err != nil {
		return nil, err
	}

	return out.Bytes(), nil
}

// parseHex reads a #rrggbb color.
func parseHex(s string) (color.RGBA, error) {
	var c color.RGBA

	if len(s) != 7 || s[0] != '#' {
		return c, fmt.Errorf("kfui: color %q is not #rrggbb", s)
	}

	v, err := strconv.ParseUint(s[1:], 16, 32)
	if err != nil {
		return c, fmt.Errorf("kfui: color %q: %w", s, err)
	}

	return color.RGBA{R: uint8(v >> 16), G: uint8(v >> 8), B: uint8(v), A: 0xff}, nil
}

// faviconViewBox is the side of the view box of the favicon template.
const faviconViewBox = 32

// lengthAttr matches the stroke width and the corner radius of the favicon.
var lengthAttr = regexp.MustCompile(`\b(stroke-width|rx|ry)="([0-9.]+)"`)

// scaleLengths multiplies the stroke widths and the corner radii of svg by k.
// oksvg scales the path coordinates to the target size but not these two, so
// at 512 pixels the key would be a thin outline with square corners.
func scaleLengths(svg []byte, k float64) []byte {
	return lengthAttr.ReplaceAllFunc(svg, func(m []byte) []byte {
		p := lengthAttr.FindSubmatch(m)

		v, err := strconv.ParseFloat(string(p[2]), 64)
		if err != nil {
			return m
		}

		return []byte(fmt.Sprintf(`%s="%.3f"`, p[1], v*k))
	})
}

// faviconRadius is the corner radius of the favicon tile, in view box units.
const faviconRadius = 7.0

// roundCorners makes the corners of img transparent outside a circle of
// radius r, with a soft edge. oksvg does not draw the rx of a rect.
func roundCorners(img *image.RGBA, r float64) {
	b := img.Bounds()
	w, h := float64(b.Dx()), float64(b.Dy())

	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			px, py := float64(x)+0.5, float64(y)+0.5

			// The distance to the corner circle, in the four corners only.
			cx, cy := px, py
			corner := 0

			switch {
			case px < r:
				cx, corner = r, corner+1
			case px > w-r:
				cx, corner = w-r, corner+1
			}

			switch {
			case py < r:
				cy, corner = r, corner+1
			case py > h-r:
				cy, corner = h-r, corner+1
			}

			// Only a pixel in a corner square has both a cx and a cy moved.
			if corner < 2 {
				continue
			}

			cover := math.Min(1, math.Max(0, r-math.Hypot(px-cx, py-cy)+0.5))
			if cover >= 1 {
				continue
			}

			c := img.RGBAAt(x, y)
			img.SetRGBA(x, y, color.RGBA{
				R: uint8(float64(c.R) * cover), G: uint8(float64(c.G) * cover),
				B: uint8(float64(c.B) * cover), A: uint8(float64(c.A) * cover),
			})
		}
	}
}

// drawGlyph draws svg, an icon in a 24-unit view box, in the middle of a
// round-cornered tile of the color bg.
func drawGlyph(svg []byte, size int, bg string) ([]byte, error) {
	fill, err := parseHex(bg)
	if err != nil {
		return nil, err
	}

	box := float64(size)
	pad := box * 0.24
	side := box - 2*pad

	icon, err := oksvg.ReadIconStream(
		bytes.NewReader(scaleLengths(svg, side/24)),
		oksvg.IgnoreErrorMode,
	)
	if err != nil {
		return nil, fmt.Errorf("kfui: glyph: %w", err)
	}

	img := image.NewRGBA(image.Rect(0, 0, size, size))
	for i := 0; i < len(img.Pix); i += 4 {
		img.Pix[i], img.Pix[i+1], img.Pix[i+2], img.Pix[i+3] = fill.R, fill.G, fill.B, 0xff
	}

	icon.SetTarget(pad, pad, side, side)
	icon.Draw(rasterx.NewDasher(size, size, rasterx.NewScannerGV(size, size, img, img.Bounds())), 1)
	roundCorners(img, faviconRadius/faviconViewBox*box)

	var out bytes.Buffer
	if err := png.Encode(&out, img); err != nil {
		return nil, err
	}

	return out.Bytes(), nil
}
