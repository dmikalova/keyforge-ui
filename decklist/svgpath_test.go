package decklist

import "testing"

func TestArcPath(t *testing.T) {
	cases := map[string]string{
		"M1 2a.955.955 0 0 0-.127-.488 1778.49 1778.49 0 0 0-4.31-6.817z": "M 1 2a .955 .955 0 0 0 -.127 -.488 a 1778.49 1778.49 0 0 0 -4.31 -6.817z",
		"a1 1 0 01.5.5":     "a 1 1 0 0 1 .5 .5",
		"A2,2,0,1,1,3e-1,4": "A 2 2 0 1 1 3e-1 4",
	}

	for in, want := range cases {
		if got := arcPath(in); got != want {
			t.Errorf("arcPath(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestSplitArcsKeepsPathsWithoutArcs(t *testing.T) {
	in := `<path d="M1 2l3 4z"/>`
	if got := string(splitArcs([]byte(in))); got != in {
		t.Errorf("splitArcs changed %q to %q", in, got)
	}
}
