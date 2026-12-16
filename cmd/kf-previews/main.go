// Command kf-previews draws the preview images of the keyforge.cards apps
// into a directory, all WebP: <app>.webp at 1200×630 for the link
// previews, <app>-tile.webp and its mask <app>-mask.webp at 600×600 for the
// landing page, and decklist-blank.webp, the deck list without a deck. `mage previews` runs it
// into previews/, which the kfui package embeds.
package main

import (
	"bytes"
	"context"
	"flag"
	"fmt"
	"image"
	"image/color"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/dmikalova/mklv-ui/preview"
	"github.com/gen2brain/webp"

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
	b, err := lossy(decklist.Blank(decklist.Tile), kfui.TileLimit)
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

	b, err := lossy(img, kfui.PreviewLimit)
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

	colors, alpha := split(layer)

	img, err := lossy(colors, kfui.TileLimit)
	if err != nil {
		return err
	}

	var mask bytes.Buffer
	if err := webp.Encode(&mask, alpha, webp.Options{Lossless: true, Method: 6}); err != nil {
		return fmt.Errorf("encode the mask: %w", err)
	}

	log.Printf("%s tile: %d KB + %d KB mask", app, len(img)/1024, mask.Len()/1024)

	if err := os.WriteFile(filepath.Join(dir, app+"-tile.webp"), img, 0o600); err != nil {
		return err
	}

	return os.WriteFile(filepath.Join(dir, app+"-mask.webp"), mask.Bytes(), 0o600)
}

// split returns the full colors of the premultiplied layer, opaque, and its
// alpha as a black image with that alpha.
func split(layer *image.RGBA) (colors *image.RGBA, alpha *image.NRGBA) {
	b := layer.Bounds()
	colors = image.NewRGBA(b)
	alpha = image.NewNRGBA(b)

	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			c := layer.RGBAAt(x, y)
			alpha.SetNRGBA(x, y, color.NRGBA{A: c.A})

			if c.A == 0 {
				colors.SetRGBA(x, y, color.RGBA{A: 0xff})

				continue
			}

			un := func(v uint8) uint8 { return uint8(min(255, int(v)*255/int(c.A))) }
			colors.SetRGBA(x, y, color.RGBA{un(c.R), un(c.G), un(c.B), 0xff})
		}
	}

	return colors, alpha
}

// qualities are the WebP qualities that lossy tries, best first.
var qualities = []int{85, 80, 75, 70, 60, 50, 40}

// lossy encodes img as a lossy WebP at the best quality under limit bytes.
func lossy(img image.Image, limit int) ([]byte, error) {
	var buf bytes.Buffer

	for _, q := range qualities {
		buf.Reset()

		if err := webp.Encode(&buf, img, webp.Options{Quality: q, Method: 6}); err != nil {
			return nil, fmt.Errorf("encode the webp: %w", err)
		}

		if buf.Len() <= limit {
			return buf.Bytes(), nil
		}
	}

	return nil, fmt.Errorf("%d bytes at the lowest quality: %w", buf.Len(), preview.ErrTooLarge)
}
