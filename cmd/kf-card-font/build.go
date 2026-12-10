package main

import (
	"fmt"
	"slices"
	"strings"
)

// newGlyph is a glyph that the tool adds: a composite of components, or a
// simple glyph of contours.
type newGlyph struct {
	name     string
	code     rune // 0 for a helper glyph without a code point
	comps    []comp
	contours []contour
	width    int
	// kernLeft and kernRight are the glyphs whose kerning classes the new
	// glyph takes: kernLeft when it is the first glyph of a pair, kernRight
	// when it is the second. Empty means no kerning.
	kernLeft, kernRight string
}

// boxOf returns the bounding box of g, with the boxes of the source glyphs
// and of the glyphs added before it.
func (f *font) boxOf(g *newGlyph) box {
	var b box

	first := true
	add := func(o box) {
		if first {
			b, first = o, false

			return
		}

		b = b.union(o)
	}

	for _, c := range g.comps {
		add(transform(f.glyphs[c.name].box, c))
	}

	for _, ct := range g.contours {
		for _, p := range ct {
			add(box{p.x, p.y, p.x, p.y})
		}
	}

	return b
}

// transform returns the box of a component: scaled, then moved.
func transform(b box, c comp) box {
	sx, sy := scale(c.sx), scale(c.sy)
	x0, x1 := int(float64(b.xMin)*sx), int(float64(b.xMax)*sx)
	y0, y1 := int(float64(b.yMin)*sy), int(float64(b.yMax)*sy)

	return box{min(x0, x1), min(y0, y1), max(x0, x1), max(y0, y1)}.shift(c.x, c.y)
}

func scale(s float64) float64 {
	if s == 0 {
		return 1
	}

	return s
}

// add records g in the font data, so later glyphs can use it.
func (f *font) add(g *newGlyph) {
	f.glyphs[g.name] = &glyph{box: f.boxOf(g), comps: g.comps, contours: g.contours}
	f.width[g.name] = g.width

	if g.code != 0 {
		f.cmap[g.code] = g.name
	}
}

// apply writes the new glyphs into the TTX lines: the glyph order, the
// metrics, the character map, the outlines and the kerning classes.
func (f *font) apply(glyphs []*newGlyph) error {
	var order, mtx, maps, glyf []string

	n := len(f.order)

	for i, g := range glyphs {
		b := f.glyphs[g.name].box
		order = append(order, fmt.Sprintf(`    <GlyphID id="%d" name="%s"/>`, n+i, g.name))
		mtx = append(
			mtx,
			fmt.Sprintf(`    <mtx name="%s" width="%d" lsb="%d"/>`, g.name, g.width, b.xMin),
		)

		if g.code != 0 {
			maps = append(maps, fmt.Sprintf(`      <map code="%#x" name="%s"/>`, g.code, g.name))
		}

		glyf = append(glyf, glyphXML(g, b)...)
	}

	for _, s := range []struct {
		open, closing string
		text          []string
	}{
		{"<GlyphOrder>", "</GlyphOrder>", order},
		{"<hmtx>", "</hmtx>", mtx},
		{"<glyf>", "</glyf>", glyf},
	} {
		if err := f.insertBefore(s.open, s.closing, s.text); err != nil {
			return err
		}
	}

	f.insertAll("</cmap_format_4", maps)

	return f.addKerning(glyphs)
}

// glyphXML returns the TTGlyph element of g.
func glyphXML(g *newGlyph, b box) []string {
	out := []string{fmt.Sprintf(`    <TTGlyph name="%s" xMin="%d" yMin="%d" xMax="%d" yMax="%d">`,
		g.name, b.xMin, b.yMin, b.xMax, b.yMax)}

	for _, ct := range g.contours {
		out = append(out, "      <contour>")

		for _, p := range ct {
			on := 0
			if p.on {
				on = 1
			}

			out = append(out, fmt.Sprintf(`        <pt x="%d" y="%d" on="%d"/>`, p.x, p.y, on))
		}

		out = append(out, "      </contour>")
	}

	for _, c := range g.comps {
		var sc string
		if c.sx != 0 || c.sy != 0 {
			sc = fmt.Sprintf(` scalex="%g" scaley="%g"`, scale(c.sx), scale(c.sy))
		}

		out = append(
			out,
			fmt.Sprintf(`      <component glyphName="%s" x="%d" y="%d"%s flags="0x0"/>`,
				c.name, c.x, c.y, sc),
		)
	}

	if len(g.contours) > 0 {
		out = append(out, "      <instructions/>")
	}

	return append(out, "    </TTGlyph>", "")
}

// addKerning puts each new glyph in the kerning classes of its kernLeft and
// kernRight glyphs, in each class-based pair subtable of GPOS.
func (f *font) addKerning(glyphs []*newGlyph) error {
	for i := 0; i < len(f.lines); i++ {
		if !strings.Contains(f.lines[i], `<PairPos `) ||
			!strings.Contains(f.lines[i], `Format="2"`) {
			continue
		}

		end := i + slices.IndexFunc(f.lines[i:], func(l string) bool {
			return strings.TrimSpace(l) == "</PairPos>"
		})
		if end < i {
			return fmt.Errorf("a PairPos at line %d has no end", i)
		}

		sub := kernSubtable(f.lines[i:end], glyphs)
		f.lines = slices.Concat(f.lines[:i], sub, f.lines[end:])
		i += len(sub)
	}

	return nil
}

// kernSubtable returns the lines of a class-based pair subtable with the
// new glyphs in the classes of their kerning glyphs.
func kernSubtable(lines []string, glyphs []*newGlyph) []string {
	cov := map[string]bool{}
	class1, class2 := map[string]string{}, map[string]string{}
	section := ""

	for _, l := range lines {
		t := strings.TrimSpace(l)

		switch {
		case t == "<Coverage>", t == "<ClassDef1>", t == "<ClassDef2>":
			section = t
		case strings.HasPrefix(t, "<Glyph ") && section == "<Coverage>":
			cov[reValue.FindStringSubmatch(t)[1]] = true
		case strings.HasPrefix(t, "<ClassDef glyph="):
			m := classDef.FindStringSubmatch(t)
			if section == "<ClassDef1>" {
				class1[m[1]] = m[2]
			} else {
				class2[m[1]] = m[2]
			}
		}
	}

	var addCov, add1, add2 []string

	for _, g := range glyphs {
		if cov[g.kernLeft] {
			addCov = append(addCov, fmt.Sprintf(`            <Glyph value="%s"/>`, g.name))
		}

		if c, ok := class1[g.kernLeft]; ok {
			add1 = append(
				add1,
				fmt.Sprintf(`            <ClassDef glyph="%s" class="%s"/>`, g.name, c),
			)
		}

		if c, ok := class2[g.kernRight]; ok {
			add2 = append(
				add2,
				fmt.Sprintf(`            <ClassDef glyph="%s" class="%s"/>`, g.name, c),
			)
		}
	}

	out := make([]string, 0, len(lines)+len(addCov)+len(add1)+len(add2))

	for _, l := range lines {
		switch strings.TrimSpace(l) {
		case "</Coverage>":
			out = append(out, addCov...)
		case "</ClassDef1>":
			out = append(out, add1...)
		case "</ClassDef2>":
			out = append(out, add2...)
		}

		out = append(out, l)
	}

	return out
}
