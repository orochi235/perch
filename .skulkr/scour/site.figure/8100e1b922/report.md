# site.figure: saturation

Repeated blind reviews of the area `site.figure` (4 files, 517 lines) at the frozen commit
`8100e1b922`, with no fixes between them, from `codex`.
Each occasion is one review, or one ingested report; its findings are matched against the ledger of distinct
defects so far. Reviews stop once fewer than 1 defect per thousand lines is estimated unseen, the chance that the next occasion
finds something new falls under 20%, the next defect would cost over $1.35, or 40 occasions have run.
Stopped: the next occasion's chance of a new finding is under 20% (3.7%). The next defect should cost about $0.42. `skulkr scour report site.figure` rewrites this file from the ledger.

## Yield by occasion

The estimates on each row are Chao2 over every occasion up to it. "Unseen" is the estimated number of defects no
occasion has found; "next-new" is the chance the next occasion's finding is one of them. "$/defect" is what every
occasion up to the row has cost, divided by the distinct defects found so far.

|   # | source | findings | new | distinct |  Q1 |  Q2 | est. total | unseen | next-new |  cost | $/defect | minutes |
|----:|--------|---------:|----:|---------:|----:|----:|-----------:|-------:|---------:|------:|---------:|--------:|
|   1 | codex  |       13 |  13 |       13 |  13 |   0 |          – |      – |        – | $0.14 |    $0.01 |     2.2 |
|   2 | codex  |       13 |   2 |       15 |   4 |  11 |       15.4 |    0.4 |     2.4% | $0.22 |    $0.02 |     3.5 |
|   3 | codex  |        9 |   0 |       15 |   3 |   4 |       15.8 |    0.8 |     3.7% | $0.18 |    $0.04 |     4.0 |

## Estimates

Chao2 over one source is a floor for what that reviewer can find: its reviews resemble each other, so it misses
the same things every time. Chapman between two sources is better while they find different kinds of defect.

| over        | estimator | occasions | distinct | est. total | unseen | next-new | overlap |
|-------------|-----------|----------:|---------:|-----------:|-------:|---------:|--------:|
| codex       | Chao2     |         3 |       15 |       15.8 |    0.8 |     3.7% |       – |
| all sources | Chao2     |         3 |       15 |        3.0 |    0.8 |     3.7% |       – |

## Defects

Each source's column counts the occasions that found the defect.

| id  | defect                                                              | where                                                 | first | codex | severity |
|-----|---------------------------------------------------------------------|-------------------------------------------------------|------:|------:|----------|
| D1  | A disabled submenu still opens in the docs preview                  | internal/site/figure/figure.go:183 (nodeHTML)         |     1 |     3 | medium   |
| D2  | Window and Swift actions get an empty command tooltip               | internal/site/figure/figure.go:240 (actionText)       |     1 |     3 | medium   |
| D3  | Accent tint recolors the whole preview glyph                        | internal/site/figure/tint.go:32 (tintAttrs)           |     1 |     2 | medium   |
| D4  | Opaque tints keep the default ink on chips and menus                | internal/site/figure/tint.go:36 (tintAttrs)           |     1 |     3 | medium   |
| D5  | Escaped double quotes terminate highlighting before the string ends | internal/site/figure/highlight.go:107 (closingQuote)  |     1 |     3 | low      |
| D6  | A search field disappears when its placeholder resolves to empty    | internal/site/figure/figure.go:157 (nodeHTML)         |     1 |     3 | medium   |
| D7  | Dot tint vanishes on preview artwork                                | internal/site/figure/figure.go:87 (iconHTML)          |     1 |     2 | medium   |
| D8  | Asset previews ignore dark artwork variants                         | internal/site/figure/figure.go:87 (iconHTML)          |     1 |     1 | low      |
| D9  | Plain data-driven badges can get a background patch                 | internal/site/figure/figure.go:132 (withBadges)       |     1 |     2 | low      |
| D10 | Invalid expression colors are treated as valid preview colors       | internal/site/figure/tint.go:40 (cssColor)            |     1 |     3 | medium   |
| D11 | An apostrophe in an unquoted label starts a spurious quoted string  | internal/site/figure/highlight.go:77 (highlightValue) |     1 |     2 | low      |
| D12 | Plain scalar URLs and port strings are colored as mappings          | internal/site/figure/highlight.go:94 (highlightValue) |     1 |     3 | low      |
| D13 | Block scalar contents are highlighted as YAML structure             | internal/site/figure/highlight.go:17 (HighlightYAML)  |     1 |     3 | low      |
| D14 | Menu previews omit the checkmark column on ordinary rows            | internal/site/figure/figure.go:168 (nodeHTML)         |     2 |     1 | low      |
| D15 | Badge symbols stay the same size when the row font grows            | internal/site/figure/figure.go:128 (withBadges)       |     2 |     1 | low      |
