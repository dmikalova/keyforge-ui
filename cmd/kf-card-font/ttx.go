package main

import (
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

// box is the bounding box of a glyph in font units.
type box struct{ xMin, yMin, xMax, yMax int }

// union returns the box that holds b and o.
func (b box) union(o box) box {
	return box{min(b.xMin, o.xMin), min(b.yMin, o.yMin), max(b.xMax, o.xMax), max(b.yMax, o.yMax)}
}

// shift returns b moved by dx and dy.
func (b box) shift(dx, dy int) box {
	return box{b.xMin + dx, b.yMin + dy, b.xMax + dx, b.yMax + dy}
}

// pt is a point of a TrueType contour.
type pt struct {
	x, y int
	on   bool
}

// contour is a closed TrueType outline.
type contour []pt

// glyph is what the tool reads of a glyph of the source font.
type glyph struct {
	box      box
	empty    bool
	comps    []comp
	contours []contour
}

// comp is a component of a composite glyph. A zero sx or sy means 1.
type comp struct {
	name   string
	x, y   int
	sx, sy float64
}

// font is the source font as a TTX file, with the parsed data the tool needs.
type font struct {
	lines  []string
	order  []string
	glyphs map[string]*glyph
	width  map[string]int
	cmap   map[rune]string
	// top is the x of the top anchor of a base glyph in the mark feature.
	top map[string]int
}

var (
	reName   = regexp.MustCompile(`name="([^"]+)"`)
	reInt    = func(attr string) *regexp.Regexp { return regexp.MustCompile(attr + `="(-?[0-9.]+)"`) }
	reXMin   = reInt("xMin")
	reYMin   = reInt("yMin")
	reXMax   = reInt("xMax")
	reYMax   = reInt("yMax")
	reX      = reInt(" x")
	reY      = reInt(" y")
	reWidth  = reInt("width")
	reScaleX = reInt("scalex")
	reScaleY = reInt("scaley")
	reCode   = regexp.MustCompile(`<map code="0x([0-9a-f]+)" name="([^"]+)"`)
	reValue  = regexp.MustCompile(`value="([^"]+)"`)
	reNameID = regexp.MustCompile(`nameID="([0-9]+)"`)
	classDef = regexp.MustCompile(`<ClassDef glyph="([^"]+)" class="([0-9]+)"`)
)

// num returns the number of attribute re in line, or 0.
func num(re *regexp.Regexp, line string) float64 {
	m := re.FindStringSubmatch(line)
	if m == nil {
		return 0
	}

	v, err := strconv.ParseFloat(m[1], 64)
	if err != nil {
		return 0
	}

	return v
}

func inum(re *regexp.Regexp, line string) int { return int(num(re, line)) }

func attrName(line string) string {
	m := reName.FindStringSubmatch(line)
	if m == nil {
		return ""
	}

	return m[1]
}

// parseFont reads the parts of a TTX dump that the tool uses.
func parseFont(src string) (*font, error) {
	f := &font{
		lines:  strings.Split(src, "\n"),
		glyphs: map[string]*glyph{},
		width:  map[string]int{},
		cmap:   map[rune]string{},
		top:    map[string]int{},
	}

	var cur *glyph

	for _, line := range f.lines {
		t := strings.TrimSpace(line)

		switch {
		case strings.HasPrefix(t, "<GlyphID "):
			f.order = append(f.order, attrName(t))
		case strings.HasPrefix(t, "<mtx "):
			f.width[attrName(t)] = inum(reWidth, t)
		case strings.HasPrefix(t, "<map code="):
			addMap(f.cmap, t)
		case strings.HasPrefix(t, "<TTGlyph "):
			cur = &glyph{
				box:   box{inum(reXMin, t), inum(reYMin, t), inum(reXMax, t), inum(reYMax, t)},
				empty: strings.HasSuffix(t, "/>"),
			}
			f.glyphs[attrName(t)] = cur
		default:
			if cur != nil {
				readGlyphLine(cur, t)
			}
		}
	}

	f.readAnchors()

	if len(f.order) == 0 || len(f.glyphs) == 0 {
		return nil, fmt.Errorf("no glyphs in the TTX file")
	}

	return f, nil
}

func addMap(cmap map[rune]string, t string) {
	m := reCode.FindStringSubmatch(t)
	if m == nil {
		return
	}

	c, err := strconv.ParseInt(m[1], 16, 32)
	if err == nil {
		cmap[rune(c)] = m[2]
	}
}

// readGlyphLine adds a line inside a TTGlyph element to g.
func readGlyphLine(g *glyph, t string) {
	switch {
	case strings.HasPrefix(t, "<component "):
		g.comps = append(g.comps, comp{
			name: attrName(t), x: inum(reX, t), y: inum(reY, t),
			sx: num(reScaleX, t), sy: num(reScaleY, t),
		})
	case t == "<contour>":
		g.contours = append(g.contours, nil)
	case strings.HasPrefix(t, "<pt "):
		c := &g.contours[len(g.contours)-1]
		*c = append(*c, pt{inum(reX, t), inum(reY, t), strings.Contains(t, `on="1"`)})
	}
}

// readAnchors reads the top anchors of the base glyphs of the mark
// feature. Each base record has two anchors: the higher one is the top.
func (f *font) readAnchors() {
	var bases []string

	inCov := false
	rec := -1

	var best map[int]int

	for _, line := range f.lines {
		t := strings.TrimSpace(line)

		switch {
		case t == "<BaseCoverage>":
			bases, inCov = nil, true
		case t == "</BaseCoverage>":
			inCov = false
		case inCov && strings.HasPrefix(t, "<Glyph "):
			bases = append(bases, reValue.FindStringSubmatch(t)[1])
		case strings.HasPrefix(t, "<BaseRecord "):
			rec, best = inum(regexp.MustCompile(`index="([0-9]+)"`), t), map[int]int{}
		case rec >= 0 && strings.HasPrefix(t, "<XCoordinate "):
			best[len(best)] = inum(reValue, t)
		case rec >= 0 && strings.HasPrefix(t, "<YCoordinate "):
			best[len(best)] = inum(reValue, t)
		case t == "</BaseRecord>":
			f.setTop(bases, rec, best)
			rec = -1
		}
	}
}

// setTop keeps the x of the higher anchor of a base record, if it is above
// the baseline. xy holds x0, y0, x1, y1 in order.
func (f *font) setTop(bases []string, rec int, xy map[int]int) {
	if rec >= len(bases) || len(xy) < 4 {
		return
	}

	x, y := xy[0], xy[1]
	if xy[3] > y {
		x, y = xy[2], xy[3]
	}

	// A base without a top anchor has only a bottom anchor, at y 0.
	if y > 0 {
		f.top[bases[rec]] = x
	}
}

// insertBefore puts text before the first line that is close, after the
// line that is open (or from the start if open is empty).
func (f *font) insertBefore(open, closing string, text []string) error {
	start := 0

	if open != "" {
		start = slices.IndexFunc(
			f.lines,
			func(l string) bool { return strings.TrimSpace(l) == open },
		)
		if start < 0 {
			return fmt.Errorf("no %s in the TTX file", open)
		}
	}

	for i := start; i < len(f.lines); i++ {
		if strings.HasPrefix(strings.TrimSpace(f.lines[i]), closing) {
			f.lines = slices.Insert(f.lines, i, text...)

			return nil
		}
	}

	return fmt.Errorf("no %s in the TTX file", closing)
}

// insertAll puts text before each line that starts with closing.
func (f *font) insertAll(closing string, text []string) {
	for i := 0; i < len(f.lines); i++ {
		if strings.HasPrefix(strings.TrimSpace(f.lines[i]), closing) {
			f.lines = slices.Insert(f.lines, i, text...)
			i += len(text)
		}
	}
}
