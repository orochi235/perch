# swift.runtime.menu: saturation

Repeated blind reviews of the area `swift.runtime.menu` (4 files, 387 lines) at the frozen commit
`130c31de85`, with no fixes between them, from `codex`.
Each occasion is one review, or one ingested report; its findings are matched against the ledger of distinct
defects so far. Reviews stop once fewer than 1 defect per thousand lines is estimated unseen, the chance that the next occasion
finds something new falls under 20%, the next defect would cost over $0.26, or 40 occasions have run.
Stopped: D28 has been found 5 times, so it goes to a spot fix first. The next defect should cost about $0.18. `skulkr ledger report swift.runtime.menu` rewrites this file from the ledger.

## Yield by occasion

The estimates on each row are Chao2 over every occasion up to it. "Unseen" is the estimated number of defects no
occasion has found; "next-new" is the chance the next occasion's finding is one of them. "$/defect" is what every
occasion up to the row has cost, divided by the distinct defects found so far.

|   # | source | findings | new | distinct |  Q1 |  Q2 | est. total | unseen | next-new |  cost | $/defect | minutes |
|----:|--------|---------:|----:|---------:|----:|----:|-----------:|-------:|---------:|------:|---------:|--------:|
|   1 | codex  |        3 |   3 |        3 |   3 |   0 |          – |      – |        – | $0.14 |    $0.05 |     1.2 |
|   2 | codex  |        4 |   2 |        5 |   3 |   2 |        6.1 |    1.1 |    18.4% | $0.19 |    $0.06 |     1.1 |
|   3 | codex  |        7 |   3 |        8 |   4 |   2 |       10.7 |    2.7 |    19.0% | $0.18 |    $0.06 |     1.6 |
|   4 | codex  |        6 |   4 |       10 |   6 |   1 |       15.6 |    5.6 |    31.8% | $0.20 |    $0.07 |     1.0 |
|   5 | codex  |        5 |   1 |       11 |   5 |   3 |       14.3 |    3.3 |    18.3% | $0.19 |    $0.08 |     0.9 |
|   6 | codex  |        7 |   4 |       15 |   8 |   3 |       23.9 |    8.9 |    25.8% | $0.19 |    $0.07 |     1.0 |
|   7 | codex  |        7 |   0 |       15 |   5 |   4 |       17.7 |    2.7 |    12.0% | $0.20 |    $0.09 |     1.0 |
|   8 | codex  |        6 |   1 |       15 |   5 |   2 |       20.5 |    5.5 |    12.1% | $0.17 |    $0.10 |     0.8 |
|   9 | codex  |        6 |   3 |       18 |   8 |   2 |       32.2 |   14.2 |    18.8% | $0.26 |    $0.10 |     1.7 |
|  10 | codex  |        5 |   2 |       20 |   7 |   5 |       24.4 |    4.4 |    13.4% | $0.23 |    $0.10 |     1.2 |
|  11 | codex  |        6 |   1 |       21 |   6 |   4 |       25.1 |    4.1 |    10.4% | $0.25 |    $0.10 |     1.3 |
|  12 | codex  |        3 |   0 |       21 |   6 |   4 |       25.1 |    4.1 |     9.9% | $0.20 |    $0.11 |     0.9 |
|  13 | codex  |        5 |   0 |       21 |   6 |   2 |       29.3 |    8.3 |     9.6% | $0.25 |    $0.13 |     1.5 |
|  14 | codex  |        4 |   4 |       25 |  10 |   2 |       48.2 |   23.2 |    15.4% | $0.32 |    $0.12 |     2.3 |
|  15 | codex  |        4 |   1 |       26 |   8 |   5 |       32.0 |    6.0 |    11.0% | $0.21 |    $0.12 |     1.3 |
|  16 | codex  |        4 |   3 |       29 |  11 |   4 |       43.2 |   14.2 |    14.8% | $0.29 |    $0.12 |     1.8 |
|  17 | codex  |        4 |   1 |       30 |  10 |   6 |       37.8 |    7.8 |    12.4% | $0.34 |    $0.13 |     2.5 |
|  18 | codex  |        4 |   1 |       31 |  11 |   4 |       45.3 |   14.3 |    13.4% | $0.27 |    $0.13 |     1.6 |

## Estimates

Chao2 over one source is a floor for what that reviewer can find: its reviews resemble each other, so it misses
the same things every time. Chapman between two sources is better while they find different kinds of defect.

| over        | estimator | occasions | distinct | est. total | unseen | next-new | overlap |
|-------------|-----------|----------:|---------:|-----------:|-------:|---------:|--------:|
| codex       | Chao2     |         5 |       10 |       15.0 |    5.0 |    20.8% |       – |
| all sources | Chao2     |        18 |       31 |       18.0 |   14.3 |    13.4% |       – |

## Defects

Each source's column counts the occasions that found the defect.

| id  | defect                                                                                                                       | where                                                                                    | first | codex | severity |
|-----|------------------------------------------------------------------------------------------------------------------------------|------------------------------------------------------------------------------------------|------:|------:|----------|
| D1  | An untyped indent can crash the app when the menu opens                                                                      | internal/backend/swiftappkit/runtime/menu/Menu.swift:58 (Draw.look)                      |     1 |     2 | medium   |
| D2  | Expression-driven font sizes can render below the documented minimum                                                         | internal/backend/swiftappkit/runtime/menu/Look.swift:27 (Look.font)                      |     1 |     3 | medium   |
| D3  | A field silently discards indent expressions, including invalid ones                                                         | internal/backend/swiftappkit/runtime/menu/Menu.swift:122 (Draw.menu)                     |     1 |     3 | medium   |
| D4  | A poll can replace the search field while the user is typing                                                                 | internal/backend/swiftappkit/runtime/menu/Menu.swift:90 (Draw.menu)                      |     2 |     4 | medium   |
| D5  | A medium-gray badge chooses low-contrast white text                                                                          | internal/backend/swiftappkit/runtime/menu/Badge.swift:73 (Badges.pill)                   |     2 |     1 | low      |
| D6  | Every visible search field schedules itself to take the keyboard                                                             | internal/backend/swiftappkit/runtime/menu/Field.swift:48 (FocusView.viewDidMoveToWindow) |     3 |     1 | medium   |
| D7  | Status menu shortcuts become main-menu shortcuts when a window is open                                                       | internal/backend/swiftappkit/runtime/menu/Menu.swift:60 (Draw.look)                      |     3 |     1 | medium   |
| D8  | Multiline badge text is drawn inside a single-line image                                                                     | internal/backend/swiftappkit/runtime/menu/Badge.swift:79 (Badges.pill)                   |     3 |     1 | low      |
| D9  | Pill badges delete leading and trailing line breaks and collapse consecutive breaks                                          | internal/backend/swiftappkit/runtime/menu/Badge.swift:37 (Badges.shown)                  |     4 |     5 | low      |
| D10 | A poll can submit a search against the wrong repeated row                                                                    | internal/backend/swiftappkit/runtime/menu/Menu.swift:185 (Draw.match)                    |     4 |     5 | high     |
| D11 | Refreshed submenus can reopen with the keyboard on a later field                                                             | internal/backend/swiftappkit/runtime/menu/Menu.swift:175 (Draw.refresh)                  |     4 |     3 | medium   |
| D12 | Reopening a submenu keeps its previously typed search text                                                                   | internal/backend/swiftappkit/runtime/menu/Menu.swift:130 (Draw.item)                     |     4 |     3 | medium   |
| D13 | Reordering submenu rows during a refresh can discard an active search whose field still exists                               | internal/backend/swiftappkit/runtime/menu/Menu.swift:159 (refresh)                       |     5 |     4 | medium   |
| D14 | A search field whose placeholder changes during a poll is not matched to its old self, so the in-progress query is discarded | internal/backend/swiftappkit/runtime/menu/Menu.swift:188 (Draw.match)                    |     6 |     3 | medium   |
| D15 | A submenu title that changes during a poll can cause a query to be transferred to a different submenu                        | internal/backend/swiftappkit/runtime/menu/Menu.swift:194 (Draw.match)                    |     6 |     2 | medium   |
| D16 | A field that newly becomes available in a retained submenu can open without keyboard focus                                   | internal/backend/swiftappkit/runtime/menu/Menu.swift:175 (Draw.refresh)                  |     6 |     3 | medium   |
| D17 | A poll replaces an open submenu that contains ordinary actions while the user is in it                                       | internal/backend/swiftappkit/runtime/menu/Menu.swift:148 (Draw.refresh)                  |     6 |     1 | medium   |
| D18 | A whitespace-only search query never reaches its action                                                                      | internal/backend/swiftappkit/runtime/menu/Field.swift:41 (FieldItem.enter)               |     8 |     2 | low      |
| D19 | Repeated fields can submit a draft for a different target after a poll                                                       | internal/backend/swiftappkit/runtime/menu/Menu.swift:294 (Reuse.action)                  |     9 |     5 | medium   |
| D20 | Repeated fields treat canonically equivalent command arguments as the same target, so distinct targets can be paired         | internal/backend/swiftappkit/runtime/menu/Menu.swift:326 (Reuse.pairFields)              |     9 |     5 | low      |
| D21 | Duplicate submenu titles can discard typed text during a refresh even when the field's action survives uniquely              | internal/backend/swiftappkit/runtime/menu/Menu.swift:343 (Reuse.pairSubmenus)            |     9 |     5 | medium   |
| D22 | Reused submenus keep old ancestor labels, so later polls match against stale labels                                          | internal/backend/swiftappkit/runtime/menu/Menu.swift:183 (Draw.refresh)                  |    10 |     3 | medium   |
| D23 | A search action shared with another submenu vetoes an otherwise unique match for a renamed submenu                           | internal/backend/swiftappkit/runtime/menu/Menu.swift:404 (Reuse.sole)                    |    10 |     3 | medium   |
| D24 | Plain badges ignore the label's configured font weight                                                                       | internal/backend/swiftappkit/runtime/menu/Badge.swift:53 (Badges.run)                    |    11 |     1 | low      |
| D25 | A poll can discard typed search text even though a field with an identical search action remains                             | internal/backend/swiftappkit/runtime/menu/Menu.swift:335 (Reuse.pairFields)              |    14 |     3 | medium   |
| D26 | A poll can clear a submenu's query when two unchanged search actions move independently                                      | internal/backend/swiftappkit/runtime/menu/Menu.swift:362 (Reuse.pairSubmenus)            |    14 |     3 | medium   |
| D27 | The menu item subtitle path assumes support that macOS Sonoma does not provide                                               | internal/backend/swiftappkit/runtime/menu/Menu.swift:81 (Draw.look)                      |    14 |     1 | medium   |
| D28 | Refreshing a field can leave a stale placeholder in the key the next poll matches against                                    | internal/backend/swiftappkit/runtime/menu/Field.swift:55 (FieldItem.update)              |    14 |     5 | low      |
| D29 | A repeated Swift field misses duplicate-label changes in sibling submenus                                                    | internal/backend/swiftappkit/runtime/menu/Menu.swift:324 (Reuse.pairFields)              |    15 |     1 | medium   |
| D30 | A repeated field loses its typed query when its action moves to another existing submenu                                     | internal/backend/swiftappkit/runtime/menu/Menu.swift:175 (Draw.refresh)                  |    16 |     1 | medium   |
| D31 | A change to an unused action branch clears a repeated field                                                                  | internal/backend/swiftappkit/runtime/menu/Menu.swift:337 (Reuse.pairFields)              |    16 |     2 | medium   |
| D32 | A literal newline-only pill can leave a clickable blank row                                                                  | internal/backend/swiftappkit/runtime/menu/Badge.swift:40 (Badges.shown)                  |    16 |     2 | low      |
| D33 | A repeated Swift search field can keep its typed text after its own label disappears                                         | internal/backend/swiftappkit/runtime/menu/Menu.swift:324 (Reuse.pairFields)              |    17 |     1 | medium   |
| D34 | Polling removes the highlighted action during keyboard navigation                                                            | internal/backend/swiftappkit/runtime/menu/Menu.swift:166 (Draw.refresh)                  |    18 |     1 | medium   |
