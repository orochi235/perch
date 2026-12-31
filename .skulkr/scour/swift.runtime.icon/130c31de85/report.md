# swift.runtime.icon: saturation

Repeated blind reviews of the area `swift.runtime.icon` (2 files, 451 lines) at the frozen commit
`130c31de85`, with no fixes between them, from `codex`.
Each occasion is one review, or one ingested report; its findings are matched against the ledger of distinct
defects so far. Reviews stop once fewer than 1 defect per thousand lines is estimated unseen, the chance that the next occasion
finds something new falls under 20%, the next defect would cost over $0.26, or 40 occasions have run.
Stopped: the next defect would cost about $0.26, over the limit of $0.26 (4× the $0.07 going rate). The next defect should cost about $0.26. `skulkr ledger report swift.runtime.icon` rewrites this file from the ledger.

## Yield by occasion

The estimates on each row are Chao2 over every occasion up to it. "Unseen" is the estimated number of defects no
occasion has found; "next-new" is the chance the next occasion's finding is one of them. "$/defect" is what every
occasion up to the row has cost, divided by the distinct defects found so far.

|   # | source | findings | new | distinct |  Q1 |  Q2 | est. total | unseen | next-new |  cost | $/defect | minutes |
|----:|--------|---------:|----:|---------:|----:|----:|-----------:|-------:|---------:|------:|---------:|--------:|
|   1 | codex  |        9 |   9 |        9 |   9 |   0 |          – |      – |        – | $0.11 |    $0.01 |     0.8 |
|   2 | codex  |        7 |   0 |        9 |   2 |   7 |        9.1 |    0.1 |     1.6% | $0.16 |    $0.03 |     1.2 |
|   3 | codex  |        8 |   1 |       10 |   2 |   2 |       10.7 |    0.7 |     4.2% | $0.17 |    $0.04 |     1.4 |
|   4 | codex  |        7 |   7 |       17 |   9 |   2 |       32.2 |   15.2 |    25.3% | $0.18 |    $0.04 |     0.9 |
|   5 | codex  |        6 |   4 |       21 |  11 |   4 |       33.1 |   12.1 |    25.2% | $0.20 |    $0.04 |     0.9 |
|   6 | codex  |        5 |   1 |       22 |   9 |   6 |       27.6 |    5.6 |    16.9% | $0.19 |    $0.05 |     0.9 |
|   7 | codex  |        5 |   2 |       24 |  10 |   6 |       31.1 |    7.1 |    17.7% | $0.19 |    $0.05 |     0.7 |
|   8 | codex  |        5 |   1 |       25 |   9 |   7 |       30.1 |    5.1 |    14.2% | $0.19 |    $0.06 |     0.9 |
|   9 | codex  |        5 |   5 |       30 |  14 |   7 |       42.4 |   12.4 |    21.8% | $0.24 |    $0.05 |     1.2 |
|  10 | codex  |        4 |   1 |       31 |  12 |  10 |       37.5 |    6.5 |    16.6% | $0.22 |    $0.06 |     1.0 |
|  11 | codex  |        3 |   0 |       31 |  12 |   7 |       40.4 |    9.4 |    16.8% | $0.25 |    $0.07 |     1.5 |
|  12 | codex  |        4 |   1 |       32 |  12 |   8 |       40.3 |    8.3 |    15.7% | $0.24 |    $0.07 |     1.3 |

## Estimates

Chao2 over one source is a floor for what that reviewer can find: its reviews resemble each other, so it misses
the same things every time. Chapman between two sources is better while they find different kinds of defect.

| over        | estimator | occasions | distinct | est. total | unseen | next-new | overlap |
|-------------|-----------|----------:|---------:|-----------:|-------:|---------:|--------:|
| codex       | Chao2     |         4 |        7 |        8.1 |    1.1 |    15.3% |       – |
| all sources | Chao2     |        12 |       32 |       12.0 |    8.3 |    15.7% |       – |

## Defects

Each source's column counts the occasions that found the defect.

| id  | defect                                                                                                                     | where                                                                                                                                                      | first | codex | severity |
|-----|----------------------------------------------------------------------------------------------------------------------------|------------------------------------------------------------------------------------------------------------------------------------------------------------|------:|------:|----------|
| D1  | Each discarded PerchKit status item leaves notification observers behind                                                   | internal/backend/swiftappkit/runtime/icon/StatusItem.swift:75 (TintPainter.paint)                                                                          |     1 |     3 | medium   |
| D2  | PerchKit tint painters overwrite each other's menu colors                                                                  | internal/backend/swiftappkit/runtime/icon/Icon.swift:329 (MenuGlass.follow)                                                                                |     1 |     3 | medium   |
| D3  | Zero-opacity dots still punch a hole in the icon                                                                           | internal/backend/swiftappkit/runtime/icon/Icon.swift:244 (Tint.dot)                                                                                        |     1 |     3 | medium   |
| D4  | Clearing a PerchKit tint rewrites the app's title                                                                          | internal/backend/swiftappkit/runtime/icon/StatusItem.swift:72 (TintPainter.paint)                                                                          |     1 |     3 | low      |
| D5  | Wrapped PerchKit badges disappear on title-only status items                                                               | internal/backend/swiftappkit/runtime/icon/Icon.swift:294 (StatusButton.paint)                                                                              |     1 |     3 | medium   |
| D6  | Mid-gray backgrounds select the lower-contrast ink                                                                         | internal/backend/swiftappkit/runtime/icon/Icon.swift:164 (Tint.ink)                                                                                        |     1 |     3 | medium   |
| D7  | Status artwork is drawn at a different height than the schema promises                                                     | internal/backend/swiftappkit/runtime/icon/Icon.swift:23 (MenuIcon.image)                                                                                   |     1 |     2 | low      |
| D8  | A large dot is clipped on narrow artwork                                                                                   | internal/backend/swiftappkit/runtime/icon/Icon.swift:237 (Tint.dot)                                                                                        |     1 |     1 | low      |
| D9  | Invalid hex preferences can replace a valid app tint                                                                       | internal/backend/swiftappkit/runtime/icon/Icon.swift:171 (Tint.base)                                                                                       |     1 |     2 | low      |
| D10 | Dark artwork is selected using the app appearance instead of the drawing surface's appearance                              | internal/backend/swiftappkit/runtime/icon/Icon.swift:98 (MenuIcon.load)                                                                                    |     3 |     1 | medium   |
| D11 | A tinted menu window can carry its tint into a different menu                                                              | internal/backend/swiftappkit/runtime/icon/Icon.swift:389 (MenuGlass.follow)                                                                                |     4 |     3 | medium   |
| D12 | A high-opacity chip does not choose dark artwork for its own background                                                    | internal/backend/swiftappkit/runtime/icon/Icon.swift:284 (Tint.chip)                                                                                       |     4 |     1 | medium   |
| D13 | Moving focus between displays inside one app leaves a colored status item faded incorrectly                                | internal/backend/swiftappkit/runtime/icon/Icon.swift:354 (StatusButton.follow)                                                                             |     4 |     1 | medium   |
| D14 | Replacing the menu while it tracks can leave the chip permanently clear                                                    | internal/backend/swiftappkit/runtime/icon/Icon.swift:363 (StatusButton.track)                                                                              |     4 |     5 | medium   |
| D15 | A title explicitly cleared under a wrapped chip comes back when tint is cleared                                            | internal/backend/swiftappkit/runtime/icon/StatusItem.swift:76 (TintPainter.paint)                                                                          |     4 |     2 | medium   |
| D16 | First applying a chip during menu tracking draws its patch over the open-menu highlight                                    | internal/backend/swiftappkit/runtime/icon/StatusItem.swift:78 (TintPainter.paint)                                                                          |     4 |     2 | low      |
| D17 | Clearing tint does not restore a button's attributed title                                                                 | internal/backend/swiftappkit/runtime/icon/StatusItem.swift:74 (TintPainter.paint)                                                                          |     4 |     1 | low      |
| D18 | A wrapped chip badge disappears from the status item's accessible text                                                     | internal/backend/swiftappkit/runtime/icon/Icon.swift:345 (StatusButton.paint)                                                                              |     5 |     1 | medium   |
| D19 | Clearing PerchKit tint leaves the app's button opacity overridden                                                          | internal/backend/swiftappkit/runtime/icon/StatusItem.swift:87 (TintPainter.paint)                                                                          |     5 |     2 | medium   |
| D20 | A PerchKit dot rewrites the title even when no badge is supplied                                                           | internal/backend/swiftappkit/runtime/icon/StatusItem.swift:78 (TintPainter.paint)                                                                          |     5 |     3 | low      |
| D21 | A colored symbol chooses contrast before it knows the menu appearance                                                      | internal/backend/swiftappkit/runtime/icon/Icon.swift:55 (MenuIcon.colored)                                                                                 |     5 |     2 | low      |
| D22 | A glyph tint at zero opacity hides the status symbol                                                                       | internal/backend/swiftappkit/runtime/icon/Icon.swift:232 (Tint.apply)                                                                                      |     6 |     1 | medium   |
| D23 | Wrapped multiline status badges are clipped                                                                                | internal/backend/swiftappkit/runtime/icon/Icon.swift:290 (Tint.chip)                                                                                       |     7 |     2 | medium   |
| D24 | A menu that opts out of tint loses its explicit appearance                                                                 | internal/backend/swiftappkit/runtime/icon/Icon.swift:396 (MenuGlass.follow)                                                                                |     7 |     1 | low      |
| D25 | PerchKit dots and chips lose the foreground of custom template icons                                                       | internal/backend/swiftappkit/runtime/icon/Icon.swift:229 (Tint.apply)                                                                                      |     8 |     1 | medium   |
| D26 | Clearing a PerchKit tint while its menu is open can leave that menu tinted                                                 | internal/backend/swiftappkit/runtime/icon/StatusItem.swift:124 (TintPainter.paint)                                                                         |     9 |     3 | medium   |
| D27 | Setting a new button title equal to the displayed badge is not recognized as the app's own title, so the new title is lost | internal/backend/swiftappkit/runtime/icon/StatusItem.swift:53 (Covered.own), internal/backend/swiftappkit/runtime/icon/StatusItem.swift:67 (Covered.clear) |     9 |     2 | low      |
| D28 | An overlapping image position explicitly selected by the app is overwritten when the tint is cleared                       | internal/backend/swiftappkit/runtime/icon/StatusItem.swift:90 (TintPainter.position)                                                                       |     9 |     4 | low      |
| D29 | Other popup menus can inherit the status menu's tint                                                                       | internal/backend/swiftappkit/runtime/icon/Icon.swift:526 (MenuGlass.follow)                                                                                |     9 |     4 | medium   |
| D30 | A reused popup window can keep drawing the tint into its old glass view                                                    | internal/backend/swiftappkit/runtime/icon/Icon.swift:530 (MenuGlass.follow)                                                                                |     9 |     1 | low      |
| D31 | Status badges discard whitespace beyond the line break itself when a multiline badge is collapsed to one line              | internal/backend/swiftappkit/runtime/icon/Icon.swift:452 (StatusButton.oneLine)                                                                            |    10 |     1 | low      |
| D32 | Setting a new PerchKit tint while the menu is open does not tint that menu until another window update occurs              | internal/backend/swiftappkit/runtime/icon/StatusItem.swift:25 (NSStatusItem.perchTint)                                                                     |    12 |     1 | medium   |
