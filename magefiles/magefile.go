//go:build mage

// Package main holds the mage targets of keyforge-ui. The ci targets come
// from project-standards. Run `mage -l` to list them, and
// `mage ci:fix && mage ci:check` before you call work done.
package main

import (
	// mage:import ci
	"github.com/dmikalova/project-standards/ci"
	"github.com/magefile/mage/mg"
	"github.com/magefile/mage/sh"
)

// Theme holds the dev commands of the house themes. The themes are in
// theme/themes.json, in the mklv-theme config format.
type Theme mg.Namespace

// themePreview is the page that theme:preview writes.
const themePreview = "tmp/theme-preview.html"

// Sample reads the house colors from the card images in theme/samples.json.
// The title banner gives the seed, the house banner gives the secondary,
// and the text box gives the tertiary. It writes the colors into
// theme/themes.json, then runs ci:fix. Run the tests after it: a theme that
// fails a contrast pair fails TestThemesPassContrast.
func (Theme) Sample() error {
	if err := sh.RunV("go", "tool", "mklv-theme", "sample", "theme/samples.json"); err != nil {
		return err
	}

	return ci.Fix()
}

// Preview writes tmp/theme-preview.html, a page with every theme side by
// side, in dark and light, and the card that each house theme comes from.
// Then it opens the page.
func (Theme) Preview() error {
	if err := sh.RunV(
		"go", "tool", "mklv-theme", "preview", "theme/themes.json", themePreview,
	); err != nil {
		return err
	}

	return sh.Run("open", themePreview)
}

// Previews draws the preview images of the apps into previews/ with
// cmd/kf-previews: the link preview and the square tile of each app, with
// card art from the public bucket. Look at the images, then commit them.
func Previews() error {
	return sh.RunV("go", "run", "./cmd/kf-previews", "-out", "previews")
}
