package decklist

import (
	"bytes"
	_ "embed"
	"image"
	"image/color"
	"image/jpeg"
	"math"
	"sync"

	xdraw "golang.org/x/image/draw"
)

// textureJPEG is the grunge texture of the frame (the Winds of Exchange
// card back texture, 1600×1167).
//
//go:embed texture.jpg
var textureJPEG []byte

// The strength of the texture. The backdrop shows the texture in its own
// colors, a little darker. The parchment shows only its light and dark,
// weak enough to keep the contrast of the text. The parchment is lighter in
// the middle and darker at the edges.
const (
	backdropShade = 0.8
	paperGrain    = 0.08
	paperGlow     = 0.03
	paperVignette = 0.08
)

// textureImage is the decoded texture, or nil if it does not decode.
var textureImage = sync.OnceValue(func() image.Image {
	img, err := jpeg.Decode(bytes.NewReader(textureJPEG))
	if err != nil {
		return nil
	}

	return img
})

// texture returns the texture scaled to w×h, or nil.
func texture(w, h int) *image.RGBA {
	src := textureImage()
	if src == nil {
		return nil
	}

	dst := image.NewRGBA(image.Rect(0, 0, w, h))
	xdraw.ApproxBiLinear.Scale(dst, dst.Bounds(), src, src.Bounds(), xdraw.Src, nil)

	return dst
}

// luma returns the light of a pixel, from 0 to 1.
func luma(c color.RGBA) float64 {
	return (0.2126*float64(c.R) + 0.7152*float64(c.G) + 0.0722*float64(c.B)) / 255
}

// grain returns the light of each pixel of t as a deviation from the mean,
// from -1 to 1.
func grain(t *image.RGBA) []float64 {
	b := t.Bounds()
	out := make([]float64, b.Dx()*b.Dy())

	var sum, sq float64

	for i := range out {
		l := luma(t.RGBAAt(i%b.Dx(), i/b.Dx()))
		out[i] = l
		sum += l
		sq += l * l
	}

	n := float64(len(out))
	mean := sum / n
	sd := math.Sqrt(max(sq/n-mean*mean, 1e-9))

	for i, l := range out {
		out[i] = max(-1, min(1, (l-mean)/(2*sd)))
	}

	return out
}

// shade returns c with each channel times f, opaque.
func shade(c color.RGBA, f float64) color.RGBA {
	s := func(v uint8) uint8 { return uint8(max(0, min(255, math.Round(float64(v)*f)))) }

	return color.RGBA{s(c.R), s(c.G), s(c.B), 0xff}
}

// texturedBackdrop draws the texture on dst, a little darker. It returns
// false if there is no texture.
func texturedBackdrop(dst *image.RGBA, t *image.RGBA) bool {
	if t == nil {
		return false
	}

	b := dst.Bounds()
	for y := range b.Dy() {
		for x := range b.Dx() {
			dst.SetRGBA(x, y, shade(t.RGBAAt(x, y), backdropShade))
		}
	}

	return true
}

// texturePaper gives the parchment in dst the light and dark of the
// texture, and a glow in the middle that falls off to the edges.
func texturePaper(dst *image.RGBA, t *image.RGBA) {
	b := dst.Bounds()
	w, h := float64(b.Dx()), float64(b.Dy())

	var g []float64
	if t != nil {
		g = grain(t)
	}

	for y := range b.Dy() {
		dy := (float64(y) - h/2) / (h / 2)

		for x := range b.Dx() {
			dx := (float64(x) - w/2) / (w / 2)
			f := 1 + paperGlow - paperVignette*(dx*dx+dy*dy)/2

			if g != nil {
				f += paperGrain * g[y*b.Dx()+x]
			}

			dst.SetRGBA(x, y, shade(dst.RGBAAt(x, y), f))
		}
	}
}
