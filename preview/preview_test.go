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

		if l.Draw == nil && (len(l.Cards) == 0 || len(l.Cards) > 7) {
			t.Errorf("%s: %d cards in a fan, want 1 to 7", a.ID, len(l.Cards))
		}

		for _, c := range l.Cards {
			if !strings.HasPrefix(c, "images/") || !strings.HasSuffix(c, ".webp") {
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

	if s.Title != "Learn to play" || s.Footer != a.Host || s.Logo == nil || s.Art == nil {
		t.Errorf("spec %q %q logo %v art %v", s.Title, s.Footer, s.Logo != nil, s.Art != nil)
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

// TestOneAway checks that a marked board has no bingo, and that one spot
// more gives one.
func TestOneAway(t *testing.T) {
	t.Parallel()

	for seed := range uint64(50) {
		for _, cols := range []int{5, 6} {
			cells := make([]kfpreview.BoardCell, cols*cols)
			cells[7].Free, cells[cols+3].Free = true, true
			marked := kfpreview.OneAway(cells, cols, seed)

			if kfpreview.Bingo(marked, cols) {
				t.Fatalf("seed %d, %d columns: a bingo already", seed, cols)
			}

			near := false

			for i := range marked {
				if marked[i].Marked {
					continue
				}

				marked[i].Marked = true
				near = near || kfpreview.Bingo(marked, cols)
				marked[i].Marked = false
			}

			if !near {
				t.Errorf("seed %d, %d columns: no spot gives a bingo", seed, cols)
			}
		}
	}
}

// TestCachedImages checks that a loaded image is kept and a failure is not.
func TestCachedImages(t *testing.T) {
	t.Parallel()

	calls := 0
	get := kfpreview.CachedImages(func(_ context.Context, p string) (image.Image, error) {
		calls++
		if p == "bad" {
			return nil, errors.New("404")
		}

		return image.NewRGBA(image.Rect(0, 0, 1, 1)), nil
	})

	for _, p := range []string{"a", "a", "bad", "bad"} {
		_, _ = get(context.Background(), p)
	}

	if calls != 3 {
		t.Errorf("%d loads, want 3", calls)
	}
}
