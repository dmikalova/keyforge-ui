package kfui_test

import (
	"bytes"
	"image/jpeg"
	"image/png"
	"io/fs"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"

	kfui "github.com/dmikalova/keyforge-ui"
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
			{"previews/" + a.ID + ".jpg", kfui.PreviewWidth, kfui.PreviewHeight, kfui.PreviewLimit},
			{"previews/" + a.ID + "-tile.jpg", kfui.TileSize, kfui.TileSize, kfui.TileLimit},
		} {
			b, err := fs.ReadFile(kfui.Previews(), img.name)
			if err != nil {
				t.Errorf("%s: %v (run mage previews)", img.name, err)

				continue
			}

			if len(b) > img.limit {
				t.Errorf("%s: %d bytes, over %d", img.name, len(b), img.limit)
			}

			cfg, err := jpeg.DecodeConfig(bytes.NewReader(b))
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

	prefix := "https://chains.keyforge.cards/static/kfui/previews/chains.jpg?v="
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
		site.Files.File(name).ServeHTTP(w, httptest.NewRequest("GET", "/og.jpg", nil))

		if w.Code != 200 || w.Header().Get("Content-Type") != "image/jpeg" {
			t.Errorf("%s: %d %s", name, w.Code, w.Header().Get("Content-Type"))
		}
	}
}

// TestTileMasks checks that each tile picture has a PNG mask of its size.
func TestTileMasks(t *testing.T) {
	t.Parallel()

	for _, a := range kfui.Apps {
		b, err := fs.ReadFile(kfui.Previews(), strings.TrimPrefix(a.TileMaskFile(), "kfui/"))
		if err != nil {
			t.Errorf("%s: %v (run mage previews)", a.ID, err)

			continue
		}

		cfg, err := png.DecodeConfig(bytes.NewReader(b))
		if err != nil || cfg.Width != kfui.TileSize || cfg.Height != kfui.TileSize {
			t.Errorf("%s mask: %dx%d %v", a.ID, cfg.Width, cfg.Height, err)
		}

		if a.PreviewTitle() == "" || a.PreviewAlt() == "" {
			t.Errorf("%s: no preview title or alt", a.ID)
		}
	}
}
