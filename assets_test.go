package kfui_test

import (
	"strings"
	"testing"

	kfui "github.com/dmikalova/keyforge-ui"
)

func TestAssetHashedNames(t *testing.T) {
	t.Parallel()

	tide := kfui.Icon("stat/tide.svg")
	if !strings.HasPrefix(tide, kfui.ImagesBase+"icons/stat/tide.") ||
		!strings.HasSuffix(tide, ".svg") ||
		tide == kfui.ImagesBase+"icons/stat/tide.svg" {
		t.Errorf("Icon(stat/tide.svg) = %q, want a hashed name", tide)
	}

	if got := kfui.PlainAsset(tide); got != kfui.ImagesBase+"icons/stat/tide.svg" {
		t.Errorf("PlainAsset = %q", got)
	}

	if got := kfui.BucketURL("images/icons/stat/tide.svg"); got != tide {
		t.Errorf("BucketURL = %q, want %q", got, tide)
	}

	if got := kfui.BucketURL("data/latest.json"); got != kfui.PublicBucket+"data/latest.json" {
		t.Errorf("BucketURL of a data file = %q", got)
	}

	if got := kfui.Icon("stat/none.svg"); got != kfui.ImagesBase+"icons/stat/none.svg" {
		t.Errorf("an unknown icon = %q, want its plain address", got)
	}
}

func TestRewriteAssetURLs(t *testing.T) {
	t.Parallel()

	tide := kfui.Icon("stat/tide.svg")
	logo := kfui.ArtURL("logo/kf.webp")
	in := `a { background: url("` + kfui.ImagesBase + `icons/stat/tide.svg"); }
b { --mark: url("` + kfui.ImagesBase + `art/logo/kf.0123456789.webp"); }
c { background: url("` + kfui.ImagesBase + `icons/stat/none.svg"); }`
	want := `a { background: url("` + tide + `"); }
b { --mark: url("` + logo + `"); }
c { background: url("` + kfui.ImagesBase + `icons/stat/none.svg"); }`

	if got := kfui.RewriteAssetURLs(in); got != want {
		t.Errorf("RewriteAssetURLs =\n%s\nwant\n%s", got, want)
	}

	if got := kfui.RewriteAssetURLs(want); got != want {
		t.Errorf("a second rewrite changes the text:\n%s", got)
	}
}
