# Fonts

This file lists the fonts of the printed KeyForge cards and the fonts that
the keyforge.cards sites use. The list of card fonts comes from a study of
the printed cards and of The Crucible Online (TCO) code. Some entries are
not certain. The "Sure" column tells which.

## Card fonts

| Font | Use on the card | Sure | License | Source | We bundle it |
| --- | --- | --- | --- | --- | --- |
| Teuton (Teuton Fett) | Titles, house names, card names | Yes | Commercial | [MyFonts: Teuton, Storm Type Foundry](https://www.myfonts.com/collections/teuton-font-storm) | Yes, Teuton Fett only. See [Teuton Fett](#teuton-fett). |
| Ropa Sans | Most of the card: the traits and the type line | Yes | SIL OFL 1.1 | [Google Fonts: Ropa Sans](https://fonts.google.com/specimen/Ropa+Sans) | Yes, as KF Card: a modified Latin subset. See [KF Card](#kf-card-modified-ropa-sans). |
| Avenir | Card text | Likely | Commercial (Linotype) | Linotype, sold on MyFonts | No |
| Kirshaw | Card text: a close match to Avenir on the cards | Likely | Commercial (Kirk Font Studio) | Kirk Font Studio, sold on MyFonts | No |
| Orbitron | Logo text, such as "Vault Masters 2023" | Yes | SIL OFL 1.1 | [Google Fonts: Orbitron](https://fonts.google.com/specimen/Orbitron) | No. No site uses it. |
| Poppins | Not known. TCO code uses it. | No | SIL OFL 1.1 | [Google Fonts: Poppins](https://fonts.google.com/specimen/Poppins) | No. No site uses it. |
| Bombardier | Power and armor numbers (TCO code) | Likely | Free (dafont.com: "100% Free") | [dafont.com: Bombardier](https://www.dafont.com/bombardier.font) | Yes, a subset of digits |

Do not bundle Avenir or Kirshaw. They are commercial fonts, and we have no
license for them. The sites show the card text in the system font.

## Where the sites use the fonts

| Font | Where | File |
| --- | --- | --- |
| Teuton Fett | The page name and h1 of each site, and `var(--mk-font-heading)` | `font/TeutonFett-Regular.woff` |
| Teuton Fett | The title of the link preview images and of the deck list image | `preview/fonts/TeutonFett-Regular.ttf` |
| KF Card | The card names, the set name and the labels of the deck list image | `decklist/fonts/KFCard-Regular-subset.ttf` |
| KF Card | `var(--kf-font-card)`: the type and the traits on the sites | `font/KFCard-Regular-subset.woff2` |
| Bombardier | `var(--kf-font-stat)`: the power and the armor numbers on the sites | `font/Bombardier-subset.woff2` |

`NewSite` puts `font/card.css` in the head of each page. The sheet has the
`@font-face` rules of KF Card and Bombardier, and the two custom
properties. The page inlines the sheet, and each `url()` becomes the
versioned URL of the font, with a cache of one year (`immutable`). A
browser gets a font only when the page shows text in it.

To use a card font on a site, set `font-family: var(--kf-font-stat)` or
`font-family: var(--kf-font-card)` on the element. Or put the class `kf-stat`
(`kfui.ClassStat`) or `kf-card-font` (`kfui.ClassCardFont`) on it. The
card view (`cardview`) puts `kf-card-font` on the type and
the traits.

## Teuton Fett

Teuton is a commercial family by František Štorm (Storm Type Foundry). The
font file says `Copyright 2001, Frantisek Storm, <www.stormtype.com.> All
rights reserved.`

The repositories have no record of a license for our copy. The font came
into keyforge-amasser in commit `10ebbb4` ("chore(amasser): add
TeutonFett-Regular font", 2026-09-27), with no source and no license file.
keyforge-ui and login copied it from there.

On 2026-12-05 the owner of the sites decided to keep Teuton Fett on the
sites and in the images. Use Teuton Fett for the titles and the house
names. Do not add other Teuton weights.

### The added Teuton Fett letters

The original font has the Latin-1 Supplement and the Latin Extended-A
letters, but no Vietnamese letters. A Vietnamese deck name, such as "Người
Bắt Chó Liếng Vạn Gỗ", showed in Inter in the deck list image and in the
system font on the sites. On 2026-12-13 the owner asked for the accented
letters of the deck names in Teuton Fett.

`cmd/teuton-font/build.py` adds 252 letters to the font:

- Ð and Đ: D with the bar of the hyphen across the stem.
- Ơ, ơ, Ư and ư, and the Vietnamese letters U+1EA0 to U+1EF9.
- The other letters of Latin Extended-B and Latin Extended Additional that
  are a base letter and the marks of the font, such as Ǎ, ǘ and ḍ.

The script makes each letter as outlines, because CFF has no composite
glyphs. It starts from the letter with the first mark if the font has it
(for example â for ấ), so the font's own marks keep their places. A second
mark goes above the first. An acute, a grave or a hook after a circumflex
goes at the top right of the circumflex. The hook above is the hook of the
question mark, made smaller. The horn is the comma, turned by 180 degrees.
The dot below is the dot accent, under the base. A new letter takes the
kerning classes of its base letter.

The script does not add Þ, þ, ĸ and ſ. They need new outlines, and no deck
name uses them. `TestTitleFontCoverage` in `preview/font_test.go` checks
the letters.

### Make Teuton Fett

Run the script on the original font, from the repository root. The
original is in git: `git show 25b0883:preview/fonts/TeutonFett-Regular.ttf`.

```sh
uv venv /tmp/ft && uv pip install -p /tmp/ft fonttools brotli
git show 25b0883:preview/fonts/TeutonFett-Regular.ttf > /tmp/teuton.ttf
/tmp/ft/bin/python cmd/teuton-font/build.py /tmp/teuton.ttf \
  preview/fonts/TeutonFett-Regular.ttf font/TeutonFett-Regular.woff
```

## Bundled files

### KF Card (modified Ropa Sans)

Ropa Sans is by Botio Nikoltchev (Lettersoup). The license is the SIL Open
Font License 1.1 (OFL), in `font/KFCard-OFL.txt` and
`decklist/fonts/OFL.txt` (from `google/fonts`, `ofl/ropasans/OFL.txt`).

Ropa Sans 1.100 does not have all the accented Latin letters. For example,
it has Ă but not Ŏ, so the browser drew "Văst Stŏik" in two fonts. KF Card
is Ropa Sans with the missing letters added. The OFL gives "Ropa Sans" as a
Reserved Font Name. A modified font must not use that name, so the
modified font has a new name: "KF Card". The name tells the use of the
font (`--kf-font-card`, `kf-card-font`) and has no part of the Reserved Font
Name. The copyright notice of the font and the license files keep the
original notice and add a modification notice.

The source file was downloaded on 2026-12-05 from the Google Fonts CSS
`https://fonts.googleapis.com/css2?family=Ropa+Sans` with the user agent
`curl/8`.

| Item | Value |
| --- | --- |
| Source file | `https://fonts.gstatic.com/s/ropasans/v16/EYqxmaNOzLlWtsZSScyKWg.ttf` |
| Source SHA-256 | `4d6a39bf8eb4342fc6be401564e2332e972f68262a48cda633e90af2ec154eb2` |
| Family | `KF Card`, PostScript name `KFCard-Regular`, version `Version 1.100; KF Card 1` |
| Tools | fontTools 4.69.1 (`ttx`, `pyftsubset`), `cmd/kf-card-font` |
| Subset | The Latin letters: `U+0000-024F, U+0259, U+02BB-02BC, U+02C6, U+02DA, U+02DC, U+1E00-1EFF, U+2000-206F, U+20AC, U+2122, U+2190-2193, U+2212, U+2215, U+FEFF, U+FFFD` |

A card name with a letter outside the font shows in the fallback font:
Inter in the deck list image, and the system font on the sites.

#### The added letters

`cmd/kf-card-font` adds 387 letters. `TestCardFontCoverage` in
`decklist/font_test.go` checks them.

- Latin-1 Supplement: Ropa Sans has all the letters.
- Latin Extended-A: all the letters but ſ (U+017F). The tool adds 42
  letters, for example Ĉ, Ĝ, Ĥ, Ĵ, Ŝ, Ŭ, Ŏ, Ĕ, Ĭ, Ũ, Ŵ, Ŷ, Ħ, Ŧ, Ŀ, Ĳ, ĸ,
  ŉ and Ŋ.
- Latin Extended-B: the letters of European languages, Pinyin and
  Vietnamese. These are Ǎ to ǜ, Ǟ to ǭ, ǰ, Ǵ, ǵ, Ǹ to ȗ, Ȟ, ȟ, Ȧ to ȳ, the
  digraphs Ǆ to ǌ and Ǳ to ǳ, Ơ, ơ, Ư, ư, ȷ, Ǝ, ǝ and ə (U+0259).
- Latin Extended Additional: all the letters from U+1E00 to U+1E99 and from
  U+1EA0 to U+1EF9. This includes the Vietnamese letters.

The tool makes the letters in these ways:

- A letter with a canonical decomposition (Unicode NFD) is a composite
  glyph: the base letter and the spacing marks of the font. The tool puts
  a mark above at the top anchor of the base (the `mark` feature). If the
  base has no anchor, the tool uses the middle of the base. The tool gets
  the anchor of each mark from the composites of the font, for example Ă
  for the breve. A capital or a small letter with an ascender gets the
  `.case` mark. The tool puts a second mark above the first mark. An acute,
  a grave or a hook after a circumflex goes at the right side of the
  circumflex, as in Vietnamese. On i and j, a mark above replaces the dot.
- A mark below the baseline (dot, macron, dieresis, ring, circumflex,
  breve and tilde below) is the mark above, moved below the base.
- The double grave is two graves. The inverted breve is the breve, turned
  upside down.
- The hook above (ả) and the horn (ơ, ư) are new outlines. The tool draws
  them as strokes, with the weight of the other marks.
- The dotless j (ȷ) is j without its dot.
- Ĳ, ŀ, ŉ and the digraphs are the letters of their compatibility
  decomposition, side by side. Ŀ is L with the middle dot in its open
  space.
- Ħ, ħ, Ŧ and ŧ are the base letter with a horizontal bar.
- Ŋ and ŋ are N and n with the tail of the dotless j on the right stem.
- ĸ is K, made smaller to the x-height.
- ǝ and ə are e, turned by 180 degrees. Ǝ is E, turned from left to right.

A new glyph takes the kerning classes of its base letter.

#### The letters left out

The tool does not add these letters. They need new outlines, and no
keyforge.cards text uses them.

- ſ (long s): it needs an f without the bar.
- Ə (capital schwa): a turned e at the cap height is too heavy.
- Ǥ and ǥ: the g of Ropa Sans has two bowls, so a bar does not fit.
- The other letters of Latin Extended-B, for example the African letters
  (Ɓ, Ɗ, Ƙ), Ʒ, Ǯ, ƀ, Ƶ and the letters with a stroke or a hook.
- U+1E9A to U+1E9F (ẚ, ẛ, ẜ, ẝ, ẞ, ẟ) and U+1EFA to U+1EFF (Ỻ to ỿ).
- The combining marks U+0300 to U+036F, but U+0312, U+0313 and U+0326.
  Text in the decomposed form (NFD) shows its marks in the fallback font.

#### Make KF Card

Run the steps from the root of the repository. Use a new empty directory
for the download.

1. Download the source file and check its SHA-256. The value must be the
   value of the table.

   ```sh
   dir=$(mktemp -d)
   curl -sSfo "$dir/RopaSans-Regular.ttf" \
     https://fonts.gstatic.com/s/ropasans/v16/EYqxmaNOzLlWtsZSScyKWg.ttf
   shasum -a 256 "$dir/RopaSans-Regular.ttf"
   ```

2. Write the font as a TTX (XML) file.

   ```sh
   uvx --from 'fonttools[woff]==4.69.1' ttx -o "$dir/ropa.ttx" "$dir/RopaSans-Regular.ttf"
   ```

3. Add the letters and rename the font. `-list` shows the added letters
   and the letters left out.

   ```sh
   GOWORK=off go run ./cmd/kf-card-font -in "$dir/ropa.ttx" -out "$dir/kfcard.ttx" -list
   ```

4. Compile the TTX file.

   ```sh
   uvx --from 'fonttools[woff]==4.69.1' ttx -o "$dir/KFCard-Regular.ttf" "$dir/kfcard.ttx"
   ```

5. Make the subsets (see [Make the subsets](#make-the-subsets)) from
   `$dir/KFCard-Regular.ttf`. Write them to
   `decklist/fonts/KFCard-Regular-subset.ttf` and
   `font/KFCard-Regular-subset.woff2`.

6. Look at the letters in the deck list image and in a browser before you
   commit the files.

### Bombardier

Bombardier is by Apostrophic Labs (2002). The download has no license
file. The dafont.com page lists the license as "100% Free". The note is in
`font/Bombardier-LICENSE.txt`.

The source file was downloaded on 2026-12-05 from
`https://dl.dafont.com/dl/?f=bombardier`.

| Item | Value |
| --- | --- |
| Source file | `BOMBARD_.ttf` in the dafont.com ZIP file |
| Source SHA-256 | `28d43f3c4c77189c64fa1d19efb2663096969992b893ebcd18e40be47315f067` |
| Subset | The digits and the power signs: `U+0020, U+002B, U+002D, U+0030-0039, U+0058, U+0078, U+2212` |

### Make the subsets

Use `pyftsubset` of fontTools. Run the commands below for each font, with
the unicodes of the table above.

```sh
uvx --from 'fonttools[woff]' pyftsubset <source>.ttf --unicodes='<ranges>' \
  --layout-features='*' --output-file=<name>-subset.ttf
uvx --from 'fonttools[woff]' pyftsubset <source>.ttf --unicodes='<ranges>' \
  --layout-features='*' --flavor=woff2 --output-file=<name>-subset.woff2
```

If you change a range, change the `unicode-range` in `font/card.css` too.
