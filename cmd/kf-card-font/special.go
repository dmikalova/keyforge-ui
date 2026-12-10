package main

import (
	"fmt"

	"golang.org/x/text/unicode/norm"
)

// specials adds the letters without a canonical decomposition: the
// digraphs and ligatures, the letters with a stroke, eng, kra, the turned
// e and the turned E.
func (b *builder) specials() error {
	for _, r := range []rune{
		0x0132, 0x0133, 0x0140, 0x0149,
		0x01C4, 0x01C5, 0x01C6, 0x01C7, 0x01C8, 0x01C9,
		0x01CA, 0x01CB, 0x01CC, 0x01F1, 0x01F2, 0x01F3,
	} {
		if err := b.sequence(r); err != nil {
			return err
		}
	}

	f := b.f
	b.withBar(0x0126, "H", rect(35, 480, 545, 550))
	b.withBar(0x0127, "h", rect(20, 545, 275, 610))
	b.withBar(0x0166, "T", rect(140, 290, 385, 362))
	b.withBar(0x0167, "t", rect(15, 228, 300, 296))

	lDot := f.glyphs["periodcentered"].box
	b.push(&newGlyph{
		name:      "uni013F",
		code:      0x013F,
		width:     f.width["L"],
		kernLeft:  "L",
		kernRight: "L",
		comps: []comp{
			{name: "L"},
			{name: "periodcentered", x: 280 - (lDot.xMin+lDot.xMax)/2, y: 80},
		},
	})

	for _, e := range []struct {
		code       rune
		base, tail string
	}{{0x014A, "N", "uni0237"}, {0x014B, "n", "uni0237"}} {
		bb, tb := f.glyphs[e.base].box, f.glyphs[e.tail].box
		b.push(&newGlyph{
			name: fmt.Sprintf("uni%04X", e.code), code: e.code, width: f.width[e.base],
			comps:    []comp{{name: e.base}, {name: e.tail, x: bb.xMax - tb.xMax}},
			kernLeft: e.base, kernRight: e.base,
		})
	}

	k, x := f.glyphs["K"].box, f.glyphs["x"].box
	b.push(&newGlyph{
		name: "uni0138", code: 0x0138, width: f.width["K"] * 92 / 100,
		comps:     []comp{{name: "K", sx: 0.92, sy: float64(x.yMax) / float64(k.yMax)}},
		kernRight: "k",
	})

	e := f.glyphs["e"].box
	for _, r := range []rune{0x01DD, 0x0259} {
		b.push(&newGlyph{
			name: fmt.Sprintf("uni%04X", r), code: r, width: f.width["e"],
			comps: []comp{{name: "e", x: e.xMin + e.xMax, y: e.yMin + e.yMax, sx: -1, sy: -1}},
		})
	}

	b.push(&newGlyph{
		name: "uni018E", code: 0x018E, width: f.width["E"],
		comps: []comp{{name: "E", x: f.width["E"], sx: -1}},
	})

	return nil
}

// sequence makes r from the letters of its compatibility decomposition, set
// side by side, such as Ǆ from D and Ž.
func (b *builder) sequence(r rune) error {
	g := &newGlyph{name: fmt.Sprintf("uni%04X", r), code: r}

	for _, c := range norm.NFC.String(norm.NFKD.String(string(r))) {
		name, ok := b.f.cmap[c]
		if !ok {
			return fmt.Errorf("U+%04X: the font has no %c", r, c)
		}

		if g.kernRight == "" {
			g.kernRight = name
		}

		g.kernLeft = name
		g.comps = append(g.comps, comp{name: name, x: g.width})
		g.width += b.f.width[name]
	}

	b.push(g)

	return nil
}

// withBar makes a letter from base and a bar across it, as one simple
// glyph.
func (b *builder) withBar(r rune, base string, bar contour) {
	g := b.f.glyphs[base]
	b.push(&newGlyph{
		name: fmt.Sprintf("uni%04X", r), code: r, width: b.f.width[base],
		contours: append(append([]contour{}, g.contours...), bar),
		kernLeft: base, kernRight: base,
	})
}
