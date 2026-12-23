# swift.render: saturation

Repeated blind reviews of the area `swift.render` (8 files, 944 lines) at the frozen commit
`130c31de85`, with no fixes between them, from `codex`.
Each occasion is one review, or one ingested report; its findings are matched against the ledger of distinct
defects so far. Reviews stop once fewer than 1 defect per thousand lines is estimated unseen, the chance that the next occasion
finds something new falls under 20%, the next defect would cost over $0.41, or 40 occasions have run.
Stopped: fewer than 1 defect per thousand lines estimated unseen (0.35). The next defect should cost about $0.11. `skulkr scour report swift.render` rewrites this file from the ledger.

## Yield by occasion

The estimates on each row are Chao2 over every occasion up to it. "Unseen" is the estimated number of defects no
occasion has found; "next-new" is the chance the next occasion's finding is one of them. "$/defect" is what every
occasion up to the row has cost, divided by the distinct defects found so far.

|   # | source | findings | new | distinct |  Q1 |  Q2 | est. total | unseen | next-new |  cost | $/defect | minutes |
|----:|--------|---------:|----:|---------:|----:|----:|-----------:|-------:|---------:|------:|---------:|--------:|
|   1 | codex  |        5 |   5 |        5 |   5 |   0 |          – |      – |        – | $0.22 |    $0.04 |     1.9 |
|   2 | codex  |        5 |   1 |        6 |   2 |   4 |        6.3 |    0.3 |     4.0% | $0.25 |    $0.08 |     1.9 |
|   3 | codex  |        6 |   1 |        7 |   2 |   1 |        7.3 |    0.3 |     8.3% | $0.24 |    $0.10 |     2.0 |

## Estimates

Chao2 over one source is a floor for what that reviewer can find: its reviews resemble each other, so it misses
the same things every time. Chapman between two sources is better while they find different kinds of defect.

| over        | estimator | occasions | distinct | est. total | unseen | next-new | overlap |
|-------------|-----------|----------:|---------:|-----------:|-------:|---------:|--------:|
| codex       | Chao2     |         3 |        7 |        7.3 |    0.3 |     8.3% |       – |
| all sources | Chao2     |         3 |        7 |        3.0 |    0.3 |     8.3% |       – |

## Defects

Each source's column counts the occasions that found the defect.

| id  | defect                                                              | where                                                               | first | codex | severity |
|-----|---------------------------------------------------------------------|---------------------------------------------------------------------|------:|------:|----------|
| D1  | Failed watches expose JSON from their failed responses              | internal/backend/swiftappkit/render/results.go:124 (emitDecode)     |     1 |     3 | medium   |
| D2  | Reading a fallback state recomputes earlier states exponentially    | internal/backend/swiftappkit/render/states.go:49 (emitStateList)    |     1 |     3 | medium   |
| D3  | A field's indent is accepted and then discarded                     | internal/backend/swiftappkit/render/menu.go:146 (menuGen.body)      |     1 |     3 | medium   |
| D4  | Literal badge lists reject documented placement interpolation       | internal/backend/swiftappkit/render/badge.go:29 (itemBadges)        |     1 |     3 | medium   |
| D5  | Quit buttons silently discard unsupported menu-item keys            | internal/backend/swiftappkit/render/quit.go:49 (emitQuit)           |     1 |     1 | medium   |
| D6  | Computed positive font sizes can render below the supported minimum | internal/backend/swiftappkit/render/look.go:35 (itemLook)           |     2 |     2 | low      |
| D7  | A documented digit-bearing watch name emits an invalid Swift type   | internal/backend/swiftappkit/render/results.go:10 (emitResultTypes) |     3 |     1 | medium   |
