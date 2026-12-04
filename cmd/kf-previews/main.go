// Command kf-previews draws the preview images of the keyforge.cards apps
// into a directory: <app>.jpg at 1200×630 for the link previews, and
// <app>-square.jpg at 600×600 for the landing page. `mage previews` runs it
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

		for _, img := range []struct {
			name  string
			size  preview.Size
			limit int
		}{
			{app.ID + ".jpg", preview.OG, kfui.PreviewLimit},
			{app.ID + "-square.jpg", preview.Square, kfui.TileLimit},
		} {
			if err := write(filepath.Join(dir, img.name), spec, img.size, img.limit); err != nil {
				return fmt.Errorf("%s: %w", img.name, err)
			}
		}
	}

	return nil
}

func write(path string, spec preview.Spec, size preview.Size, limit int) error {
	img, err := preview.Render(spec, size)
	if err != nil {
		return err
	}

	b, err := preview.JPEG(img, limit)
	if err != nil {
		return err
	}

	log.Printf("%s: %d KB", path, len(b)/1024)

	return os.WriteFile(path, b, 0o600)
}
