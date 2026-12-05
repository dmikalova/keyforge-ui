# Fonts

This file lists the fonts of the printed KeyForge cards and the fonts that
the keyforge.cards sites use. The list of card fonts comes from a study of
the printed cards and of The Crucible Online (TCO) code. Some entries are
not certain. The "Sure" column tells which.

## Card fonts

| Font | Use on the card | Sure | License | Source | We bundle it |
| --- | --- | --- | --- | --- | --- |
| Teuton (Teuton Fett) | Titles, house names, card names | Yes | Commercial | [MyFonts: Teuton, Storm Type Foundry](https://www.myfonts.com/collections/teuton-font-storm) | Yes, Teuton Fett only. See [Teuton Fett](#teuton-fett). |
| Ropa Sans | Most of the card: the traits and the type line | Yes | SIL OFL 1.1 | [Google Fonts: Ropa Sans](https://fonts.google.com/specimen/Ropa+Sans) | Yes, a Latin subset |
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
| Ropa Sans | The card names, the set name and the labels of the deck list image | `decklist/fonts/RopaSans-Regular-subset.ttf` |
| Ropa Sans | `var(--kf-font-card)`: the type and the traits on the sites | `font/RopaSans-Regular-subset.woff2` |
| Bombardier | `var(--kf-font-stat)`: the power and the armor numbers on the sites | `font/Bombardier-subset.woff2` |

`NewSite` puts `font/card.css` in the head of each page. The sheet has the
`@font-face` rules of Ropa Sans and Bombardier, and the two custom
properties. The page inlines the sheet, and each `url()` becomes the
versioned URL of the font, with a cache of one year (`immutable`). A
browser gets a font only when the page shows text in it.

To use a card font on a site, set `font-family: var(--kf-font-stat)` or
`font-family: var(--kf-font-card)` on the element. Or put the class `kf-stat`
(`kfui.ClassStat`) or `kf-card-font` (`kfui.ClassCardFont`) on it. The
card view (`Card.View`) puts them on the power, the armor, the Æmber and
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

## Bundled files

### Ropa Sans Regular

Ropa Sans is by Botio Nikoltchev (Lettersoup). The license is the SIL Open
Font License 1.1, in `font/RopaSans-OFL.txt` and `decklist/fonts/OFL.txt`
(from `google/fonts`, `ofl/ropasans/OFL.txt`).

The source file was downloaded on 2026-12-05 from the Google Fonts CSS
`https://fonts.googleapis.com/css2?family=Ropa+Sans` with the user agent
`curl/8`.

| Item | Value |
| --- | --- |
| Source file | `fonts.gstatic.com/s/ropasans/v16/EYqxmaNOzLlWtsZSScyKWg.ttf` |
| Source SHA-256 | `4d6a39bf8eb4342fc6be401564e2332e972f68262a48cda633e90af2ec154eb2` |
| Subset | The Latin letters: `U+0000-024F, U+0259, U+02BB-02BC, U+02C6, U+02DA, U+02DC, U+1E00-1EFF, U+2000-206F, U+20AC, U+2122, U+2190-2193, U+2212, U+2215, U+FEFF, U+FFFD` |

A card name with a letter outside the subset shows in the fallback font:
Inter in the deck list image, and the system font on the sites.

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
