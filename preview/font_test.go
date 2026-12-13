package kfpreview_test

import (
	"testing"
	"unicode"

	"golang.org/x/image/font/sfnt"

	kfpreview "github.com/dmikalova/keyforge-ui/preview"
)

// titleCoverage returns the letters that Teuton Fett must have: the letters
// of Latin-1 Supplement and Latin Extended-A, Đ, Ơ, ơ, Ư, ư and the
// Vietnamese letters. Þ, þ, ĸ and ſ need new outlines, and no deck name
// uses them.
func titleCoverage() []rune {
	var out []rune

	add := func(lo, hi rune) {
		for r := lo; r <= hi; r++ {
			if unicode.IsLetter(r) && r != 'Þ' && r != 'þ' && r != 'ĸ' && r != 'ſ' {
				out = append(out, r)
			}
		}
	}

	add('A', 'Z')
	add('a', 'z')
	add(0x00C0, 0x017F)
	out = append(out, []rune("ƠơƯư")...)
	add(0x1EA0, 0x1EF9)

	return out
}

// TestTitleFontCoverage checks that a Vietnamese deck name, such as "Người
// Bắt Chó", shows in Teuton Fett and does not fall back to Inter.
func TestTitleFontCoverage(t *testing.T) {
	fonts, err := kfpreview.Fonts()
	if err != nil {
		t.Fatal(err)
	}

	var (
		buf     sfnt.Buffer
		missing []rune
	)

	for _, r := range titleCoverage() {
		i, err := fonts.Title.GlyphIndex(&buf, r)
		if err != nil {
			t.Fatal(err)
		}

		if i == 0 {
			missing = append(missing, r)
		}
	}

	if len(missing) > 0 {
		t.Errorf("Teuton Fett has no glyph for %q", string(missing))
	}
}
