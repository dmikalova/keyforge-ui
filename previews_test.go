package kfui_test

import (
	"bytes"
	"io/fs"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"

	"golang.org/x/image/webp"

	kfui "github.com/dmikalova/keyforge-ui"
	"github.com/dmikalova/keyforge-ui/decklist"
)

// TestPreviews checks that each app has its link preview and its tile, at
// the right size and under the byte limit. Run `mage previews` after a new
// app.
func TestPreviews(t *testing.T) {
	t.Parallel()

	for _, a := range kfui.Apps {
		for _, img := range []struct {
			name  string
			w, h  int
			limit int
		}{
			{"previews/" + a.ID + ".webp", kfui.PreviewWidth, kfui.PreviewHeight, kfui.PreviewLimit},
			{"previews/" + a.ID + "-tile.webp", kfui.TileSize, kfui.TileSize, kfui.TileLimit},
		} {
			b, err := fs.ReadFile(kfui.Previews(), img.name)
			if err != nil {
				t.Errorf("%s: %v (run mage previews)", img.name, err)

				continue
			}

			if len(b) > img.limit {
				t.Errorf("%s: %d bytes, over %d", img.name, len(b), img.limit)
			}

			cfg, err := webp.DecodeConfig(bytes.NewReader(b))
			if err != nil || cfg.Width != img.w || cfg.Height != img.h {
				t.Errorf(
					"%s: %dx%d %v, want %dx%d",
					img.name,
					cfg.Width,
					cfg.Height,
					err,
					img.w,
					img.h,
				)
			}
		}
	}
}

// TestOGServesPreview checks that the link preview URL of an app is
// absolute and versioned, and that the site serves it.
func TestOGServesPreview(t *testing.T) {
	t.Parallel()

	a, _ := kfui.AppByID(kfui.Chains)
	og := a.OG()

	prefix := "https://chains.keyforge.cards/static/kfui/previews/chains.webp?v="
	if !strings.HasPrefix(og.Image, prefix) || len(og.Image) == len(prefix) {
		t.Errorf("OG image %q, want %s<version>", og.Image, prefix)
	}

	if og.ImageWidth != 1200 || og.ImageHeight != 630 || og.ImageAlt == "" {
		t.Errorf("OG %+v", og)
	}

	site, err := kfui.NewSite(kfui.Site{App: kfui.Chains, Static: fstest.MapFS{}})
	if err != nil {
		t.Fatal(err)
	}

	if got := site.Files.Asset(a.PreviewFile()); !strings.HasSuffix(og.Image, got) {
		t.Errorf("asset URL %q is not the end of the OG image %q", got, og.Image)
	}

	for _, name := range []string{a.PreviewFile(), a.TileFile()} {
		w := httptest.NewRecorder()
		site.Files.File(name).ServeHTTP(w, httptest.NewRequest("GET", "/og.webp", nil))

		if w.Code != 200 || w.Header().Get("Content-Type") != "image/webp" {
			t.Errorf("%s: %d %s", name, w.Code, w.Header().Get("Content-Type"))
		}
	}
}

// TestTileMasks checks that each tile picture has a WebP mask of its size.
func TestTileMasks(t *testing.T) {
	t.Parallel()

	for _, a := range kfui.Apps {
		b, err := fs.ReadFile(kfui.Previews(), strings.TrimPrefix(a.TileMaskFile(), "kfui/"))
		if err != nil {
			t.Errorf("%s: %v (run mage previews)", a.ID, err)

			continue
		}

		cfg, err := webp.DecodeConfig(bytes.NewReader(b))
		if err != nil || cfg.Width != kfui.TileSize || cfg.Height != kfui.TileSize {
			t.Errorf("%s mask: %dx%d %v", a.ID, cfg.Width, cfg.Height, err)
		}

		if a.PreviewTitle() == "" || a.PreviewAlt() == "" {
			t.Errorf("%s: no preview title or alt", a.ID)
		}
	}
}

// TestLiveTile checks the URLs of the live tiles: a random tile has the seed
// in both URLs, a tile of the day has no seed, and a static tile has none.
func TestLiveTile(t *testing.T) {
	t.Parallel()

	for _, c := range []struct {
		id, img, mask string
		ok            bool
	}{
		{kfui.Decks, "", "", false},
		{kfui.Gallery, "https://gallery.keyforge.cards/og/tile.webp?s=42&v=2", "https://gallery.keyforge.cards/og/mask.webp?s=42&v=2", true},
		{kfui.Chains, "https://chains.keyforge.cards/og/tile.webp", "https://chains.keyforge.cards/og/mask.webp", true},
		{kfui.Learn, "", "", false},
	} {
		a, _ := kfui.AppByID(c.id)

		img, mask, ok := a.LiveTile(42)
		if img != c.img || mask != c.mask || ok != c.ok {
			t.Errorf("%s: %q %q %v, want %q %q %v", c.id, img, mask, ok, c.img, c.mask, c.ok)
		}
	}
}

// TestParseTileSeed checks that a seed is a number from 0 to TileSeeds-1,
// and that RandomTileSeed gives one.
func TestParseTileSeed(t *testing.T) {
	t.Parallel()

	for v, want := range map[string]bool{
		"0": true, "999": true, "1000": false, "-1": false, "": false, "x": false, "1e2": false,
	} {
		if _, ok := kfui.ParseTileSeed(v); ok != want {
			t.Errorf("ParseTileSeed(%q) = %v, want %v", v, ok, want)
		}
	}

	for range 100 {
		if s := kfui.RandomTileSeed(); s < 0 || s >= kfui.TileSeeds {
			t.Fatalf("RandomTileSeed() = %d", s)
		}
	}
}

// TestTileCardsURL checks that the card pool of the Cards tile is on the
// gallery host.
func TestTileCardsURL(t *testing.T) {
	t.Parallel()

	if u := kfui.TileCardsURL(); u != "https://gallery.keyforge.cards/og/tile-cards.json" {
		t.Errorf("TileCardsURL() = %q", u)
	}
}

// TestRandomDecklist checks the URL of the random deck list image of the
// Decks tile: the Decks host, the path and the seed. The other apps have
// none. The img size is the size of the deck list image.
func TestRandomDecklist(t *testing.T) {
	t.Parallel()

	for _, c := range []struct {
		id, url string
		ok      bool
	}{
		{kfui.Decks, "https://decks.keyforge.cards/random/decklist.webp?s=42", true},
		{kfui.Gallery, "", false},
		{kfui.Learn, "", false},
	} {
		a, _ := kfui.AppByID(c.id)

		u, ok := a.RandomDecklist(42)
		if u != c.url || ok != c.ok {
			t.Errorf("%s: %q %v, want %q %v", c.id, u, ok, c.url, c.ok)
		}
	}

	if kfui.DecklistWidth != decklist.OG.W || kfui.DecklistHeight != decklist.OG.H {
		t.Errorf(
			"the img size is %dx%d, the image is %v",
			kfui.DecklistWidth,
			kfui.DecklistHeight,
			decklist.OG,
		)
	}
}
