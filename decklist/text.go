package decklist

import (
	"image"
	"image/color"
	"strings"
	"sync"

	"github.com/dmikalova/mklv-ui/preview"
	"golang.org/x/image/font"
	"golang.org/x/image/font/opentype"
	"golang.org/x/image/font/sfnt"
	"golang.org/x/image/math/fixed"

	kfpreview "github.com/dmikalova/keyforge-ui/preview"
)

// fontSet is the fonts of the image: Teuton Fett for the deck name and the
// house names, and Inter for the rows. A text with a letter that Teuton
// Fett does not have falls back to Inter Bold. The fonts are shared. The
// faces are not safe for concurrent use, so each render has its own.
type fontSet struct {
	heading, bold, text *opentype.Font
	headingScale        float64
	// fallback are the fonts of a deck name in a script that Teuton Fett
	// and Inter do not have, such as Chinese.
	fallback []*opentype.Font

	faces map[faceKey]font.Face
}

type faceKey struct {
	f    *opentype.Font
	size float64
}

var sharedFonts = sync.OnceValues(func() (fontSet, error) {
	kf, err := kfpreview.Fonts()
	if err != nil {
		return fontSet{}, err
	}

	inter, err := preview.DefaultFonts()
	if err != nil {
		return fontSet{}, err
	}

	return fontSet{
		heading:      kf.Title,
		headingScale: kf.TitleScale,
		bold:         inter.Title,
		text:         inter.Text,
	}, nil
})

// newFonts returns the fonts with an empty face cache, for one render.
func newFonts(fallback ...*opentype.Font) (*fontSet, error) {
	fs, err := sharedFonts()
	if err != nil {
		return nil, err
	}

	fs.faces = map[faceKey]font.Face{}
	fs.fallback = fallback

	return &fs, nil
}

// face returns the face of f at size pixels, from the cache of the render.
func (fs *fontSet) face(f *opentype.Font, size float64) font.Face {
	k := faceKey{f, float64(int(size*4)) / 4}

	if face, ok := fs.faces[k]; ok {
		return face
	}

	face, err := opentype.NewFace(f, &opentype.FaceOptions{
		Size: k.size, DPI: 72, Hinting: font.HintingNone,
	})
	if err != nil {
		// NewFace fails only on a bad size, and every size here is above 0.
		panic(err)
	}

	fs.faces[k] = face

	return face
}

// headingFont returns the font of a heading with its scale: Teuton Fett,
// else Inter Bold, else the first fallback font that has every letter of s.
// It returns nil if no font has them all.
func (fs *fontSet) headingFont(s string) (*opentype.Font, float64) {
	if covers(fs.heading, s) {
		return fs.heading, fs.headingScale
	}

	for _, f := range append([]*opentype.Font{fs.bold}, fs.fallback...) {
		if covers(f, s) {
			return f, 1
		}
	}

	return nil, 1
}

// covers reports whether f has a glyph for every letter of s.
func covers(f *opentype.Font, s string) bool {
	var buf sfnt.Buffer

	for _, r := range s {
		if r == ' ' {
			continue
		}

		if i, err := f.GlyphIndex(&buf, r); err != nil || i == 0 {
			return false
		}
	}

	return true
}

// fitted is a text in a face that fits a width.
type fitted struct {
	face font.Face
	text string
}

// fit returns s in f at the largest size from size down to minSize that
// fits width pixels. If s does not fit at minSize, it cuts s and ends it
// with an ellipsis.
func (fs *fontSet) fit(f *opentype.Font, s string, size, minSize float64, width int) fitted {
	for sz := size; ; sz *= 0.95 {
		sz = max(sz, minSize)

		face := fs.face(f, sz)
		if measure(face, s) <= width {
			return fitted{face, s}
		}

		if sz <= minSize {
			return fitted{face, cut(face, s, width)}
		}
	}
}

// cut returns the longest start of s, with an ellipsis, that fits width.
func cut(face font.Face, s string, width int) string {
	r := []rune(s)
	for n := len(r) - 1; n > 0; n-- {
		t := strings.TrimRight(string(r[:n]), " ,.-") + "…"
		if measure(face, t) <= width {
			return t
		}
	}

	return "…"
}

func measure(face font.Face, s string) int { return font.MeasureString(face, s).Ceil() }

// drawText draws s with its baseline at y.
func drawText(dst *image.RGBA, face font.Face, s string, x, y int, c color.RGBA) {
	d := font.Drawer{Dst: dst, Src: image.NewUniform(c), Face: face, Dot: fixed.P(x, y)}
	d.DrawString(s)
}

// capHeight is the height of a capital letter of face, for centering a
// line on an icon.
func capHeight(face font.Face) int {
	b, _, ok := face.GlyphBounds('H')
	if !ok {
		return face.Metrics().Ascent.Ceil() * 7 / 10
	}

	return (-b.Min.Y).Ceil()
}
