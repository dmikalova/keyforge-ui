package decklist

import (
	"image"
	"image/color"

	"golang.org/x/image/draw"
	"rsc.io/qr"
)

// qrQuiet is the blank border, in modules, that a scanner needs.
const qrQuiet = 2

// drawQR draws text as a QR code on a white box at r. The modules are whole
// pixels, so the code stays sharp, and the code sits in the middle of r.
func drawQR(dst *image.RGBA, r image.Rectangle, text string) error {
	code, err := qr.Encode(text, qr.M)
	if err != nil {
		return err
	}

	n := code.Size + 2*qrQuiet
	m := max(min(r.Dx(), r.Dy())/n, 1)
	side := m * n
	x0 := r.Min.X + (r.Dx()-side)/2
	y0 := r.Min.Y + (r.Dy()-side)/2

	ink := image.NewUniform(color.RGBA{0x14, 0x12, 0x10, 0xff})

	for y := range code.Size {
		for x := range code.Size {
			if code.Black(x, y) {
				px := x0 + (x+qrQuiet)*m
				py := y0 + (y+qrQuiet)*m
				draw.Draw(dst, image.Rect(px, py, px+m, py+m), ink, image.Point{}, draw.Src)
			}
		}
	}

	return nil
}
