// Command kf-previews draws the preview images of the keyforge.cards apps
// into a directory: <app>.jpg at 1200×630 for the link previews, and
// <app>-square.jpg at 600×600 for the landing page, and decklist-blank.jpg,
// the deck list without a deck. `mage previews` runs it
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

		if err := write(filepath.Join(dir, app.ID+".jpg"), spec); err != nil {
			return fmt.Errorf("%s: %w", app.ID, err)
		}

		if err := writeTile(filepath.Join(dir, app.ID+"-tile"), spec); err != nil {
			return fmt.Errorf("%s tile: %w", app.ID, err)
		}
	}

	return writeBlank(filepath.Join(dir, "decklist-blank.jpg"))
}

// writeBlank writes the deck list without a deck, which a page shows while
// the deck list image of a deck loads.
func writeBlank(path string) error {
	b, err := preview.JPEG(decklist.Blank(decklist.Tile), kfui.TileLimit)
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

	b, err := preview.JPEG(img, kfui.PreviewLimit)
	if err != nil {
		return err
	}

	log.Printf("%s: %d KB", path, len(b)/1024)

	return os.WriteFile(path, b, 0o600)
}

// writeTile writes the picture of the square tile, without its background
// and title: <path>.jpg, its colors, and <path>.png, its alpha. The landing
// page lays it over the theme colors of the reader.
func writeTile(path string, spec preview.Spec) error {
	layer, err := preview.RenderLayer(spec, preview.Square)
	if err != nil {
		return err
	}

	jpg, mask, err := preview.Split(layer, kfui.TileLimit)
	if err != nil {
		return err
	}

	log.Printf("%s: %d KB + %d KB mask", path, len(jpg)/1024, len(mask)/1024)

	if err := os.WriteFile(path+".jpg", jpg, 0o600); err != nil {
		return err
	}

	return os.WriteFile(path+".png", mask, 0o600)
}
