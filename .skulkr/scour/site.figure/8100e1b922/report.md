# site.figure: saturation

Repeated blind reviews of the area `site.figure` (4 files, 517 lines) at the frozen commit
`8100e1b922`, with no fixes between them, from `codex`.
Each occasion is one review, or one ingested report; its findings are matched against the ledger of distinct
defects so far. Reviews stop once fewer than 1 defect per thousand lines is estimated unseen, the chance that the next occasion
finds something new falls under 20%, the next defect would cost over $0.26, or 40 occasions have run.
Stopped: D34 has been found 5 times, so it goes to a spot fix first. The next defect should cost about $0.19. `skulkr ledger report site.figure` rewrites this file from the ledger.

## Yield by occasion

The estimates on each row are Chao2 over every occasion up to it. "Unseen" is the estimated number of defects no
occasion has found; "next-new" is the chance the next occasion's finding is one of them. "$/defect" is what every
occasion up to the row has cost, divided by the distinct defects found so far.

|   # | source | findings | new | distinct |  Q1 |  Q2 | est. total | unseen | next-new |  cost | $/defect | minutes |
|----:|--------|---------:|----:|---------:|----:|----:|-----------:|-------:|---------:|------:|---------:|--------:|
|   1 | codex  |       13 |  13 |       13 |  13 |   0 |          – |      – |        – | $0.14 |    $0.01 |     2.2 |
|   2 | codex  |       13 |   2 |       15 |   4 |  11 |       15.4 |    0.4 |     2.4% | $0.22 |    $0.02 |     3.5 |
|   3 | codex  |        9 |   0 |       15 |   3 |   4 |       15.8 |    0.8 |     3.7% | $0.18 |    $0.04 |     4.0 |
|   4 | codex  |        9 |   9 |       24 |  12 |   4 |       37.5 |   13.5 |    22.3% | $0.25 |    $0.03 |     1.4 |
|   5 | codex  |       10 |   3 |       27 |   7 |  12 |       28.6 |    1.6 |     6.9% | $0.26 |    $0.04 |     1.4 |
|   6 | codex  |       11 |   3 |       30 |   8 |   7 |       33.8 |    3.8 |     8.8% | $0.25 |    $0.04 |     1.5 |
|   7 | codex  |        9 |   2 |       32 |  10 |   5 |       40.6 |    8.6 |    11.1% | $0.24 |    $0.05 |     1.5 |
|   8 | codex  |       10 |   1 |       33 |   9 |   7 |       38.1 |    5.1 |     8.5% | $0.27 |    $0.05 |     1.5 |
|   9 | codex  |        7 |   7 |       40 |  16 |   7 |       56.3 |   16.3 |    15.3% | $0.43 |    $0.06 |     2.8 |
|  10 | codex  |        6 |   3 |       43 |  16 |  10 |       54.5 |   11.5 |    14.0% | $0.36 |    $0.06 |     2.4 |
|  11 | codex  |        8 |   2 |       45 |  15 |  10 |       55.2 |   10.2 |    12.3% | $0.32 |    $0.06 |     2.2 |
|  12 | codex  |        6 |   1 |       46 |  15 |  10 |       56.3 |   10.3 |    11.7% | $0.30 |    $0.07 |     1.9 |
|  13 | codex  |        8 |   2 |       48 |  15 |  12 |       56.7 |    8.7 |    10.8% | $0.34 |    $0.07 |     2.1 |

## Estimates

Chao2 over one source is a floor for what that reviewer can find: its reviews resemble each other, so it misses
the same things every time. Chapman between two sources is better while they find different kinds of defect.

| over        | estimator | occasions | distinct | est. total | unseen | next-new | overlap |
|-------------|-----------|----------:|---------:|-----------:|-------:|---------:|--------:|
| codex       | Chao2     |         5 |       15 |       17.9 |    2.9 |    12.1% |       – |
| all sources | Chao2     |        13 |       48 |       13.0 |    8.7 |    10.8% |       – |

## Defects

Each source's column counts the occasions that found the defect.

| id  | defect                                                                                         | where                                                     | first | codex | severity |
|-----|------------------------------------------------------------------------------------------------|-----------------------------------------------------------|------:|------:|----------|
| D1  | A disabled submenu still opens in the docs preview                                             | internal/site/figure/figure.go:183 (nodeHTML)             |     1 |     3 | medium   |
| D2  | Window and Swift actions get an empty command tooltip                                          | internal/site/figure/figure.go:240 (actionText)           |     1 |     3 | medium   |
| D3  | Accent tint recolors the whole preview glyph                                                   | internal/site/figure/tint.go:32 (tintAttrs)               |     1 |     2 | medium   |
| D4  | Opaque tints keep the default ink on chips and menus                                           | internal/site/figure/tint.go:36 (tintAttrs)               |     1 |     3 | medium   |
| D5  | Escaped double quotes terminate highlighting before the string ends                            | internal/site/figure/highlight.go:107 (closingQuote)      |     1 |     3 | low      |
| D6  | A search field disappears when its placeholder resolves to empty                               | internal/site/figure/figure.go:157 (nodeHTML)             |     1 |     3 | medium   |
| D7  | Dot tint vanishes on preview artwork                                                           | internal/site/figure/figure.go:87 (iconHTML)              |     1 |     2 | medium   |
| D8  | Asset previews ignore dark artwork variants                                                    | internal/site/figure/figure.go:87 (iconHTML)              |     1 |     1 | low      |
| D9  | Plain data-driven badges can get a background patch                                            | internal/site/figure/figure.go:132 (withBadges)           |     1 |     2 | low      |
| D10 | Invalid expression colors are treated as valid preview colors                                  | internal/site/figure/tint.go:40 (cssColor)                |     1 |     3 | medium   |
| D11 | An apostrophe in an unquoted label starts a spurious quoted string                             | internal/site/figure/highlight.go:77 (highlightValue)     |     1 |     2 | low      |
| D12 | Plain scalar URLs and port strings are colored as mappings                                     | internal/site/figure/highlight.go:94 (highlightValue)     |     1 |     3 | low      |
| D13 | Block scalar contents are highlighted as YAML structure                                        | internal/site/figure/highlight.go:17 (HighlightYAML)      |     1 |     3 | low      |
| D14 | Menu previews omit the checkmark column on ordinary rows                                       | internal/site/figure/figure.go:168 (nodeHTML)             |     2 |     1 | low      |
| D15 | Badge symbols stay the same size when the row font grows                                       | internal/site/figure/figure.go:128 (withBadges)           |     2 |     1 | low      |
| D16 | Hidden submenu icons can block the documentation build                                         | internal/site/figure/symbols.go:52 (MissingSymbols)       |     4 |     5 | medium   |
| D17 | Search field previews omit the magnifier                                                       | internal/site/figure/figure.go:184 (nodeHTML)             |     4 |     4 | low      |
| D18 | Transparent dots still erase part of the preview icon                                          | internal/site/figure/figure.go:76 (barHTML)               |     4 |     4 | medium   |
| D19 | Quoted YAML keys are highlighted as values                                                     | internal/site/figure/highlight.go:100 (highlighter.value) |     4 |     5 | low      |
| D20 | Trailing spaces break multiline plain-scalar highlighting                                      | internal/site/figure/highlight.go:149 (highlighter.value) |     4 |     5 | low      |
| D21 | Run tooltips flatten distinct argument lists                                                   | internal/site/figure/figure.go:292 (actionText)           |     4 |     2 | low      |
| D22 | Preview artwork ignores the tinted menu's appearance                                           | internal/site/figure/figure.go:103 (iconHTML)             |     4 |     5 | medium   |
| D23 | Missing dynamic artwork shows a broken image in the preview                                    | internal/site/figure/figure.go:102 (iconHTML)             |     4 |     4 | medium   |
| D24 | YAML numeric highlighting mistakes IP addresses for numbers                                    | internal/site/figure/highlight.go:205 (isNumber)          |     4 |     5 | low      |
| D25 | An empty block scalar makes the highlighter swallow the next key                               | internal/site/figure/highlight.go:40 (highlighter.line)   |     5 |     1 | low      |
| D26 | CRLF line endings hide empty-valued mapping keys from the highlighter                          | internal/site/figure/highlight.go:14 (HighlightYAML)      |     5 |     2 | low      |
| D27 | Numbers in scientific notation are not highlighted as numbers                                  | internal/site/figure/highlight.go:205 (isNumber)          |     5 |     3 | low      |
| D28 | A subtitle pushes the submenu arrow onto the wrong line                                        | internal/site/figure/figure.go:205 (nodeHTML)             |     6 |     1 | medium   |
| D29 | The chip remains visibly tinted over the open-menu selection                                   | internal/site/figure/figure.go:66 (barHTML)               |     6 |     1 | medium   |
| D30 | Colored menu symbols fill the patch instead of sitting inside it                               | internal/site/figure/figure.go:109 (iconHTML)             |     6 |     2 | low      |
| D31 | Pill badge symbols touch their text                                                            | internal/site/figure/figure.go:146 (withBadges)           |     7 |     1 | low      |
| D32 | A plain scalar starting with a number is colored as two different YAML types                   | internal/site/figure/highlight.go:144 (value)             |     7 |     1 | low      |
| D33 | Long pill badges can wrap onto multiple lines                                                  | internal/site/figure/figure.go:150 (withBadges)           |     8 |     1 | low      |
| D34 | Status preview skips the runtime's badge whitespace normalization                              | internal/site/figure/figure.go:94 (barHTML)               |     9 |     5 | low      |
| D35 | Run tooltips turn environment assignments with spaces into command names                       | internal/site/figure/figure.go:334 (commandLine)          |     9 |     5 | low      |
| D36 | Dynamic artwork previews can show a file the app refuses to draw                               | internal/site/figure/figure.go:220 (nodeHTML)             |     9 |     2 | low      |
| D37 | Inline YAML document starts hide the structure of the opening mapping from the highlighter     | internal/site/figure/highlight.go:168 (line)              |     9 |     5 | low      |
| D38 | Explicit YAML mapping keys lose their key highlighting                                         | internal/site/figure/highlight.go:241 (value)             |     9 |     2 | low      |
| D39 | Menu label previews collapse intentional spaces inside labels                                  | internal/site/figure/figure.go:218 (nodeHTML)             |     9 |     1 | low      |
| D40 | Plain badges inherit label weight in the preview                                               | internal/site/figure/figure.go:158 (withBadges)           |     9 |     2 | low      |
| D41 | A comment immediately after a flow separator is read as YAML content                           | internal/site/figure/highlight.go:196 (highlighter.value) |    10 |     1 | low      |
| D42 | Colons in flow-list arguments are highlighted as mapping separators                            | internal/site/figure/highlight.go:293 (endsKey)           |    10 |     1 | low      |
| D43 | Dark artwork can change a preview's icon width                                                 | internal/site/figure/figure.go:113 (iconHTML)             |    10 |     4 | low      |
| D44 | An anchored key can turn literal text into a highlighted comment                               | internal/site/figure/highlight.go:215 (value)             |    11 |     1 | low      |
| D45 | Strongly tinted menus change their text color while keeping the opposite background appearance | internal/site/figure/figure.go:48 (HTML)                  |    11 |     2 | medium   |
| D46 | A plain label reading separator is highlighted as a menu directive                             | internal/site/figure/highlight.go:74 (class)              |    12 |     2 | low      |
| D47 | A dynamic menu icon that resolves to an unknown SF Symbol aborts the docs build                | internal/site/figure/symbols.go:53 (MissingSymbols)       |    13 |     1 | medium   |
| D48 | Bodyless POST tooltips describe an empty object of the verb                                    | internal/site/figure/figure.go:316 (actionText)           |    13 |     1 | low      |
