package decklist

import (
	"strings"
	"testing"
	"unicode"

	"golang.org/x/image/font/sfnt"
)

// extendedB are the letters of Latin Extended-B that KF Card has: the
// letters of European languages, of Pinyin and of Vietnamese, and the
// turned e. docs/fonts.md lists the letters that it leaves out.
const extendedB = "ƎƒƠơƯưǄǅǆǇǈǉǊǋǌǍǎǏǐǑǒǓǔǕǖǗǘǙǚǛǜǝǞǟǠǡǢǣǦǧǨǩǪǫǬǭǰǱǲǳǴǵǸǹǺǻǼǽǾǿ" +
	"ȀȁȂȃȄȅȆȇȈȉȊȋȌȍȎȏȐȑȒȓȔȕȖȗȘșȚțȞȟȦȧȨȩȪȫȬȭȮȯȰȱȲȳȷə"

// cardCoverage returns the letters that KF Card must have: each letter of
// Latin-1 Supplement and Latin Extended-A but the long s, extendedB, and
// each letter of Latin Extended Additional but U+1E9A-1E9F and
// U+1EFA-1EFF, which have no marks of the font.
func cardCoverage() []rune {
	var out []rune

	add := func(lo, hi rune) {
		for r := lo; r <= hi; r++ {
			if unicode.IsLetter(r) {
				out = append(out, r)
			}
		}
	}

	add('A', 'Z')
	add('a', 'z')
	add(0x00C0, 0x00FF)
	add(0x0100, 0x017E)
	out = append(out, []rune(extendedB)...)
	add(0x1E00, 0x1E99)
	add(0x1EA0, 0x1EF9)

	return out
}

// TestCardFontCoverage checks that KF Card has a glyph for each letter of
// cardCoverage, so no letter of a card name falls back to another font.
func TestCardFontCoverage(t *testing.T) {
	f, err := sfnt.Parse(kfCard)
	if err != nil {
		t.Fatal(err)
	}

	var buf sfnt.Buffer

	var missing []string

	for _, r := range cardCoverage() {
		i, err := f.GlyphIndex(&buf, r)
		if err != nil {
			t.Fatal(err)
		}

		if i == 0 {
			missing = append(missing, string(r))
		}
	}

	if len(missing) > 0 {
		t.Errorf(
			"KF Card has no glyph for %d letters: %s",
			len(missing),
			strings.Join(missing, " "),
		)
	}
}

// TestCardFontName checks that the modified font does not use "Ropa Sans",
// a Reserved Font Name of the SIL Open Font License, in its names.
func TestCardFontName(t *testing.T) {
	f, err := sfnt.Parse(kfCard)
	if err != nil {
		t.Fatal(err)
	}

	var buf sfnt.Buffer

	for id, want := range map[sfnt.NameID]string{
		sfnt.NameIDFamily:     "KF Card",
		sfnt.NameIDFull:       "KF Card Regular",
		sfnt.NameIDPostScript: "KFCard-Regular",
	} {
		got, err := f.Name(&buf, id)
		if err != nil {
			t.Fatal(err)
		}

		if got != want {
			t.Errorf("name %d is %q, want %q", id, got, want)
		}
	}
}

// TestCardFontNames checks that a name with letters that Ropa Sans lacks
// is in KF Card.
func TestCardFontNames(t *testing.T) {
	fs, err := newFonts()
	if err != nil {
		t.Fatal(err)
	}

	for _, s := range []string{"Văst Stŏik", "Ĥeŀĸo Ŋuǰ", "Thương Nguyễn"} {
		if f, _ := fs.textFont(s); f != fs.card {
			t.Errorf("%q is not in KF Card", s)
		}
	}
}
