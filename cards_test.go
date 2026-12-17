package kfui_test

import (
	"testing"

	kfui "github.com/dmikalova/keyforge-ui"
)

func TestGalleryURLs(t *testing.T) {
	t.Parallel()

	if got := kfui.GalleryCardURL(
		"Æmber Imp",
	); got != "https://gallery.keyforge.cards/card/%C3%86mber%20Imp" {
		t.Errorf("GalleryCardURL = %s", got)
	}

	if got := kfui.PeekURL(
		"Æmber Imp",
	); got != "https://gallery.keyforge.cards/peek/%C3%86mber%20Imp" {
		t.Errorf("PeekURL = %s", got)
	}
}

func TestKeywordIcon(t *testing.T) {
	t.Parallel()

	if got := kfui.KeywordIcon("splash-attack"); got != kfui.IconBase+"keyword/splash-attack.svg" {
		t.Errorf("splash-attack icon %q", got)
	}

	for _, k := range []string{"entrench", "overwhelmed"} {
		if got := kfui.KeywordIcon(k); got != kfui.IconBase+"keyword/"+k+".svg" {
			t.Errorf("%s icon %q", k, got)
		}
	}

	if got := kfui.KeywordIcon("rage"); got != "" {
		t.Errorf("unknown keyword icon %q", got)
	}
}

func TestMarkIcons(t *testing.T) {
	t.Parallel()

	for _, c := range []struct{ got, want string }{
		{kfui.MarkIcon("maverick"), kfui.IconBase + "mark/maverick.svg"},
		{kfui.MarkIcon("Legacy"), kfui.IconBase + "mark/legacy.svg"},
		{kfui.MarkIcon("Unique"), kfui.IconBase + "mark/unique.svg"},
		{kfui.MarkIcon("revenant"), kfui.IconBase + "mark/revenant.svg"},
		{kfui.MarkIcon("anomaly"), ""},
	} {
		if c.got != c.want {
			t.Errorf("icon %q, want %q", c.got, c.want)
		}
	}
}

func TestAbilityIcon(t *testing.T) {
	t.Parallel()

	if got := kfui.AbilityIcon("beforefight"); got != kfui.IconBase+"ability/beforefight.svg" {
		t.Errorf("beforefight: %q", got)
	}

	if got := kfui.AbilityIcon("rage"); got != "" {
		t.Errorf("rage: %q", got)
	}
}
