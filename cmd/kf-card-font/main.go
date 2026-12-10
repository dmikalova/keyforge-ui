// Command kf-card-font makes KF Card, the card font of the keyforge.cards
// sites, from a TTX dump of Ropa Sans Regular. It adds the accented Latin
// letters that Ropa Sans lacks as composites of a base letter and marks,
// and it renames the font, as the SIL Open Font License asks of a modified
// version. docs/fonts.md has the steps.
package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"strings"
)

// Family is the name of the modified font. "Ropa Sans" is a Reserved Font
// Name of the license, so the modified font cannot use it.
const (
	Family   = "KF Card"
	PSName   = "KFCard-Regular"
	notice   = "Modified in 2026 for keyforge.cards as KF Card: added accented Latin letters."
	version  = "Version 1.100; KF Card 1"
	uniqueID = "1.100;KFC;KFCard-Regular"
)

func main() {
	in := flag.String("in", "", "the TTX dump of Ropa Sans Regular")
	out := flag.String("out", "", "the TTX file to write")
	list := flag.Bool("list", false, "print the added letters and the letters left out")
	flag.Parse()

	if err := run(*in, *out, *list); err != nil {
		log.Fatal(err)
	}
}

func run(in, out string, list bool) error {
	src, err := os.ReadFile(in)
	if err != nil {
		return err
	}

	f, err := parseFont(string(src))
	if err != nil {
		return err
	}

	b := newBuilder(f)
	b.helpers()

	if err := b.specials(); err != nil {
		return err
	}

	b.composeAll()

	if err := f.apply(b.glyphs); err != nil {
		return err
	}

	f.rename()

	if list {
		printList(b)
	}

	return os.WriteFile(out, []byte(strings.Join(f.lines, "\n")), 0o600)
}

func printList(b *builder) {
	var sb strings.Builder

	added := b.sorted()
	for _, g := range added {
		sb.WriteRune(g.code)
	}

	fmt.Printf("added %d letters:\n%s\n", len(added), sb.String())
	fmt.Printf("left out %d letters:\n%s\n", len(b.skip), strings.Join(b.skip, "\n"))
}

// rename sets the names of the name table to the modified font. It keeps
// the copyright notice and adds the modification notice to it.
func (f *font) rename() {
	id := ""

	for i, line := range f.lines {
		t := strings.TrimSpace(line)

		if strings.HasPrefix(t, "<namerecord ") {
			id = reNameID.FindStringSubmatch(t)[1]

			continue
		}

		if id == "" {
			continue
		}

		indent := line[:len(line)-len(strings.TrimLeft(line, " "))]

		switch id {
		case "0":
			f.lines[i] = line + " " + notice
		case "1":
			f.lines[i] = indent + Family
		case "3":
			f.lines[i] = indent + uniqueID
		case "4":
			f.lines[i] = indent + Family + " Regular"
		case "5":
			f.lines[i] = indent + version
		case "6":
			f.lines[i] = indent + PSName
		}

		id = ""
	}
}
