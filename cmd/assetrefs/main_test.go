package main

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	kfui "github.com/dmikalova/keyforge-ui"
)

func TestRun(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	css := filepath.Join(dir, "app.css")
	md := filepath.Join(dir, "notes.md")
	old := `a { background: url("` + kfui.ImagesBase + `icons/stat/tide.svg"); }`

	for _, f := range []string{css, md} {
		if err := os.WriteFile(f, []byte(old), 0o600); err != nil {
			t.Fatal(err)
		}
	}

	var out bytes.Buffer
	if err := run([]string{"-check", dir}, &out); err == nil {
		t.Fatal("-check passes with an old address")
	}

	if err := run([]string{dir}, &out); err != nil {
		t.Fatal(err)
	}

	b, _ := os.ReadFile(css)
	if want := `a { background: url("` + kfui.Icon("stat/tide.svg") + `"); }`; string(b) != want {
		t.Errorf("app.css = %s, want %s", b, want)
	}

	if b, _ := os.ReadFile(md); string(b) != old {
		t.Errorf("a Markdown file changed: %s", b)
	}

	if err := run([]string{"-check", dir}, &out); err != nil {
		t.Errorf("-check after the rewrite: %v", err)
	}
}
