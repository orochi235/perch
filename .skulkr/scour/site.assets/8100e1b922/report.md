# site.assets: saturation

Repeated blind reviews of the area `site.assets` (2 files, 440 lines) at the frozen commit
`8100e1b922`, with no fixes between them, from `codex`.
Each occasion is one review, or one ingested report; its findings are matched against the ledger of distinct
defects so far. Reviews stop once fewer than 1 defect per thousand lines is estimated unseen, the chance that the next occasion
finds something new falls under 20%, the next defect would cost over $1.35, or 40 occasions have run.
Stopped: the next occasion's chance of a new finding is under 20% (3.7%). The next defect should cost about $0.49. `skulkr scour report site.assets` rewrites this file from the ledger.

## Yield by occasion

The estimates on each row are Chao2 over every occasion up to it. "Unseen" is the estimated number of defects no
occasion has found; "next-new" is the chance the next occasion's finding is one of them. "$/defect" is what every
occasion up to the row has cost, divided by the distinct defects found so far.

|   # | source | findings | new | distinct |  Q1 |  Q2 | est. total | unseen | next-new |  cost | $/defect | minutes |
|----:|--------|---------:|----:|---------:|----:|----:|-----------:|-------:|---------:|------:|---------:|--------:|
|   1 | codex  |       10 |  10 |       10 |  10 |   0 |          – |      – |        – | $0.12 |    $0.01 |     1.9 |
|   2 | codex  |        8 |   1 |       11 |   4 |   7 |       11.6 |    0.6 |     4.9% | $0.19 |    $0.03 |     2.1 |
|   3 | codex  |        9 |   2 |       13 |   3 |   6 |       13.5 |    0.5 |     3.7% | $0.18 |    $0.04 |     2.9 |

## Estimates

Chao2 over one source is a floor for what that reviewer can find: its reviews resemble each other, so it misses
the same things every time. Chapman between two sources is better while they find different kinds of defect.

| over        | estimator | occasions | distinct | est. total | unseen | next-new | overlap |
|-------------|-----------|----------:|---------:|-----------:|-------:|---------:|--------:|
| codex       | Chao2     |         3 |       13 |       13.5 |    0.5 |     3.7% |       – |
| all sources | Chao2     |         3 |       13 |        3.0 |    0.5 |     3.7% |       – |

## Defects

Each source's column counts the occasions that found the defect.

| id  | defect                                                                | where                                                                                                            | first | codex | severity |
|-----|-----------------------------------------------------------------------|------------------------------------------------------------------------------------------------------------------|------:|------:|----------|
| D1  | Desktop job submenus extend past the right edge of the viewport       | internal/site/assets/site.css:339 (`.submenu`)                                                                   |     1 |     3 | medium   |
| D2  | Disabled submenu previews still open and highlight                    | internal/site/assets/site.css:348 (`.row.sub:hover > .submenu`)                                                  |     1 |     2 | medium   |
| D3  | Submenu styles override disabled rows and headers                     | internal/site/assets/site.css:349 (`.submenu .row`)                                                              |     1 |     2 | low      |
| D4  | Sticky header covers headings reached through documentation links     | internal/site/assets/site.css:71 (`.top`)                                                                        |     1 |     2 | medium   |
| D5  | Status tint dots disappear on artwork                                 | internal/site/assets/site.css:299 (`.tint-dot .icon::after`)                                                     |     1 |     2 | medium   |
| D6  | Accent tint colors the entire preview symbol                          | internal/site/assets/site.css:295 (`.tint-glyph .icon, .tint-accent .icon`)                                      |     1 |     3 | medium   |
| D7  | Opaque chip and menu previews omit the contrasting foreground         | internal/site/assets/site.css:296 (`.tint-chip .icon`), internal/site/assets/site.css:325 (`.menu-tinted .menu`) |     1 |     3 | medium   |
| D8  | State buttons leave their selection invisible to assistive technology | internal/site/assets/layout.html:51 (preview click handler)                                                      |     1 |     3 | medium   |
| D9  | A shortcut can spill out of a row with a subtitle                     | internal/site/assets/site.css:331 (`.row > .key`)                                                                |     1 |     2 | low      |
| D10 | YAML comments are too faint to read at the default code size          | internal/site/assets/site.css:190 (`.yaml .c`)                                                                   |     1 |     2 | low      |
| D11 | On mobile, keyboard focus jumps past the article to the sidebar       | internal/site/assets/site.css:376 (mobile .sidebar)                                                              |     2 |     1 | low      |
| D12 | The header navigation overflows narrow phone viewports                | internal/site/assets/site.css:92 (.top-nav)                                                                      |     3 |     1 | medium   |
| D13 | Wide schema tables push the document beyond phone viewports           | internal/site/assets/site.css:197 (table)                                                                        |     3 |     1 | medium   |
