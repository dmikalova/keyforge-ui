# keyforge-ui

The KeyForge layer on [mklv-ui](https://github.com/dmikalova/mklv-ui). The
keyforge.cards sites use it. It holds only configuration and text:

- The house themes: the default theme and one theme for each house, in
  dark and light. The default mode is System.
- The favicon template: the MKLV key. The header shows it as the mark.
- The flat KeyForge logo in the public bucket, with an outline in light mode.
- The heading font, TeutonFett, on the page name and on h1. NewSite serves
  it under `/static/kfui/` with a versioned URL. A site uses
  `var(--mk-font-heading)` on its other headings.
- The app registry: the name, host, repository, description and group of
  each site.
- The standard texts: the Ghost Galaxy disclaimer, the credits, the
  cookies and the privacy statements.
- The cookie and domain settings.
- The dev commands that sample the house colors from the card images.

The components and their behavior are in mklv-ui. Do not add a component
here.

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
- The About dialog gets the disclaimer, the cookies (`kf-theme`,
  `kf-theme-mode`, and `tz` with `TZ`), the request logs, the feedback
  line, the source link and the link to keyforge.cards.

| Function or value  | Use                                                     |
| ------------------ | ------------------------------------------------------- |
| `NewSite`          | The frame of a site, with the themes and the texts      |
| `Themes`           | The theme bundle alone                                  |
| `ThemeConfig`      | The theme config, from `theme/themes.json`              |
| `Apps`, `AppByID`  | The app registry                                        |
| `Groups`, `InGroup`| The groups of the landing page                          |
| `Logo`             | The flat KeyForge logo                                  |
| `HeadingFont`      | The heading font, TeutonFett                            |
| `Disclaimer`       | The notice of the rights of Ghost Galaxy                |
| `Credit*`          | The standard credits                                    |
| `Cookie*`          | The cookies of the privacy section                      |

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

## Development

Run `mage ci:fix && mage ci:check`. It must print `ALL GREEN`.
