# swift.render: saturation

Repeated blind reviews of the area `swift.render` (8 files, 944 lines) at the frozen commit
`130c31de85`, with no fixes between them, from `codex`.
Each occasion is one review, or one ingested report; its findings are matched against the ledger of distinct
defects so far. Reviews stop once fewer than 1 defect per thousand lines is estimated unseen, the chance that the next occasion
finds something new falls under 20%, the next defect would cost over $0.26, or 40 occasions have run.
Stopped: the next defect would cost about $0.27, over the limit of $0.26 (4× the $0.07 going rate). The next defect should cost about $0.27. `skulkr ledger report swift.render` rewrites this file from the ledger.

## Yield by occasion

The estimates on each row are Chao2 over every occasion up to it. "Unseen" is the estimated number of defects no
occasion has found; "next-new" is the chance the next occasion's finding is one of them. "$/defect" is what every
occasion up to the row has cost, divided by the distinct defects found so far.

|   # | source | findings | new | distinct |  Q1 |  Q2 | est. total | unseen | next-new |  cost | $/defect | minutes |
|----:|--------|---------:|----:|---------:|----:|----:|-----------:|-------:|---------:|------:|---------:|--------:|
|   1 | codex  |        5 |   5 |        5 |   5 |   0 |          – |      – |        – | $0.22 |    $0.04 |     1.9 |
|   2 | codex  |        5 |   1 |        6 |   2 |   4 |        6.3 |    0.3 |     4.0% | $0.25 |    $0.08 |     1.9 |
|   3 | codex  |        6 |   1 |        7 |   2 |   1 |        7.3 |    0.3 |     8.3% | $0.24 |    $0.10 |     2.0 |
|   4 | codex  |        4 |   4 |       11 |   6 |   1 |       16.6 |    5.6 |    27.0% | $0.32 |    $0.09 |     1.7 |
|   5 | codex  |        3 |   2 |       13 |   7 |   2 |       22.8 |    9.8 |    26.6% | $0.32 |    $0.10 |     1.8 |
|   6 | codex  |        4 |   1 |       14 |   6 |   3 |       19.0 |    5.0 |    18.5% | $0.32 |    $0.12 |     1.9 |
|   7 | codex  |        4 |   1 |       15 |   6 |   3 |       20.1 |    5.1 |    16.6% | $0.35 |    $0.13 |     1.9 |
|   8 | codex  |        3 |   2 |       17 |   8 |   3 |       26.3 |    9.3 |    21.3% | $0.31 |    $0.14 |     1.7 |
|   9 | codex  |        3 |   3 |       20 |  11 |   3 |       37.9 |   17.9 |    27.8% | $0.37 |    $0.13 |     2.0 |
|  10 | codex  |        3 |   1 |       21 |  10 |   5 |       30.0 |    9.0 |    22.5% | $0.33 |    $0.14 |     1.8 |
|  11 | codex  |        3 |   1 |       22 |  11 |   3 |       40.3 |   18.3 |    24.3% | $0.31 |    $0.15 |     1.8 |
|  12 | codex  |        3 |   0 |       22 |  10 |   4 |       33.5 |   11.5 |    20.3% | $0.37 |    $0.17 |     1.9 |
|  13 | codex  |        3 |   0 |       22 |  10 |   3 |       37.4 |   15.4 |    19.4% | $0.36 |    $0.18 |     2.2 |
|  14 | codex  |        2 |   2 |       24 |  12 |   3 |       46.3 |   22.3 |    22.7% | $0.46 |    $0.19 |     2.7 |
|  15 | codex  |        3 |   2 |       26 |  13 |   4 |       45.7 |   19.7 |    23.1% | $0.36 |    $0.19 |     2.3 |
|  16 | codex  |        4 |   1 |       27 |  12 |   5 |       40.5 |   13.5 |    19.6% | $0.51 |    $0.20 |     3.6 |

## Estimates

Chao2 over one source is a floor for what that reviewer can find: its reviews resemble each other, so it misses
the same things every time. Chapman between two sources is better while they find different kinds of defect.

| over        | estimator | occasions | distinct | est. total | unseen | next-new | overlap |
|-------------|-----------|----------:|---------:|-----------:|-------:|---------:|--------:|
| codex       | Chao2     |         3 |        5 |        5.7 |    0.7 |    11.1% |       – |
| all sources | Chao2     |        16 |       27 |       16.0 |   13.5 |    19.6% |       – |

## Defects

Each source's column counts the occasions that found the defect.

| id  | defect                                                                                                                               | where                                                               | first | codex | severity |
|-----|--------------------------------------------------------------------------------------------------------------------------------------|---------------------------------------------------------------------|------:|------:|----------|
| D1  | Failed watches expose JSON from their failed responses                                                                               | internal/backend/swiftappkit/render/results.go:124 (emitDecode)     |     1 |     3 | medium   |
| D2  | Reading a fallback state recomputes earlier states exponentially                                                                     | internal/backend/swiftappkit/render/states.go:49 (emitStateList)    |     1 |     3 | medium   |
| D3  | A field's indent is accepted and then discarded                                                                                      | internal/backend/swiftappkit/render/menu.go:146 (menuGen.body)      |     1 |     3 | medium   |
| D4  | Literal badge lists reject documented placement interpolation                                                                        | internal/backend/swiftappkit/render/badge.go:29 (itemBadges)        |     1 |     3 | medium   |
| D5  | Quit buttons silently discard unsupported menu-item keys                                                                             | internal/backend/swiftappkit/render/quit.go:49 (emitQuit)           |     1 |     1 | medium   |
| D6  | Computed positive font sizes can render below the supported minimum                                                                  | internal/backend/swiftappkit/render/look.go:35 (itemLook)           |     2 |     2 | low      |
| D7  | A documented digit-bearing watch name emits an invalid Swift type                                                                    | internal/backend/swiftappkit/render/results.go:10 (emitResultTypes) |     3 |     1 | medium   |
| D8  | A Swift action's type can be shadowed by the generated menu array                                                                    | internal/backend/swiftappkit/render/menu.go:269 (action)            |     4 |     5 | low      |
| D9  | Quit button labels bypass menu text interpolation                                                                                    | internal/backend/swiftappkit/render/quit.go:49 (emitQuit)           |     4 |     3 | medium   |
| D10 | An empty each expression silently turns a repeater into a single row                                                                 | internal/backend/swiftappkit/render/menu.go:86 (item)               |     4 |     2 | medium   |
| D11 | Empty menu conditions silently take their omitted defaults                                                                           | internal/backend/swiftappkit/render/look.go:42 (itemLook)           |     4 |     1 | medium   |
| D12 | Expression-backed badges silently discard misspelled fields in declared shapes                                                       | internal/backend/swiftappkit/render/badge.go:55 (badgesFromExpr)    |     5 |     1 | medium   |
| D13 | LaunchAgent identity is blank while the first poll is pending                                                                        | internal/backend/swiftappkit/render/results.go:33 (emitResultTypes) |     5 |     2 | low      |
| D14 | Menu shortcuts follow the active keyboard layout                                                                                     | internal/backend/swiftappkit/render/look.go:98 (keyCombo)           |     6 |     1 | medium   |
| D15 | A POST action can advertise JSON while sending an empty body                                                                         | internal/backend/swiftappkit/render/menu.go:279 (menuGen.action)    |     7 |     1 | medium   |
| D16 | A poll can erase a search already being typed or move it to another field                                                            | internal/backend/swiftappkit/render/menu.go:226 (menuGen.field)     |     8 |     1 | medium   |
| D17 | A failed quit-button action leaves watch results stale until the next scheduled poll                                                 | internal/backend/swiftappkit/render/quit.go:49 (emitQuit)           |     8 |     1 | medium   |
| D18 | A templated quit button can say Cancel and still quit the app                                                                        | internal/backend/swiftappkit/render/quit.go:62 (emitQuit)           |     9 |     5 | medium   |
| D19 | Zero-argument Swift actions reject methods callable with default arguments                                                           | internal/backend/swiftappkit/render/menu.go:63 (writeHooks)         |     9 |     1 | low      |
| D20 | A repeated search field can retain text after its action changes                                                                     | internal/backend/swiftappkit/render/menu.go:291 (field)             |     9 |     5 | medium   |
| D21 | Expression-backed badge lists whose declared shape gives a color field an invalid type are accepted and silently lose their colors   | internal/backend/swiftappkit/render/badge.go:60 (badgesFromExpr)    |    10 |     1 | low      |
| D22 | A Swift action cannot name a type declared with an escaped keyword                                                                   | internal/backend/swiftappkit/render/menu.go:61 (writeHooks)         |    11 |     3 | low      |
| D23 | An expression-backed badge whose declared shape gives the label a boolean type is accepted, builds, and displays the boolean as text | internal/backend/swiftappkit/render/badge.go:56 (badgesFromExpr)    |    14 |     3 | low      |
| D24 | An untyped expression-backed badge treats the JSON string "false" as plain                                                           | internal/backend/swiftappkit/render/badge.go:74 (badgesFromExpr)    |    14 |     1 | low      |
| D25 | A hand-written MainActor helper shadows the actor used to invoke Swift actions                                                       | internal/backend/swiftappkit/render/menu.go:72 (writeHooks)         |    15 |     2 | low      |
| D26 | An action stays clickable when its interpolated label is empty                                                                       | internal/backend/swiftappkit/render/menu.go:266 (menuGen.body)      |    15 |     2 | medium   |
| D27 | A global hotkey can swallow a menu item's shortcut on another keyboard layout                                                        | internal/backend/swiftappkit/render/look.go:98 (keyCombo)           |    16 |     1 | medium   |
