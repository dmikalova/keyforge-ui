package decklist

import (
	"context"
	"fmt"
	"io"
	"net/http"

	"golang.org/x/image/font/opentype"

	kfui "github.com/dmikalova/keyforge-ui"
)

// FontPaths are the fallback fonts of a deck name in the public bucket, in
// the order to try (keyforge-data assets/fonts/SOURCES.md): Chinese, Korean
// and Thai.
var FontPaths = []string{
	"fonts/noto-sans-sc/v41/NotoSansSC-Bold-subset.ttf",
	"fonts/noto-sans-kr/v40/NotoSansKR-Bold-subset.ttf",
	"fonts/noto-sans-thai/v29/NotoSansThai-Bold.ttf",
}

// maxFont is the largest font file that FetchFonts reads.
const maxFont = 16 << 20

// FetchFonts gets and parses the fallback fonts of FontPaths from the
// public bucket. Pass them to New. They are about 5 MB, so get them once,
// and only when a deck name needs them (NeedsFallback).
func FetchFonts(ctx context.Context, client *http.Client) ([]*opentype.Font, error) {
	out := make([]*opentype.Font, 0, len(FontPaths))

	for _, p := range FontPaths {
		f, err := fetchFont(ctx, client, kfui.PublicBucket+p)
		if err != nil {
			return nil, err
		}

		out = append(out, f)
	}

	return out, nil
}

func fetchFont(ctx context.Context, client *http.Client, url string) (*opentype.Font, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}

	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}

	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("decklist: get %s: %s", url, resp.Status)
	}

	b, err := io.ReadAll(io.LimitReader(resp.Body, maxFont))
	if err != nil {
		return nil, err
	}

	f, err := opentype.Parse(b)
	if err != nil {
		return nil, fmt.Errorf("decklist: parse %s: %w", url, err)
	}

	return f, nil
}

// NeedsFallback reports whether TeutonFett and Inter cannot draw the name,
// so the image needs the fallback fonts.
func NeedsFallback(name string) bool {
	fs, err := sharedFonts()
	if err != nil {
		return false
	}

	return !covers(fs.heading, name) && !covers(fs.bold, name)
}
