package decklist

import (
	_ "embed"
	"image"
	"image/color"
	"slices"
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
// house names, Ropa Sans for the card names and the labels, and Inter Bold
// for the numbers. A heading with a letter that Teuton Fett does not have
// falls back to Inter Bold. A text with a letter that Ropa Sans does not
// have falls back to Inter. The fonts are shared. The faces are not safe
// for concurrent use, so each render has its own.
type fontSet struct {
	heading, bold, text *opentype.Font
	headingScale        float64
	// card is Ropa Sans, the font of the type line of the printed cards.
	card      *opentype.Font
	cardScale float64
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

	card, err := opentype.Parse(ropaSans)
	if err != nil {
		return fontSet{}, err
	}

	return fontSet{
		heading:      kf.Title,
		headingScale: kf.TitleScale,
		bold:         inter.Title,
		text:         inter.Text,
		card:         card,
		cardScale:    cardScale,
	}, nil
})

// ropaSans is Ropa Sans Regular, cut to the Latin letters (docs/fonts.md).
//
//go:embed fonts/RopaSans-Regular-subset.ttf
var ropaSans []byte

// cardScale makes Ropa Sans, a narrow font with short lowercase letters, as
// large as Inter.
const cardScale = 1.12

// textFont returns the font of a card name or a label with its scale: Ropa
// Sans, else Inter if Ropa Sans does not have every letter of s.
func (fs *fontSet) textFont(s string) (*opentype.Font, float64) {
	if covers(fs.card, s) {
		return fs.card, fs.cardScale
	}

	return fs.text, 1
}

// fitText is fit in the font of textFont. size and minSize are Inter sizes.
func (fs *fontSet) fitText(s string, size, minSize float64, width int) fitted {
	f, scale := fs.textFont(s)

	return fs.fit(f, s, size*scale, minSize*scale, width)
}

// textFace is face in the font of textFont. size is an Inter size.
func (fs *fontSet) textFace(s string, size float64) font.Face {
	f, scale := fs.textFont(s)

	return fs.face(f, size*scale)
}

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

// wrap2 returns s in the font of textFont on one line or two, at the
// largest size from size down to minSize that fits width. At one size, one
// line comes before two. Two lines split s at a space, as even as they can
// be. If s does not fit on two lines at minSize, the second line is cut.
// size and minSize are Inter sizes.
func (fs *fontSet) wrap2(s string, size, minSize float64, width int) []fitted {
	f, scale := fs.textFont(s)
	words := strings.Fields(s)

	if len(words) == 0 {
		return nil
	}

	for sz := size; ; sz *= 0.95 {
		sz = max(sz, minSize)
		face := fs.face(f, sz*scale)

		if measure(face, s) <= width {
			return []fitted{{face, s}}
		}

		if a, b, ok := split2(face, words, width); ok {
			return []fitted{{face, a}, {face, b}}
		}

		if sz > minSize {
			continue
		}

		// The first line takes the most words that fit, and the rest is
		// cut.
		n := 1
		for n < len(words)-1 && measure(face, strings.Join(words[:n+1], " ")) <= width {
			n++
		}

		first := strings.Join(words[:n], " ")
		if n == len(words) || measure(face, first) > width {
			return []fitted{{face, cut(face, s, width)}}
		}

		return []fitted{{face, first}, {face, cut(face, strings.Join(words[n:], " "), width)}}
	}
}

// split2 splits words into two lines that fit width, with the shortest
// longer line. ok is false if no split fits.
func split2(face font.Face, words []string, width int) (a, b string, ok bool) {
	best := 0

	for i := 1; i < len(words); i++ {
		x, y := strings.Join(words[:i], " "), strings.Join(words[i:], " ")
		w := max(measure(face, x), measure(face, y))

		if w <= width && (!ok || w < best) {
			a, b, best, ok = x, y, w, true
		}
	}

	return a, b, ok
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

// span is a part of a text in one font.
type span struct {
	font  *opentype.Font
	scale float64
	text  string
	face  font.Face
}

// nameSpans splits a deck name into spans. If one font has every letter, it
// is one span in that font (headingFont). Else each letter takes the first
// font that has it, and a space stays in the span before it. ok is false if
// no font has a letter.
func (fs *fontSet) nameSpans(s string) ([]span, bool) {
	if f, scale := fs.headingFont(s); f != nil {
		return []span{{font: f, scale: scale, text: s}}, true
	}

	fonts := append([]*opentype.Font{fs.heading, fs.bold}, fs.fallback...)

	var (
		out []span
		buf sfnt.Buffer
	)

	for _, r := range s {
		if r == ' ' && len(out) > 0 {
			out[len(out)-1].text += " "

			continue
		}

		pick := -1

		for i, f := range fonts {
			if g, err := f.GlyphIndex(&buf, r); err == nil && g != 0 {
				pick = i

				break
			}
		}

		if pick < 0 {
			return nil, false
		}

		scale := 1.0
		if pick == 0 {
			scale = fs.headingScale
		}

		if n := len(out); n > 0 && out[n-1].font == fonts[pick] {
			out[n-1].text += string(r)
		} else {
			out = append(out, span{font: fonts[pick], scale: scale, text: string(r)})
		}
	}

	return out, true
}

// fitSpans sets the faces of the spans at the largest size from size down
// to minSize at which they fit width pixels, and returns their width. If
// they do not fit at minSize, it cuts letters from the end and ends the
// text with an ellipsis.
func (fs *fontSet) fitSpans(spans []span, size, minSize float64, width int) ([]span, int) {
	out := slices.Clone(spans)

	for sz := size; ; sz *= 0.95 {
		sz = max(sz, minSize)

		w := 0
		for i := range out {
			out[i].face = fs.face(out[i].font, sz*out[i].scale)
			w += measure(out[i].face, out[i].text)
		}

		if w <= width {
			return out, w
		}

		if sz <= minSize {
			break
		}
	}

	for w := spansWidth(out); w > width; w = spansWidth(out) {
		last := &out[len(out)-1]
		r := []rune(strings.TrimSuffix(last.text, "…"))

		if len(r) <= 1 {
			if len(out) == 1 {
				last.text = "…"

				return out, measure(last.face, last.text)
			}

			out = out[:len(out)-1]
			out[len(out)-1].text = strings.TrimSuffix(out[len(out)-1].text, "…") + "…"

			continue
		}

		last.text = strings.TrimRight(string(r[:len(r)-1]), " ,.-") + "…"
	}

	return out, spansWidth(out)
}

func spansWidth(spans []span) int {
	w := 0
	for _, s := range spans {
		w += measure(s.face, s.text)
	}

	return w
}
