package decklist

import (
	"bytes"
	"context"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/dmikalova/mklv-ui/preview"
)

// fakeSource serves a circle for every SVG and a colored square for every
// raster icon. It has no "house/elders.webp", and it counts the gets.
type fakeSource struct{ gets atomic.Int64 }

func (f *fakeSource) get(_ context.Context, path string) ([]byte, error) {
	f.gets.Add(1)

	switch {
	case strings.Contains(path, "elders"):
		return nil, fmt.Errorf("%w: %s", ErrNoIcon, path)
	case strings.HasSuffix(path, ".svg"):
		return []byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24">` +
			`<circle cx="12" cy="12" r="9" fill="currentColor"/></svg>`), nil
	}

	img := image.NewRGBA(image.Rect(0, 0, 40, 40))
	for i := range img.Pix {
		img.Pix[i] = 0xc0
	}

	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		return nil, err
	}

	return buf.Bytes(), nil
}

// sample is a deck like the printed deck list, with long names, specials
// and bonus icons.
func sample() Deck {
	house := func(slug, name string, first int) House {
		h := House{Slug: slug, Name: name}
		for i := range 12 {
			h.Cards = append(h.Cards, Card{
				Number: fmt.Sprintf("%03d", first+i*3),
				Title:  "Card " + name + " " + strconv.Itoa(i),
				Rarity: []string{"Common", "Uncommon", "Rare", "Special"}[i%4],
				Type:   []string{"creature", "action", "artifact", "upgrade"}[i%4],
			})
		}

		return h
	}

	d := Deck{
		ID:   "8a2d7ae7-0b1c-4c3a-9f1e-1f2a3b4c5d6e",
		Name: "Lt. Lastbud al-Qais",
		Set:  Set{Slug: "windsofexchange", Name: "Winds of Exchange"},
		Houses: []House{
			house("ekwidon", "Ekwidon", 72),
			house("mars", "Mars", 131),
			house("sanctum", "Sanctum", 186),
		},
		Token: &Card{Number: "110", Title: "Merchant", Type: "token creature"},
	}

	d.Houses[0].Cards[0].Title = "Transitory Philosopher of the Very Long Name, the Unending"
	d.Houses[0].Cards[1].Maverick = true
	d.Houses[1].Cards[2].Legacy = true
	d.Houses[1].Cards[3].Anomaly = true
	d.Houses[2].Cards[4].Bonus = []string{"amber", "capture", "damage", "draw"}
	d.Houses[2].Cards[4].Enhanced = true
	d.Houses[2].Cards[4].Title = "Katerina the Summoner of Many Things"

	return d
}

func render(t *testing.T, d Deck, size preview.Size) *image.RGBA {
	t.Helper()

	src := &fakeSource{}

	img, err := New(NewIcons(src.get)).Render(t.Context(), d, size)
	if err != nil {
		t.Fatal(err)
	}

	return img
}

func TestRenderSizes(t *testing.T) {
	for _, size := range []preview.Size{OG, Print} {
		img := render(t, sample(), size)
		if b := img.Bounds(); b.Dx() != size.W || b.Dy() != size.H {
			t.Errorf("size %v: got %v", size, b)
		}
	}
}

// TestRowsPerHouse checks the 12 rows of a column: each row has ink, and
// the space under the 12th row stays empty up to the bar.
func TestRowsPerHouse(t *testing.T) {
	d := sample()
	img := render(t, d, OG)

	for col := range 3 {
		x := colLeft + float64(col)*colStep

		for row := range 12 {
			top := rowsTop + float64(row)*rowPitch
			r := image.Rect(int(x), int(top), int(x+colWidth), int(top+rowPitch))

			if inkIn(img, r) == 0 {
				t.Errorf("column %d row %d has no ink", col, row)
			}
		}

		gap := image.Rect(int(x), int(rowsTop+12*rowPitch)+2, int(x+colWidth), int(barRule)-2)
		if n := inkIn(img, gap); n > 0 {
			t.Errorf("column %d has %d ink pixels under row 12", col, n)
		}
	}
}

// TestColumnsFit checks that no row draws past its column: the gap between
// two columns stays empty in the rows.
func TestColumnsFit(t *testing.T) {
	d := sample()
	for i := range d.Houses {
		for j := range d.Houses[i].Cards {
			d.Houses[i].Cards[j].Title = strings.Repeat("Wide Name ", 6)
			d.Houses[i].Cards[j].Maverick = true
			d.Houses[i].Cards[j].Legacy = true
			d.Houses[i].Cards[j].Bonus = []string{"aember", "aember", "draw"}
		}
	}

	img := render(t, d, OG)

	for col := range 2 {
		x := colLeft + float64(col)*colStep + colWidth
		gap := image.Rect(
			int(x)+1,
			int(rowsTop),
			int(colLeft+float64(col+1)*colStep)-1,
			int(rowsBottom),
		)

		if n := inkIn(img, gap); n > 0 {
			t.Errorf("the gap right of column %d has %d ink pixels", col, n)
		}
	}
}

func TestFitShrinksThenCuts(t *testing.T) {
	fs, err := newFonts()
	if err != nil {
		t.Fatal(err)
	}

	short := fs.fit(fs.text, "Myx", cardSize, cardMin, 200)
	if short.text != "Myx" || short.face.Metrics().Height.Ceil() < 20 {
		t.Errorf("a short name changed: %q", short.text)
	}

	mid := fs.fit(fs.text, "Transitory Philosopher", cardSize, cardMin, 200)
	if mid.text != "Transitory Philosopher" {
		t.Errorf("a name that fits when smaller was cut: %q", mid.text)
	}

	long := fs.fit(fs.text, strings.Repeat("Philosopher ", 6), cardSize, cardMin, 200)
	if !strings.HasSuffix(long.text, "…") || measure(long.face, long.text) > 200 {
		t.Errorf("a long name is not cut to fit: %q", long.text)
	}
}

// TestBonusIcons checks that an enhanced card draws its icons at the right
// end of its row, and that a card without them leaves the end empty.
func TestBonusIcons(t *testing.T) {
	d := sample()
	img := render(t, d, OG)

	x := colLeft + 2*colStep + colWidth - rowRightPad
	pip := func(row int) image.Rectangle {
		top := rowsTop + float64(row)*rowPitch

		return image.Rect(int(x-4*(pipSize+pipGap)), int(top+4), int(x), int(top+rowPitch-4))
	}

	if n := inkIn(img, pip(4)); n < 200 {
		t.Errorf("the enhanced row has %d icon pixels", n)
	}

	if n := inkIn(img, pip(5)); n > 0 {
		t.Errorf("a plain row has %d pixels at the icon place", n)
	}
}

func TestEncodedSizes(t *testing.T) {
	r := New(NewIcons((&fakeSource{}).get))

	og, err := r.JPEG(t.Context(), sample(), OG, OGLimit)
	if err != nil {
		t.Fatal(err)
	}

	pr, err := r.PNG(t.Context(), sample(), Print)
	if err != nil {
		t.Fatal(err)
	}

	if len(og) < 20<<10 || len(og) > OGLimit {
		t.Errorf("OG JPEG is %d bytes", len(og))
	}

	if len(pr) < 100<<10 || len(pr) > 3<<20 {
		t.Errorf("print PNG is %d bytes", len(pr))
	}
}

func TestIconsCache(t *testing.T) {
	src := &fakeSource{}
	r := New(NewIcons(src.get))

	for range 3 {
		if _, err := r.Render(t.Context(), sample(), OG); err != nil {
			t.Fatal(err)
		}
	}

	first := src.gets.Load()

	if _, err := r.Render(t.Context(), sample(), Print); err != nil {
		t.Fatal(err)
	}

	if src.gets.Load() != first {
		t.Errorf("a new size got the icons again: %d gets, then %d", first, src.gets.Load())
	}
}

func TestMissingIcon(t *testing.T) {
	d := sample()
	d.Houses[0].Slug = "elders"

	render(t, d, OG)
}

func TestVersion(t *testing.T) {
	a, b := sample(), sample()
	if a.Version() != b.Version() {
		t.Error("the version of one deck changed")
	}

	b.Houses[0].Cards[3].Bonus = []string{"draw"}
	if a.Version() == b.Version() {
		t.Error("the version did not change with a bonus icon")
	}

	if !b.Enhanced() || (Deck{}).Enhanced() {
		t.Error("Enhanced is wrong")
	}
}

// inkIn counts the pixels in r that are darker than the parchment or
// saturated: the ink of text and icons.
func inkIn(img *image.RGBA, r image.Rectangle) int {
	n := 0

	for y := r.Min.Y; y < r.Max.Y; y++ {
		for x := r.Min.X; x < r.Max.X; x++ {
			c := img.RGBAAt(x, y)
			if far(c, mix(paperTop, paperBottom, float64(y)/float64(img.Bounds().Dy()))) {
				n++
			}
		}
	}

	return n
}

func far(a, b color.RGBA) bool {
	d := func(x, y uint8) int { return max(int(x)-int(y), int(y)-int(x)) }

	return d(a.R, b.R)+d(a.G, b.G)+d(a.B, b.B) > 60
}

// TestWriteSamples writes sample images with the real icons of the public
// bucket to $DECKLIST_OUT, for a person to look at.
func TestWriteSamples(t *testing.T) {
	out := os.Getenv("DECKLIST_OUT")
	if out == "" {
		t.Skip("set DECKLIST_OUT to write the samples")
	}

	r := New(NewIcons(BucketSource(&http.Client{Timeout: 10 * time.Second})))

	og, err := r.JPEG(t.Context(), sample(), OG, OGLimit)
	if err != nil {
		t.Fatal(err)
	}

	pr, err := r.PNG(t.Context(), sample(), Print)
	if err != nil {
		t.Fatal(err)
	}

	for name, b := range map[string][]byte{"sample-og.jpg": og, "sample-print.png": pr} {
		if err := os.WriteFile(filepath.Join(out, name), b, 0o600); err != nil {
			t.Fatal(err)
		}
	}
}

// TestNameFonts checks the font choice of a deck name: Teuton Fett, Inter
// for a letter that Teuton Fett lacks, and none for Chinese.
func TestNameFonts(t *testing.T) {
	fs, err := newFonts()
	if err != nil {
		t.Fatal(err)
	}

	if f, _ := fs.headingFont("Lt. Lastbud al-Qais"); f != fs.heading {
		t.Error("a Latin name does not use Teuton Fett")
	}

	if f, _ := fs.headingFont("Tiên Càng Đi Đày Càng Dễ Cháy"); f == nil {
		t.Error("no font for a Vietnamese name")
	}

	if f, _ := fs.headingFont("来自原野的尤兰达·奎恩"); f != nil {
		t.Error("a font without Chinese letters was picked for a Chinese name")
	}

	d := sample()
	d.Name = "来自原野的尤兰达·奎恩"
	img := render(t, d, OG)

	if n := inkIn(
		img,
		image.Rect(int(bannerLeft), int(bannerTop), int(bannerRight), int(bannerBottom)),
	); n == 0 {
		t.Error("the banner is empty")
	}
}

// TestMarkIcons checks that a maverick draws the mark icon when the source
// has it, and the letter badge when it does not.
func TestMarkIcons(t *testing.T) {
	d := sample()
	x := colLeft + colWidth - rowRightPad
	top := rowsTop + rowPitch
	r := image.Rect(int(x-markSize), int(top+4), int(x), int(top+rowPitch-4))

	whites := func(src Source) int {
		img, err := New(NewIcons(src)).Render(t.Context(), d, OG)
		if err != nil {
			t.Fatal(err)
		}

		n := 0

		for y := r.Min.Y; y < r.Max.Y; y++ {
			for x := r.Min.X; x < r.Max.X; x++ {
				if c := img.RGBAAt(x, y); c.R > 0xf0 && c.G > 0xf0 && c.B > 0xf0 {
					n++
				}
			}
		}

		return n
	}

	with := (&fakeSource{}).get
	without := func(ctx context.Context, path string) ([]byte, error) {
		if strings.HasPrefix(path, "mark/") {
			return nil, ErrNoIcon
		}

		return with(ctx, path)
	}

	if n := whites(without); n == 0 {
		t.Error("no letter in the badge without a mark icon")
	}

	if n := whites(with); n != 0 {
		t.Errorf("the mark icon drew %d white pixels, as a badge", n)
	}
}
