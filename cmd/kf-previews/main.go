// Command kf-previews draws the preview images of the keyforge.cards apps
// into a directory, all WebP: <app>.webp at 1200×630 for the link
// previews, <app>-tile.webp and its mask <app>-mask.webp at 600×600 for the
// landing page, and decklist-blank.webp, the deck list without a deck. `mage previews` runs it
// into previews/, which the kfui package embeds.
package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/dmikalova/mklv-ui/preview"

	kfui "github.com/dmikalova/keyforge-ui"
	"github.com/dmikalova/keyforge-ui/decklist"
	kfpreview "github.com/dmikalova/keyforge-ui/preview"
)

func main() {
	out := flag.String("out", "previews", "the directory of the images")
	flag.Parse()

	if err := run(*out); err != nil {
		log.Fatal(err)
	}
}

func run(dir string) error {
	if err := os.MkdirAll(dir, 0o750); err != nil {
		return err
	}

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()

	get := kfpreview.BucketImages(&http.Client{Timeout: 20 * time.Second})

	for _, app := range kfui.Apps {
		look, ok := kfpreview.Looks[app.ID]
		if !ok {
			return fmt.Errorf("no look for app %q", app.ID)
		}

		spec, err := kfpreview.Spec(ctx, app, look, get)
		if err != nil {
			return fmt.Errorf("%s: %w", app.ID, err)
		}

		if err := write(filepath.Join(dir, app.ID+".webp"), spec); err != nil {
			return fmt.Errorf("%s: %w", app.ID, err)
		}

		if err := writeTile(dir, app.ID, spec); err != nil {
			return fmt.Errorf("%s tile: %w", app.ID, err)
		}
	}

	return writeBlank(filepath.Join(dir, "decklist-blank.webp"))
}

// writeBlank writes the deck list without a deck, which a page shows while
// the deck list image of a deck loads.
func writeBlank(path string) error {
	b, err := kfpreview.LossyWebP(
		decklist.Blank(decklist.Tile),
		kfui.TileLimit,
		kfpreview.MethodStatic,
	)
	if err != nil {
		return err
	}

	log.Printf("%s: %d KB", path, len(b)/1024)

	return os.WriteFile(path, b, 0o600)
}

func write(path string, spec preview.Spec) error {
	img, err := preview.Render(spec, preview.OG)
	if err != nil {
		return err
	}

	b, err := kfpreview.LossyWebP(img, kfui.PreviewLimit, kfpreview.MethodStatic)
	if err != nil {
		return err
	}

	log.Printf("%s: %d KB", path, len(b)/1024)

	return os.WriteFile(path, b, 0o600)
}

// writeTile writes the picture of the square tile, without its background
// and title: <app>-tile.webp, its colors, and <app>-mask.webp, its alpha.
// The landing page lays it over the theme colors of the reader.
func writeTile(dir, app string, spec preview.Spec) error {
	layer, err := preview.RenderLayer(spec, preview.Square)
	if err != nil {
		return err
	}

	img, mask, err := kfpreview.SplitWebP(layer, kfui.TileLimit, kfpreview.MethodStatic)
	if err != nil {
		return err
	}

	log.Printf("%s tile: %d KB + %d KB mask", app, len(img)/1024, len(mask)/1024)

	if err := os.WriteFile(filepath.Join(dir, app+"-tile.webp"), img, 0o600); err != nil {
		return err
	}

	return os.WriteFile(filepath.Join(dir, app+"-mask.webp"), mask, 0o600)
}
