//go:build mage

// Package main holds the mage targets of keyforge-ui. The ci targets come
// from project-standards. Run `mage -l` to list them, and
// `mage ci:fix && mage ci:check` before you call work done.
package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"go/ast"
	"go/format"
	"go/parser"
	"go/scanner"
	"go/token"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"

	// mage:import ci
	"github.com/dmikalova/project-standards/ci"
	"github.com/magefile/mage/mg"
	"github.com/magefile/mage/sh"
)

// templDir holds the .templ files of the card view. Their generated
// _templ.go files are committed, so `go build` works without the templ
// CLI.
const templDir = "cardview"

func init() {
	ci.ExtraBuilds = append(ci.ExtraBuilds, templCurrent, assetRefsCurrent)
}

// assetDirs hold the files with bucket addresses of icons and art.
var assetDirs = []string{"style", "cardview"}

// Assets holds the targets of the hashed icon and art names (keyforge-data
// ADR 0016).
type Assets mg.Namespace

// Sync reads the icon and art manifests of the public bucket into
// assets.json, then gives the bucket addresses in style/ and cardview/ the
// hashed names. Run it after a keyforge-data icons:publish or art:publish,
// and release keyforge-ui.
func (Assets) Sync() error {
	all := map[string]string{}

	for _, group := range []string{"icons", "art"} {
		m, err := readManifest(
			"https://storage.googleapis.com/mklv-keyforge-cards-public/images/" + group + "/manifest.json",
		)
		if err != nil {
			return err
		}

		for plain, hashed := range m {
			all[group+"/"+plain] = group + "/" + hashed
		}
	}

	b, err := json.MarshalIndent(all, "", " ")
	if err != nil {
		return err
	}

	if err := os.WriteFile("assets.json", append(b, '\n'), 0o600); err != nil {
		return err
	}

	return sh.RunV("go", append([]string{"run", "./cmd/assetrefs"}, assetDirs...)...)
}

// readManifest gets one manifest of the public bucket.
func readManifest(url string) (map[string]string, error) {
	req, err := http.NewRequestWithContext(context.Background(), http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}

	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("%s: %s", url, resp.Status)
	}

	m := map[string]string{}

	return m, json.NewDecoder(resp.Body).Decode(&m)
}

// assetRefsCurrent fails when a file in assetDirs has a bucket address that
// assets.json gives another hashed name.
func assetRefsCurrent(context.Context) error {
	return sh.RunV("go", append([]string{"run", "./cmd/assetrefs", "-check"}, assetDirs...)...)
}

// Templ makes the Go code for the .templ files again, then runs ci:fix so
// the generated files are in the format of the gate. Commit the result.
func Templ() error {
	if err := sh.RunV("go", "tool", "templ", "generate", "-path", templDir); err != nil {
		return err
	}

	return ci.Fix()
}

// templCurrent fails when a .templ file changed without `mage templ`. It
// generates each file to stdout and compares it with the committed file. The
// gate's formatters regroup the imports, so the comparison ignores the import
// layout and compares the import set and the rest of the code.
func templCurrent(context.Context) error {
	sources, err := filepath.Glob(filepath.Join(templDir, "*.templ"))
	if err != nil {
		return err
	}

	var stale []string

	for _, src := range sources {
		// Run from templDir: templ writes the path it was given into the
		// generated error messages, and `generate -path` uses the bare name.
		cmd := exec.Command("go", "tool", "templ", "generate", "-stdout", "-f", filepath.Base(src))
		cmd.Dir = templDir

		fresh, err := cmd.Output()
		if err != nil {
			return fmt.Errorf("generate %s: %w", src, err)
		}

		target := strings.TrimSuffix(src, ".templ") + "_templ.go"

		committed, err := os.ReadFile(target)
		if err != nil {
			return fmt.Errorf("%s has no generated file (run mage templ): %w", src, err)
		}

		same, err := sameCode(fresh, committed)
		if err != nil {
			return fmt.Errorf("compare %s: %w", target, err)
		}

		if !same {
			stale = append(stale, target)
		}
	}

	if len(stale) > 0 {
		return fmt.Errorf(
			"generated templ code is stale (run mage templ): %s",
			strings.Join(stale, ", "),
		)
	}

	return nil
}

// sameCode reports whether two Go files have the same imports and the same
// code once both are formatted.
func sameCode(a, b []byte) (bool, error) {
	ia, ca, err := split(a)
	if err != nil {
		return false, err
	}

	ib, cb, err := split(b)
	if err != nil {
		return false, err
	}

	return slices.Equal(ia, ib) && slices.Equal(tokens(ca), tokens(cb)), nil
}

// tokens lists the code's tokens, leaving out what line wrapping changes:
// newlines and the trailing comma before a closing bracket.
func tokens(src []byte) []string {
	fset := token.NewFileSet()

	var s scanner.Scanner

	s.Init(fset.AddFile("", fset.Base(), len(src)), src, nil, 0)

	var out []string

	for {
		_, tok, lit := s.Scan()
		if tok == token.EOF {
			return out
		}

		if tok == token.SEMICOLON && lit == "\n" {
			continue
		}

		closing := tok == token.RPAREN || tok == token.RBRACE || tok == token.RBRACK
		if closing && len(out) > 0 && out[len(out)-1] == token.COMMA.String() {
			out = out[:len(out)-1]
		}

		out = append(out, tok.String()+lit)
	}
}

// split returns a file's sorted import specs and its formatted code without
// the import declarations or comments.
func split(src []byte) ([]string, []byte, error) {
	fset := token.NewFileSet()

	f, err := parser.ParseFile(fset, "", src, 0)
	if err != nil {
		return nil, nil, err
	}

	var imports []string

	for _, spec := range f.Imports {
		name := ""
		if spec.Name != nil {
			name = spec.Name.Name + " "
		}

		imports = append(imports, name+spec.Path.Value)
	}

	slices.Sort(imports)

	f.Decls = slices.DeleteFunc(f.Decls, func(d ast.Decl) bool {
		g, ok := d.(*ast.GenDecl)

		return ok && g.Tok == token.IMPORT
	})
	f.Imports = nil

	var buf bytes.Buffer
	if err := format.Node(&buf, fset, f); err != nil {
		return nil, nil, err
	}

	return imports, buf.Bytes(), nil
}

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
