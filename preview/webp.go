package kfpreview

import (
	"bytes"
	"fmt"
	"image"
	"image/color"

	"github.com/dmikalova/mklv-ui/preview"
	"github.com/gen2brain/webp"
)

// qualities are the WebP qualities that LossyWebP tries, best first.
var qualities = []int{85, 80, 75, 70, 60, 50, 40}

// The WebP methods: 0 is the fastest encode and 6 the smallest file.
const (
	// MethodLive is for an image that a site encodes on a request, such as
	// a live tile.
	MethodLive = 4
	// MethodStatic is for an image that a command encodes once.
	MethodStatic = 6
)

// SplitWebP turns a layer into a lossy WebP of its colors, at most limit
// bytes, and a lossless WebP of its alpha. A page shows the picture with
// the mask as its CSS mask: the alpha alone packs much smaller.
func SplitWebP(layer *image.RGBA, limit, method int) (img, mask []byte, err error) {
	colors, alpha := split(layer)

	img, err = LossyWebP(colors, limit, method)
	if err != nil {
		return nil, nil, err
	}

	var buf bytes.Buffer
	if err := webp.Encode(&buf, alpha, webp.Options{Lossless: true, Method: method}); err != nil {
		return nil, nil, fmt.Errorf("encode the mask: %w", err)
	}

	return img, buf.Bytes(), nil
}

// split returns the full colors of the premultiplied layer, opaque, and its
// alpha as a black image with that alpha.
func split(layer *image.RGBA) (colors *image.RGBA, alpha *image.NRGBA) {
	b := layer.Bounds()
	colors = image.NewRGBA(b)
	alpha = image.NewNRGBA(b)

	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			c := layer.RGBAAt(x, y)
			alpha.SetNRGBA(x, y, color.NRGBA{A: c.A})

			if c.A == 0 {
				colors.SetRGBA(x, y, color.RGBA{A: 0xff})

				continue
			}

			un := func(v uint8) uint8 { return uint8(min(255, int(v)*255/int(c.A))) }
			colors.SetRGBA(x, y, color.RGBA{un(c.R), un(c.G), un(c.B), 0xff})
		}
	}

	return colors, alpha
}

// LossyWebP encodes img as a lossy WebP at the best quality under limit
// bytes.
func LossyWebP(img image.Image, limit, method int) ([]byte, error) {
	var buf bytes.Buffer

	for _, q := range qualities {
		buf.Reset()

		if err := webp.Encode(&buf, img, webp.Options{Quality: q, Method: method}); err != nil {
			return nil, fmt.Errorf("encode the webp: %w", err)
		}

		if buf.Len() <= limit {
			return buf.Bytes(), nil
		}
	}

	return nil, fmt.Errorf("%d bytes at the lowest quality: %w", buf.Len(), preview.ErrTooLarge)
}
