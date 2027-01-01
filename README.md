# keyforge-ui

The KeyForge layer on [mklv-ui](https://github.com/dmikalova/mklv-ui). The
keyforge.cards sites use it. It holds only configuration and text:

- The house themes: the default theme and one theme for each house, in
  dark and light. The default mode is System.
- The favicon template: the MKLV key. The header shows it as the mark.
- The text logo "KeyForge" before the page name, in the heading font.
- The heading font, TeutonFett, on the page name and on h1. NewSite serves
  it under `/static/kfui/` with a versioned URL. A site uses
  `var(--mk-font-heading)` on its other headings.
- The card fonts: Bombardier for the power and the armor numbers, and Ropa
  Sans for the type and the traits. A site uses `var(--kf-font-stat)` and
  `var(--kf-font-card)`. See [docs/fonts.md](docs/fonts.md) for the fonts
  of the cards and their licenses.
- The app registry: the name, host, repository, description and group of
  each site.
- The standard texts: the Ghost Galaxy disclaimer, the credits, the
  cookies and the privacy statements.
- The cookie and domain settings.
- The dev commands that sample the house colors from the card images.
- The preview images of the apps: the link preview and the tile picture,
  made by `mage previews` and embedded.
- The links to the gallery: `GalleryCardURL` is the card page of a card.
  `PeekURL` is the standard card view of a card as an HTML fragment from
  the gallery, for a site without card data. The mark icons come from the
  keyforge-data icons (`MarkIcon`).
- The card view of every site: package `cardview`. `cardview.Card` holds
  the facts, the text of each printing, the sets, the Menagerie packets
  and the related cards. `Standard` gives the options of the standard
  view: the title links to the gallery, and the view has no set list. The
  deck pages, the gallery peek fragment and the games show it. A site
  with the plain fields of a card only fills in `cardview.Basic`, and
  `Basic.Card` makes the card view. `TypeValue` is the type of a card: a
  reference card shows the kind of its group, such as "Prophecy" or
  "Tide", with its icon. `Options` hold what differs by site:
  the gallery filter buttons (`Value`), the links to other cards
  (`CardLink`), the set filters and the All Sets view (`SetEnd`,
  `SetsEnd`, `SetsAfter`), no set list (`HideSets`), and every printing
  or the shown one (`AllPrints`). A site that shows no packets or related
  cards leaves them empty. Without the options, the sets and the related
  cards link to the gallery in a new tab. The style sheet is
  `CardViewCSS`. Each site that shows a card view puts it in its styles.

The components and their behavior are in mklv-ui. Do not add a component
here. The card view (`cardview`) is the one exception: it shows KeyForge
data, and every site shows it.

## Use it in a site

```go
site, err := kfui.NewSite(kfui.Site{
    App:      kfui.Gallery,
    Static:   staticFS,
    Title:    "KeyForge card gallery",
    Intro:    aboutIntro(),
    Credits:  []layout.Credit{kfui.CreditMasterVault, kfui.CreditDatastar},
    Storage:  []layout.Entry{{Name: "kfsearch.size", Purpose: "the card size"}},
    Feedback: true,
    Styles:   []string{"css/app.css"},
})
```

`NewSite` builds the themes and returns a `*layout.Site`:

- `site.Files` serves the static files of the site, the mklv-ui assets and
  the themes. Route `GET /static/` to `site.Files.Handler()`.
- Render each page in `layout.Shell(site, page)`.
- Set `Gate` on a site behind the `gate` package of mklv-ui. Each page then
  loads the gate cookie script, with the cookie on `Domain`. Give `Domain` to
  the `gate.Config` of the site too.
- The About dialog gets the disclaimer, the cookies (`kf-theme`,
  `kf-theme-mode`, and `tz` with `TZ`), the request logs, the feedback
  line, the source link, the link to keyforge.cards, and the links to the
  privacy policy and the terms of use (`PrivacyURL`, `TermsURL`).

| Function or value  | Use                                                     |
| ------------------ | ------------------------------------------------------- |
| `NewSite`          | The frame of a site, with the themes and the texts      |
| `Themes`           | The theme bundle alone                                  |
| `ThemeConfig`      | The theme config, from `theme/themes.json`              |
| `Apps`, `AppByID`  | The app registry                                        |
| `Services`         | The services, such as Login: not on the landing page    |
| `Groups`, `InGroup`| The groups of the landing page                          |
| `LogoText`         | The text logo before the page name: "KeyForge"          |
| `HeadingFont`      | The heading font, TeutonFett                            |
| `CardFontsCSS`     | The style sheet of the card fonts                       |
| `CardViewCSS`      | The style sheet of the card view of `cardview`          |
| `Disclaimer`       | The notice of the rights of Ghost Galaxy                |
| `Credit*`          | The standard credits                                    |
| `Cookie*`          | The cookies of the privacy section                      |
| `App.OG`           | The link preview of an app: versioned URL, size and alt |
| `App.PreviewFile`  | The static name of the link preview, for `/og.webp`     |
| `App.TileFile`     | The static name of the tile picture (with TileMaskFile) |
| `App.PreviewTitle` | The large title of the previews of the app              |
| `Previews`         | The embedded preview images                             |

## Change the house themes

The themes are in `theme/themes.json`, in the mklv-theme config format.

1. Edit `theme/samples.json`: the card images of each house and the
   regions of the card frame.
2. Run `mage theme:sample`. It reads the colors from the images and writes
   them into `theme/themes.json`.
3. Run `mage theme:preview`. It shows every theme side by side, in dark and
   light, with its card.
4. Run `mage ci:check`. `TestThemesPassContrast` builds every theme in both
   modes. It fails if a theme fails a contrast pair. Then change the seed.

A site gets the new themes when it takes the new release. The sites commit
no theme files.

## Change the preview images

The previews of each app are in `previews/`, all WebP: `<app>.webp`
(1200×630) for the link preview, in the default dark theme, and the picture
of the landing page tile (600×600): `<app>-tile.webp` with its alpha mask
`<app>-mask.webp`. The
landing page lays the picture over the theme colors of the reader and adds
`App.PreviewTitle` as text, so the tile follows the theme. `NewSite` serves
the files under `/static/kfui/previews/`.

1. Edit the look of the app in `preview/preview.go`: the images (bucket
   paths), the picture (`Draw`: `Anatomy`, `Flow`, `CardBack`, `CardGrid`,
   `Board` in `preview/art.go`; `PageBoardStyle` is the look of the Bingo page), the logo and the letter tiles.
2. Run `mage previews`. It gets the card art from the public bucket and
   draws the images with the mklv-ui `preview` package. A missing card
   image fails the run.
3. Look at the images, then commit them.

An app in `liveTiles` (Chains, Bingo) serves its own tile of the day at
`LiveTilePath` and `LiveMaskPath` (`kfpreview.TileLayer`), with CORS, and
`App.LiveTile` gives the URLs to the landing page.

An app in `randomTiles` (Decks, Cards) serves a random tile at the same
paths with `kfpreview.RandomTile`. The landing page puts one seed
(`RandomTileSeed`, 0 to `TileSeeds`-1) in the `s` parameter of the picture
URL and of the mask URL, so the two match. The site picks the content from
the seed, and `RandomTile` draws the pair once, keeps the pairs of the last
seeds, and lets the caches keep a seed URL for a year. A failed draw answers
503, as a tile of the day does.

A site that draws its own previews at run time, such as a day of a daily
game, uses `kfpreview.Spec` with its own look (its own cards and `Draw`)
and `preview.Render`. `OneAway` marks a bingo board one spot from a bingo.

## Development

Run `mage ci:fix && mage ci:check`. It must print `ALL GREEN`.
