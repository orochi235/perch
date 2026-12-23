# swift.runtime.icon: saturation

Repeated blind reviews of the area `swift.runtime.icon` (2 files, 451 lines) at the frozen commit
`130c31de85`, with no fixes between them, from `codex`.
Each occasion is one review, or one ingested report; its findings are matched against the ledger of distinct
defects so far. Reviews stop once fewer than 1 defect per thousand lines is estimated unseen, the chance that the next occasion
finds something new falls under 20%, the next defect would cost over $0.27, or 40 occasions have run.
Not stopped yet. The next defect should cost about $0.05. `skulkr scour report swift.runtime.icon` rewrites this file from the ledger.

## Yield by occasion

The estimates on each row are Chao2 over every occasion up to it. "Unseen" is the estimated number of defects no
occasion has found; "next-new" is the chance the next occasion's finding is one of them. "$/defect" is what every
occasion up to the row has cost, divided by the distinct defects found so far.

|   # | source | findings | new | distinct |  Q1 |  Q2 | est. total | unseen | next-new |  cost | $/defect | minutes |
|----:|--------|---------:|----:|---------:|----:|----:|-----------:|-------:|---------:|------:|---------:|--------:|
|   1 | codex  |        9 |   9 |        9 |   9 |   0 |          – |      – |        – | $0.11 |    $0.01 |     0.8 |
|   2 | codex  |        7 |   0 |        9 |   2 |   7 |        9.1 |    0.1 |     1.6% | $0.16 |    $0.03 |     1.2 |
|   3 | codex  |        8 |   1 |       10 |   2 |   2 |       10.7 |    0.7 |     4.2% | $0.17 |    $0.04 |     1.4 |

## Estimates

Chao2 over one source is a floor for what that reviewer can find: its reviews resemble each other, so it misses
the same things every time. Chapman between two sources is better while they find different kinds of defect.

| over        | estimator | occasions | distinct | est. total | unseen | next-new | overlap |
|-------------|-----------|----------:|---------:|-----------:|-------:|---------:|--------:|
| codex       | Chao2     |         3 |       10 |       10.7 |    0.7 |     4.2% |       – |
| all sources | Chao2     |         3 |       10 |        3.0 |    0.7 |     4.2% |       – |

## Defects

Each source's column counts the occasions that found the defect.

| id  | defect                                                                                        | where                                                                             | first | codex | severity |
|-----|-----------------------------------------------------------------------------------------------|-----------------------------------------------------------------------------------|------:|------:|----------|
| D1  | Each discarded PerchKit status item leaves notification observers behind                      | internal/backend/swiftappkit/runtime/icon/StatusItem.swift:75 (TintPainter.paint) |     1 |     3 | medium   |
| D2  | PerchKit tint painters overwrite each other's menu colors                                     | internal/backend/swiftappkit/runtime/icon/Icon.swift:329 (MenuGlass.follow)       |     1 |     3 | medium   |
| D3  | Zero-opacity dots still punch a hole in the icon                                              | internal/backend/swiftappkit/runtime/icon/Icon.swift:244 (Tint.dot)               |     1 |     3 | medium   |
| D4  | Clearing a PerchKit tint rewrites the app's title                                             | internal/backend/swiftappkit/runtime/icon/StatusItem.swift:72 (TintPainter.paint) |     1 |     3 | low      |
| D5  | Wrapped PerchKit badges disappear on title-only status items                                  | internal/backend/swiftappkit/runtime/icon/Icon.swift:294 (StatusButton.paint)     |     1 |     3 | medium   |
| D6  | Mid-gray backgrounds select the lower-contrast ink                                            | internal/backend/swiftappkit/runtime/icon/Icon.swift:164 (Tint.ink)               |     1 |     3 | medium   |
| D7  | Status artwork is drawn at a different height than the schema promises                        | internal/backend/swiftappkit/runtime/icon/Icon.swift:23 (MenuIcon.image)          |     1 |     2 | low      |
| D8  | A large dot is clipped on narrow artwork                                                      | internal/backend/swiftappkit/runtime/icon/Icon.swift:237 (Tint.dot)               |     1 |     1 | low      |
| D9  | Invalid hex preferences can replace a valid app tint                                          | internal/backend/swiftappkit/runtime/icon/Icon.swift:171 (Tint.base)              |     1 |     2 | low      |
| D10 | Dark artwork is selected using the app appearance instead of the drawing surface's appearance | internal/backend/swiftappkit/runtime/icon/Icon.swift:98 (MenuIcon.load)           |     3 |     1 | medium   |
