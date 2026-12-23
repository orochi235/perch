# swift.runtime.menu: saturation

Repeated blind reviews of the area `swift.runtime.menu` (4 files, 387 lines) at the frozen commit
`130c31de85`, with no fixes between them, from `codex`.
Each occasion is one review, or one ingested report; its findings are matched against the ledger of distinct
defects so far. Reviews stop once fewer than 1 defect per thousand lines is estimated unseen, the chance that the next occasion
finds something new falls under 20%, the next defect would cost over $0.27, or 40 occasions have run.
Not stopped yet. The next defect should cost about $0.07. `skulkr scour report swift.runtime.menu` rewrites this file from the ledger.

## Yield by occasion

The estimates on each row are Chao2 over every occasion up to it. "Unseen" is the estimated number of defects no
occasion has found; "next-new" is the chance the next occasion's finding is one of them. "$/defect" is what every
occasion up to the row has cost, divided by the distinct defects found so far.

|   # | source | findings | new | distinct |  Q1 |  Q2 | est. total | unseen | next-new |  cost | $/defect | minutes |
|----:|--------|---------:|----:|---------:|----:|----:|-----------:|-------:|---------:|------:|---------:|--------:|
|   1 | codex  |        3 |   3 |        3 |   3 |   0 |          – |      – |        – | $0.14 |    $0.05 |     1.2 |
|   2 | codex  |        4 |   2 |        5 |   3 |   2 |        6.1 |    1.1 |    18.4% | $0.19 |    $0.06 |     1.1 |
|   3 | codex  |        7 |   3 |        8 |   4 |   2 |       10.7 |    2.7 |    19.0% | $0.18 |    $0.06 |     1.6 |

## Estimates

Chao2 over one source is a floor for what that reviewer can find: its reviews resemble each other, so it misses
the same things every time. Chapman between two sources is better while they find different kinds of defect.

| over        | estimator | occasions | distinct | est. total | unseen | next-new | overlap |
|-------------|-----------|----------:|---------:|-----------:|-------:|---------:|--------:|
| codex       | Chao2     |         3 |        8 |       10.7 |    2.7 |    19.0% |       – |
| all sources | Chao2     |         3 |        8 |        3.0 |    2.7 |    19.0% |       – |

## Defects

Each source's column counts the occasions that found the defect.

| id  | defect                                                                 | where                                                                                    | first | codex | severity |
|-----|------------------------------------------------------------------------|------------------------------------------------------------------------------------------|------:|------:|----------|
| D1  | An untyped indent can crash the app when the menu opens                | internal/backend/swiftappkit/runtime/menu/Menu.swift:58 (Draw.look)                      |     1 |     2 | medium   |
| D2  | Expression-driven font sizes can render below the documented minimum   | internal/backend/swiftappkit/runtime/menu/Look.swift:27 (Look.font)                      |     1 |     3 | medium   |
| D3  | A field silently discards indent expressions, including invalid ones   | internal/backend/swiftappkit/runtime/menu/Menu.swift:122 (Draw.menu)                     |     1 |     3 | medium   |
| D4  | A poll can replace the search field while the user is typing           | internal/backend/swiftappkit/runtime/menu/Menu.swift:90 (Draw.menu)                      |     2 |     2 | medium   |
| D5  | A medium-gray badge chooses low-contrast white text                    | internal/backend/swiftappkit/runtime/menu/Badge.swift:73 (Badges.pill)                   |     2 |     1 | low      |
| D6  | Every visible search field schedules itself to take the keyboard       | internal/backend/swiftappkit/runtime/menu/Field.swift:48 (FocusView.viewDidMoveToWindow) |     3 |     1 | medium   |
| D7  | Status menu shortcuts become main-menu shortcuts when a window is open | internal/backend/swiftappkit/runtime/menu/Menu.swift:60 (Draw.look)                      |     3 |     1 | medium   |
| D8  | Multiline badge text is drawn inside a single-line image               | internal/backend/swiftappkit/runtime/menu/Badge.swift:79 (Badges.pill)                   |     3 |     1 | low      |
