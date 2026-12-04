package kfpreview_test

import (
	"context"
	"errors"
	"image"
	"strings"
	"testing"

	"github.com/dmikalova/mklv-ui/preview"

	kfui "github.com/dmikalova/keyforge-ui"
	kfpreview "github.com/dmikalova/keyforge-ui/preview"
)

// blank is an Images that gives a small image for each path.
func blank(_ context.Context, _ string) (image.Image, error) {
	return image.NewRGBA(image.Rect(0, 0, 70, 98)), nil
}

// TestLooks checks that each app has a look with card art.
func TestLooks(t *testing.T) {
	t.Parallel()

	for _, a := range kfui.Apps {
		l, ok := kfpreview.Looks[a.ID]
		if !ok {
			t.Errorf("%s: no look", a.ID)

			continue
		}

		if len(l.Cards) == 0 || len(l.Cards) > 7 {
			t.Errorf("%s: %d cards, want 1 to 7", a.ID, len(l.Cards))
		}

		for _, c := range l.Cards {
			if !strings.HasPrefix(c, "images/cards/") || !strings.HasSuffix(c, ".webp") {
				t.Errorf("%s: card path %q", a.ID, c)
			}
		}
	}
}

// TestSpec checks the defaults of a spec and that it draws.
func TestSpec(t *testing.T) {
	t.Parallel()

	a, _ := kfui.AppByID(kfui.Learn)

	s, err := kfpreview.Spec(context.Background(), a, kfpreview.Looks[kfui.Learn], blank)
	if err != nil {
		t.Fatal(err)
	}

	if s.Title != "Learn to play" || s.Footer != a.Host || s.Logo == nil || len(s.Cards) != 3 {
		t.Errorf("spec %q %q logo %v cards %d", s.Title, s.Footer, s.Logo != nil, len(s.Cards))
	}

	if _, err := preview.Render(s, preview.OG); err != nil {
		t.Fatal(err)
	}

	b, _ := kfui.AppByID(kfui.Bingo)

	s, err = kfpreview.Spec(context.Background(), b, kfpreview.Looks[kfui.Bingo], blank)
	if err != nil {
		t.Fatal(err)
	}

	if s.Title != b.Name || s.Subtitle != b.Description || len(s.Tiles) != 5 ||
		s.Tiles[0].Fill.A == 0 {
		t.Errorf("bingo spec %q %q tiles %+v", s.Title, s.Subtitle, s.Tiles)
	}
}

// TestSpecFailsOnMissingArt checks that a card that does not load fails
// the spec, so a preview never shows missing art.
func TestSpecFailsOnMissingArt(t *testing.T) {
	t.Parallel()

	missing := errors.New("404")
	get := func(_ context.Context, p string) (image.Image, error) {
		if strings.Contains(p, "cards/") {
			return nil, missing
		}

		return blank(context.Background(), p)
	}

	a, _ := kfui.AppByID(kfui.Chains)
	if _, err := kfpreview.Spec(
		context.Background(),
		a,
		kfpreview.Looks[kfui.Chains],
		get,
	); !errors.Is(
		err,
		missing,
	) {
		t.Errorf("Spec with missing art: %v", err)
	}
}
