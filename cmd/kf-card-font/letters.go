package main

import (
	"fmt"
	"slices"
	"sort"
	"unicode"

	"golang.org/x/text/unicode/norm"
)

// place is where a mark goes on its base letter.
type place int

const (
	above place = iota
	below
	cedilla
	ogonek
	hornPlace
)

// markSpec is the spacing glyph of a combining mark and its place.
type markSpec struct {
	glyph string
	place place
}

// marks maps each combining mark that the tool can draw to a glyph.
var marks = map[rune]markSpec{
	0x0300: {"grave", above},
	0x0301: {"acute", above},
	0x0302: {"circumflex", above},
	0x0303: {"tilde", above},
	0x0304: {"macron", above},
	0x0306: {"breve", above},
	0x0307: {"dotaccent", above},
	0x0308: {"dieresis", above},
	0x0309: {"hookabove", above},
	0x030A: {"ring", above},
	0x030B: {"hungarumlaut", above},
	0x030C: {"caron", above},
	0x030F: {"dblgrave", above},
	0x0311: {"breveinverted", above},
	0x031B: {"horn", hornPlace},
	0x0323: {"dotaccent", below},
	0x0324: {"dieresis", below},
	0x0325: {"ring", below},
	0x0327: {"cedilla", cedilla},
	0x0328: {"ogonek", ogonek},
	0x032D: {"circumflex", below},
	0x032E: {"breve", below},
	0x0330: {"tilde", below},
	0x0331: {"macron", below},
}

// Vertical gaps between a base and its marks, in font units.
const (
	stackGap = 24
	belowGap = 40
	sideGap  = 20
)

// builder makes the new glyphs.
type builder struct {
	f      *font
	glyphs []*newGlyph
	// anchor is the x of the attachment point of a spacing mark, from the
	// composites of the source font.
	anchor map[string]int
	skip   []string
}

func newBuilder(f *font) *builder {
	b := &builder{f: f, anchor: map[string]int{}}
	b.learnAnchors()

	return b
}

// learnAnchors sets the anchor of each mark from the source composites of
// a base and the mark: the top anchor of the base less the offset of the
// mark. It takes the median of the composites.
func (b *builder) learnAnchors() {
	samples := map[string][]int{}

	for _, g := range b.f.glyphs {
		if len(g.comps) != 2 || g.comps[0].x != 0 || g.comps[1].y != 0 {
			continue
		}

		top, ok := b.f.top[g.comps[0].name]
		if !ok {
			continue
		}

		m := g.comps[1].name
		samples[m] = append(samples[m], top-g.comps[1].x)
	}

	for m, s := range samples {
		slices.Sort(s)
		b.anchor[m] = s[len(s)/2]
	}
}

// markAnchor returns the anchor of a mark, else the middle of its box.
func (b *builder) markAnchor(m string) int {
	if a, ok := b.anchor[m]; ok {
		return a
	}

	bx := b.f.glyphs[m].box

	return (bx.xMin + bx.xMax) / 2
}

// topX returns the x where a mark above a base goes: the top anchor of the
// mark feature, else the middle of the box. The anchor of Æ is over its E,
// but a mark on Æ goes over the middle, as on Ǣ and Ǽ in other fonts.
func (b *builder) topX(base string) int {
	if x, ok := b.f.top[base]; ok && base != "AE" {
		return x
	}

	bx := b.f.glyphs[base].box

	return (bx.xMin + bx.xMax) / 2
}

func (b *builder) has(name string) bool {
	_, ok := b.f.glyphs[name]

	return ok
}

// push adds g to the font data and to the list of new glyphs.
func (b *builder) push(g *newGlyph) {
	b.f.add(g)
	b.glyphs = append(b.glyphs, g)
}

// helpers adds the glyphs that the letters use but the source font does
// not have: the dotless j, the Vietnamese hook above and horn, the double
// grave and the inverted breve.
func (b *builder) helpers() {
	j := b.f.glyphs["j"]
	b.push(&newGlyph{
		name: "uni0237", code: 0x0237, contours: withoutDot(j, 500),
		width: b.f.width["j"], kernLeft: "j", kernRight: "j",
	})

	b.push(
		&newGlyph{
			name:     "hookabove",
			contours: []contour{hookAbove(vec{95, 632}, 36, 46, 34)},
			width:    200,
		},
	)
	b.push(
		&newGlyph{
			name:     "hookabove.case",
			contours: []contour{hookAbove(vec{95, 784}, 30, 42, 22)},
			width:    200,
		},
	)
	b.push(&newGlyph{name: "horn", contours: []contour{horn(44, 40, 50)}, width: 140})
	b.push(&newGlyph{name: "horn.case", contours: []contour{horn(50, 70, 54)}, width: 150})

	for _, s := range []string{"", ".case"} {
		g := b.f.glyphs["grave"+s].box
		step := (g.xMax - g.xMin) * 3 / 5
		b.push(&newGlyph{
			name:  "dblgrave" + s,
			comps: []comp{{name: "grave" + s}, {name: "grave" + s, x: step}},
			width: g.xMax + step + 30,
		})

		br := b.f.glyphs["breve"+s].box
		b.push(&newGlyph{
			name:  "breveinverted" + s,
			comps: []comp{{name: "breve" + s, y: br.yMin + br.yMax, sy: -1}},
			width: br.xMax + 30,
		})
	}
}

// useCase reports whether a base takes the tall marks of the capitals: a
// capital, or a small letter with an ascender.
func (b *builder) useCase(base string, r rune) bool {
	return unicode.IsUpper(r) || unicode.IsTitle(r) || b.f.glyphs[base].box.yMax > 520
}

// markGlyph returns the glyph of mark m on a base, the .case glyph if the
// base takes it and the font has it.
func (b *builder) markGlyph(m string, tall bool) string {
	if tall && b.has(m+".case") {
		return m + ".case"
	}

	return m
}

// composeNFD makes the letter r from its canonical decomposition: a base
// letter and marks. It returns an error if the font lacks a part.
func (b *builder) composeNFD(r rune) (*newGlyph, error) {
	d := []rune(norm.NFD.String(string(r)))
	if len(d) < 2 {
		return nil, fmt.Errorf("no decomposition")
	}

	baseRune := d[0]
	base, ok := b.f.cmap[baseRune]

	if !ok {
		return nil, fmt.Errorf("no base %c", baseRune)
	}

	ms := make([]markSpec, 0, len(d)-1)

	for _, m := range d[1:] {
		s, ok := marks[m]
		if !ok {
			return nil, fmt.Errorf("no mark U+%04X", m)
		}

		ms = append(ms, s)
	}

	base = b.dotless(base, ms)
	g := &newGlyph{
		name: fmt.Sprintf("uni%04X", r), code: r,
		comps: []comp{{name: base}}, width: b.f.width[base],
		kernLeft: base, kernRight: base,
	}

	b.placeMarks(g, base, baseRune, ms)

	return g, nil
}

// dotless returns the dotless form of i and j when a mark goes above.
func (b *builder) dotless(base string, ms []markSpec) string {
	if !slices.ContainsFunc(ms, func(m markSpec) bool { return m.place == above }) {
		return base
	}

	switch base {
	case "i":
		return "dotlessi"
	case "j":
		return "uni0237"
	}

	return base
}

// placeMarks adds the components of the marks to g.
func (b *builder) placeMarks(g *newGlyph, base string, r rune, ms []markSpec) {
	tall := b.useCase(base, r)
	bb := b.f.glyphs[base].box
	prev := comp{}
	stackTop := bb.yMax

	for _, m := range ms {
		switch m.place {
		case above:
			name := b.markGlyph(m.glyph, tall)
			c := b.above(name, base, prev, stackTop)
			g.comps = append(g.comps, c)
			prev, stackTop = c, transform(b.f.glyphs[name].box, c).yMax
		case below:
			mb := b.f.glyphs[m.glyph].box
			x := (bb.xMin+bb.xMax)/2 - (mb.xMin+mb.xMax)/2 + belowShift(base)
			g.comps = append(g.comps, comp{name: m.glyph, x: x, y: -belowGap - mb.yMax})
		case cedilla, ogonek:
			g.comps = append(g.comps, b.attachBelow(m, base))
		case hornPlace:
			c := b.hornComp(base, tall)
			g.comps = append(g.comps, c)
			g.width = max(g.width, transform(b.f.glyphs[c.name].box, c).xMax+sideGap)
			g.kernLeft = ""
		}
	}
}

// above returns the component of a mark above the base. The first mark
// sits where the font puts it. The next marks stack on it, except an acute,
// a grave or a hook after a circumflex, which go at its right side, as in
// Vietnamese.
func (b *builder) above(name, base string, prev comp, stackTop int) comp {
	mb := b.f.glyphs[name].box
	c := comp{name: name, x: b.topX(base) - b.markAnchor(name)}

	if prev.name == "" {
		// A small letter with an ascender and no .case mark: lift the mark
		// over the ascender.
		c.y = max(0, b.f.glyphs[base].box.yMax+stackGap-mb.yMin)

		return c
	}

	pb := transform(b.f.glyphs[prev.name].box, prev)

	if isCircumflex(prev.name) && isSideMark(name) {
		c.x = pb.xMax - sideGap - mb.xMin
		c.y = (pb.yMin+pb.yMax)/2 - mb.yMin

		return c
	}

	c.y = stackTop + stackGap - mb.yMin

	return c
}

func isCircumflex(n string) bool { return n == "circumflex" || n == "circumflex.case" }

func isSideMark(n string) bool {
	return slices.Contains([]string{
		"acute", "acute.case", "grave", "grave.case", "hookabove", "hookabove.case",
	}, n)
}

// belowShift moves a mark below y to the right of its descender.
func belowShift(base string) int {
	if base == "y" {
		return 90
	}

	return 0
}

// attachBelow returns the component of a cedilla or an ogonek. A cedilla
// goes at the middle of the base. An ogonek ends at the right side of the
// base, as on Ę and Ų of the font.
func (b *builder) attachBelow(m markSpec, base string) comp {
	bb := b.f.glyphs[base].box
	mb := b.f.glyphs[m.glyph].box

	if m.place == cedilla {
		return comp{name: m.glyph, x: (bb.xMin+bb.xMax)/2 - b.markAnchor(m.glyph)}
	}

	return comp{name: m.glyph, x: (bb.xMin+bb.xMax)/2 + (bb.xMax-bb.xMin)/5 - (mb.xMin+mb.xMax)/2}
}

// hornComp returns the horn at the top right of O, o, U or u.
func (b *builder) hornComp(base string, tall bool) comp {
	bb := b.f.glyphs[base].box
	name := "horn"

	if tall {
		name = "horn.case"
	}

	switch base {
	case "O", "o":
		return comp{name: name, x: bb.xMax - 24, y: bb.yMax * 7 / 8}
	default:
		return comp{name: name, x: bb.xMax - 30, y: bb.yMax - 30}
	}
}

// ranges are the blocks of the letters to add.
var ranges = [][2]rune{{0x00C0, 0x024F}, {0x1E00, 0x1EFF}}

// composeAll adds each letter of ranges that the font lacks and that has a
// canonical decomposition into parts that the font has. It records the
// rest in skip.
func (b *builder) composeAll() {
	for _, rg := range ranges {
		for r := rg[0]; r <= rg[1]; r++ {
			if _, ok := b.f.cmap[r]; ok || !unicode.IsLetter(r) {
				continue
			}

			g, err := b.composeNFD(r)
			if err != nil {
				b.skip = append(b.skip, fmt.Sprintf("U+%04X %c: %v", r, r, err))

				continue
			}

			b.push(g)
		}
	}
}

// sorted returns the new glyphs with a code point, by code point.
func (b *builder) sorted() []*newGlyph {
	var out []*newGlyph

	for _, g := range b.glyphs {
		if g.code != 0 {
			out = append(out, g)
		}
	}

	sort.Slice(out, func(i, j int) bool { return out[i].code < out[j].code })

	return out
}
