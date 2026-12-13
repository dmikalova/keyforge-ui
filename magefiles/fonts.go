//go:build mage

package main

import (
	"archive/zip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"

	"github.com/magefile/mage/mg"
	"github.com/magefile/mage/sh"
)

// Fonts builds the bundled fonts. fontTools runs through uv, so no Python
// setup is needed: install uv and run the target. docs/fonts.md has the
// sources and the subsets.
type Fonts mg.Namespace

// fontTools is the fontTools release of the font builds.
const fontTools = "fonttools[woff]==4.69.1"

const (
	ropaURL    = "https://fonts.gstatic.com/s/ropasans/v16/EYqxmaNOzLlWtsZSScyKWg.ttf"
	ropaSHA256 = "4d6a39bf8eb4342fc6be401564e2332e972f68262a48cda633e90af2ec154eb2"

	bombardierURL    = "https://dl.dafont.com/dl/?f=bombardier"
	bombardierFile   = "BOMBARD_.ttf"
	bombardierSHA256 = "28d43f3c4c77189c64fa1d19efb2663096969992b893ebcd18e40be47315f067"

	// teutonSource is the commit with the original Teuton Fett, before the
	// added letters.
	teutonSource = "25b0883:preview/fonts/TeutonFett-Regular.ttf"
)

// The unicodes of the subsets. Change the unicode-range in font/card.css
// with them.
const (
	cardUnicodes = "U+0000-024F,U+0259,U+02BB-02BC,U+02C6,U+02DA,U+02DC,U+1E00-1EFF," +
		"U+2000-206F,U+20AC,U+2122,U+2190-2193,U+2212,U+2215,U+FEFF,U+FFFD"
	bombardierUnicodes = "U+0020,U+002B,U+002D,U+0030-0039,U+0058,U+0078,U+2212"
)

// Card makes KF Card from Ropa Sans: it adds the accented letters with
// cmd/kf-card-font and writes the two subsets.
func (Fonts) Card() error {
	dir, err := os.MkdirTemp("", "kf-card-font")
	if err != nil {
		return err
	}
	defer removeAll(dir)

	src := filepath.Join(dir, "RopaSans-Regular.ttf")
	if err := download(ropaURL, src, ropaSHA256); err != nil {
		return err
	}

	ropa, card := filepath.Join(dir, "ropa.ttx"), filepath.Join(dir, "kfcard.ttx")
	full := filepath.Join(dir, "KFCard-Regular.ttf")

	if err := fontTool("ttx", "-q", "-o", ropa, src); err != nil {
		return err
	}

	env := map[string]string{"GOWORK": "off"}
	if err := sh.RunWithV(
		env,
		"go",
		"run",
		"./cmd/kf-card-font",
		"-in",
		ropa,
		"-out",
		card,
	); err != nil {
		return err
	}

	if err := fontTool("ttx", "-q", "-o", full, card); err != nil {
		return err
	}

	return subsets(
		full,
		cardUnicodes,
		"decklist/fonts/KFCard-Regular-subset.ttf",
		"font/KFCard-Regular-subset.woff2",
	)
}

// Bombardier makes the digit subset of Bombardier.
func (Fonts) Bombardier() error {
	dir, err := os.MkdirTemp("", "bombardier")
	if err != nil {
		return err
	}
	defer removeAll(dir)

	archive := filepath.Join(dir, "bombardier.zip")
	if err := download(bombardierURL, archive, ""); err != nil {
		return err
	}

	src := filepath.Join(dir, bombardierFile)
	if err := unzipFile(archive, bombardierFile, src); err != nil {
		return err
	}

	if err := checkSHA256(src, bombardierSHA256); err != nil {
		return err
	}

	return subsets(src, bombardierUnicodes, "", "font/Bombardier-subset.woff2")
}

// Teuton adds the accented letters to Teuton Fett with
// cmd/teuton-font/build.py, from the original font in git.
func (Fonts) Teuton() error {
	dir, err := os.MkdirTemp("", "teuton")
	if err != nil {
		return err
	}
	defer removeAll(dir)

	src := filepath.Join(dir, "TeutonFett-Regular.ttf")

	out, err := exec.Command("git", "show", teutonSource).Output()
	if err != nil {
		return fmt.Errorf("git show %s: %w", teutonSource, err)
	}

	if err := os.WriteFile(src, out, 0o600); err != nil {
		return err
	}

	return sh.RunV("uv", "run", "--script", "cmd/teuton-font/build.py", src,
		"preview/fonts/TeutonFett-Regular.ttf", "font/TeutonFett-Regular.woff")
}

// removeAll removes a scratch directory. A leftover directory in the temp
// folder does no harm, so the error only goes to the log.
func removeAll(dir string) {
	if err := os.RemoveAll(dir); err != nil {
		fmt.Fprintln(os.Stderr, "remove", dir+":", err)
	}
}

// fontTool runs a command of fontTools, such as ttx or pyftsubset.
func fontTool(name string, args ...string) error {
	return sh.RunV("uvx", append([]string{"--from", fontTools, name}, args...)...)
}

// subsets writes the TTF subset to ttf and the WOFF2 subset to woff2. An
// empty path skips that subset.
func subsets(src, unicodes, ttf, woff2 string) error {
	args := []string{src, "--unicodes=" + unicodes, "--layout-features=*"}

	if ttf != "" {
		if err := fontTool("pyftsubset", append(args, "--output-file="+ttf)...); err != nil {
			return err
		}
	}

	if woff2 != "" {
		return fontTool("pyftsubset", append(args, "--flavor=woff2", "--output-file="+woff2)...)
	}

	return nil
}

// download writes url to path. A non-empty sum must be its SHA-256.
func download(url, path, sum string) error {
	req, err := http.NewRequestWithContext(context.Background(), http.MethodGet, url, nil)
	if err != nil {
		return err
	}

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return err
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("get %s: %s", url, resp.Status)
	}

	f, err := os.Create(path)
	if err != nil {
		return err
	}

	if _, err := f.ReadFrom(resp.Body); err != nil {
		return errors.Join(err, f.Close())
	}

	if err := f.Close(); err != nil {
		return err
	}

	if sum == "" {
		return nil
	}

	return checkSHA256(path, sum)
}

// checkSHA256 fails if the SHA-256 of the file is not sum.
func checkSHA256(path, sum string) error {
	b, err := os.ReadFile(path)
	if err != nil {
		return err
	}

	got := sha256.Sum256(b)
	if hex.EncodeToString(got[:]) != sum {
		return fmt.Errorf("%s: SHA-256 %x, want %s", path, got, sum)
	}

	return nil
}

// unzipFile writes the file name of the ZIP archive to out.
func unzipFile(archive, name, out string) error {
	r, err := zip.OpenReader(archive)
	if err != nil {
		return err
	}
	defer func() { _ = r.Close() }()

	for _, f := range r.File {
		if filepath.Base(f.Name) != name {
			continue
		}

		rc, err := f.Open()
		if err != nil {
			return err
		}
		b, err := io.ReadAll(rc)
		if err = errors.Join(err, rc.Close()); err != nil {
			return err
		}

		return os.WriteFile(out, b, 0o600)
	}

	return fmt.Errorf("%s: no %s", archive, name)
}
