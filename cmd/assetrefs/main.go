// Command assetrefs gives each bucket address of a shared icon or art file
// in the files of a site its hashed name (keyforge-data ADR 0016), so that a
// new version of the file reaches the browsers.
//
//	go run github.com/dmikalova/keyforge-ui/cmd/assetrefs internal/web
//	go run github.com/dmikalova/keyforge-ui/cmd/assetrefs -check internal/web
//
// It reads the CSS, JS, HTML, Go and templ files under each path. With
// -check it changes nothing and fails if a file has an old address.
package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"slices"

	kfui "github.com/dmikalova/keyforge-ui"
)

// exts are the extensions of the files that can hold a bucket address.
var exts = []string{".css", ".js", ".mjs", ".ts", ".html", ".go", ".templ"}

func main() {
	if err := run(os.Args[1:], os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "assetrefs:", err)
		os.Exit(1)
	}
}

func run(args []string, out io.Writer) error {
	fs := flag.NewFlagSet("assetrefs", flag.ContinueOnError)
	check := fs.Bool("check", false, "fail if a file has an old address, and change nothing")

	if err := fs.Parse(args); err != nil {
		return err
	}

	if fs.NArg() == 0 {
		return errors.New("give the files or folders")
	}

	var stale []string

	for _, root := range fs.Args() {
		files, err := sources(root)
		if err != nil {
			return err
		}

		for _, f := range files {
			changed, err := rewrite(f, *check)
			if err != nil {
				return err
			}

			if changed {
				stale = append(stale, f)
			}
		}
	}

	for _, f := range stale {
		if _, err := fmt.Fprintln(out, f); err != nil {
			return err
		}
	}

	if *check && len(stale) > 0 {
		return fmt.Errorf(
			"%d files have old asset addresses: run assetrefs without -check",
			len(stale),
		)
	}

	return nil
}

// sources lists the files under root with one of exts.
func sources(root string) ([]string, error) {
	var out []string

	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}

		if d.IsDir() {
			if n := d.Name(); n == "node_modules" || n == "vendor" || (n != "." && n[0] == '.') {
				return filepath.SkipDir
			}

			return nil
		}

		if slices.Contains(exts, filepath.Ext(path)) {
			out = append(out, path)
		}

		return nil
	})

	return out, err
}

// rewrite gives the addresses of f their hashed names. It reports whether f
// changes, and writes it unless check.
func rewrite(f string, check bool) (bool, error) {
	b, err := os.ReadFile(f)
	if err != nil {
		return false, err
	}

	s := kfui.RewriteAssetURLs(string(b))
	if s == string(b) {
		return false, nil
	}

	if check {
		return true, nil
	}

	info, err := os.Stat(f)
	if err != nil {
		return false, err
	}

	return true, os.WriteFile(f, []byte(s), info.Mode().Perm())
}
