# keyforge-ui

Conventions for this repository. The vocabulary is in
[CONTEXT.md](CONTEXT.md).

## Validation

Run `mage ci:fix && mage ci:check` before you call work done. It must print
`ALL GREEN`.

## Rules

- **Use a new browser feature as an enhancement.** A Baseline Newly available
  feature is allowed if the page still works without it. Do not add a
  polyfill. Do not use a feature that only one browser engine has.
- **Hold configuration, not components.** Put a component, a script or a
  style in mklv-ui. Put only KeyForge values and texts here: themes, the
  favicon template, the logo, the registry, the texts and the settings.
- **Do not let the sites drift.** A site sets only what is its own: its
  intro, its credits, its storage keys and its help. The rest comes from
  `NewSite`.
- **A theme never ships below the contrast minimums.** Do not skip
  `TestThemesPassContrast`. Change the seed of a theme that fails.
- **Keep the privacy section true.** Change the cookies and the privacy
  texts in the same change as a new cookie, storage key or server data
  (project-standards ADR 0012).
- **Commit the preview images.** Run `mage previews` after a change to a
  look or to the registry. Look at each image before you commit it.
- **Use "KeyFordle" with a capital F.**
- **Give each shared icon or art file its hashed address.** Use `Icon`,
  `ArtURL`, `Asset` or `BucketURL`, never `IconBase` plus a name. After a
  keyforge-data `icons:publish` or `art:publish`, run `mage assets:sync`
  and release (keyforge-data ADR 0016). The sites run
  `go run github.com/dmikalova/keyforge-ui/cmd/assetrefs` on their CSS and
  JS files.
