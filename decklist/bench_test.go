package decklist

import (
	"testing"
)

// The benchmarks draw the sample deck with warm icons, as a server does
// after the first image.
func BenchmarkRenderOG(b *testing.B) {
	r := New(NewIcons((&fakeSource{}).get))
	d := sample()

	for b.Loop() {
		if _, err := r.Render(b.Context(), d, OG); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkJPEGOG(b *testing.B) {
	r := New(NewIcons((&fakeSource{}).get))
	d := sample()

	for b.Loop() {
		if _, err := r.JPEG(b.Context(), d, OG, OGLimit); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkPNGPrint(b *testing.B) {
	r := New(NewIcons((&fakeSource{}).get))
	d := sample()

	for b.Loop() {
		if _, err := r.PNG(b.Context(), d, Print); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkWebPPrint(b *testing.B) {
	r := New(NewIcons((&fakeSource{}).get))
	d := sample()

	for b.Loop() {
		if _, err := r.WebP(b.Context(), d, Print); err != nil {
			b.Fatal(err)
		}
	}
}
