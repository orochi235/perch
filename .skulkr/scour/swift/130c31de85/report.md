# swift: saturation

Repeated blind reviews of the area `swift` (5 files, 552 lines) at the frozen commit
`130c31de85`, with no fixes between them, from `codex`.
Each occasion is one review, or one ingested report; its findings are matched against the ledger of distinct
defects so far. Reviews stop once fewer than 1 defect per thousand lines is estimated unseen, the chance that the next occasion
finds something new falls under 20%, the next defect would cost over $0.26, or 40 occasions have run.
Stopped: D27 has been found 5 times, so it goes to a spot fix first. The next defect should cost about $0.45. `skulkr ledger report swift` rewrites this file from the ledger.

## Yield by occasion

The estimates on each row are Chao2 over every occasion up to it. "Unseen" is the estimated number of defects no
occasion has found; "next-new" is the chance the next occasion's finding is one of them. "$/defect" is what every
occasion up to the row has cost, divided by the distinct defects found so far.

|   # | source | findings | new | distinct |  Q1 |  Q2 | est. total | unseen | next-new |  cost | $/defect | minutes |
|----:|--------|---------:|----:|---------:|----:|----:|-----------:|-------:|---------:|------:|---------:|--------:|
|   1 | codex  |        5 |   5 |        5 |   5 |   0 |          – |      – |        – | $0.17 |    $0.03 |     2.5 |
|   2 | codex  |        4 |   1 |        6 |   3 |   3 |        6.8 |    0.8 |    11.1% | $0.25 |    $0.07 |     1.3 |
|   3 | codex  |        5 |   3 |        9 |   6 |   1 |       14.0 |    5.0 |    36.7% | $0.23 |    $0.07 |     1.1 |
|   4 | codex  |        5 |   1 |       10 |   5 |   3 |       13.1 |    3.1 |    18.8% | $0.24 |    $0.09 |     1.1 |
|   5 | codex  |        4 |   4 |       13 |   8 |   3 |       21.5 |    8.5 |    30.6% | $0.27 |    $0.09 |     1.3 |
|   6 | codex  |        5 |   2 |       14 |   6 |   6 |       16.5 |    2.5 |    16.5% | $0.22 |    $0.10 |     1.1 |
|   7 | codex  |        4 |   1 |       15 |   6 |   6 |       17.6 |    2.6 |    15.5% | $0.23 |    $0.11 |     1.2 |
|   8 | codex  |        4 |   0 |       15 |   6 |   4 |       18.9 |    3.9 |    15.7% | $0.25 |    $0.12 |     1.2 |
|   9 | codex  |        6 |   3 |       17 |   8 |   4 |       24.1 |    7.1 |    19.2% | $0.25 |    $0.12 |     1.3 |
|  10 | codex  |        4 |   1 |       18 |   9 |   4 |       27.1 |    9.1 |    21.6% | $0.32 |    $0.14 |     1.9 |
|  11 | codex  |        2 |   2 |       20 |  11 |   4 |       33.8 |   13.8 |    25.6% | $0.42 |    $0.14 |     2.3 |
|  12 | codex  |        4 |   4 |       24 |  15 |   4 |       49.8 |   25.8 |    32.5% | $0.34 |    $0.13 |     1.7 |
|  13 | codex  |        3 |   2 |       26 |  16 |   5 |       49.6 |   23.6 |    32.4% | $0.33 |    $0.14 |     1.7 |
|  14 | codex  |        4 |   1 |       27 |  15 |   6 |       44.4 |   17.4 |    27.7% | $0.38 |    $0.14 |     2.3 |
|  15 | codex  |        4 |   1 |       28 |  15 |   6 |       45.5 |   17.5 |    25.8% | $0.43 |    $0.16 |     2.6 |
|  16 | codex  |        2 |   1 |       29 |  16 |   5 |       53.0 |   24.0 |    26.9% | $0.36 |    $0.16 |     2.1 |
|  17 | codex  |        3 |   0 |       29 |  14 |   7 |       42.2 |   13.2 |    22.0% | $0.41 |    $0.18 |     2.8 |
|  18 | codex  |        6 |   1 |       30 |  13 |   8 |       40.0 |   10.0 |    18.4% | $0.44 |    $0.19 |     3.2 |

## Estimates

Chao2 over one source is a floor for what that reviewer can find: its reviews resemble each other, so it misses
the same things every time. Chapman between two sources is better while they find different kinds of defect.

| over        | estimator | occasions | distinct | est. total | unseen | next-new | overlap |
|-------------|-----------|----------:|---------:|-----------:|-------:|---------:|--------:|
| codex       | Chao2     |         9 |       13 |       15.8 |    2.8 |    14.4% |       – |
| all sources | Chao2     |        18 |       30 |       18.0 |   10.0 |    18.4% |       – |

## Defects

Each source's column counts the occasions that found the defect.

| id  | defect                                                                                   | where                                                                                                               | first | codex | severity |
|-----|------------------------------------------------------------------------------------------|---------------------------------------------------------------------------------------------------------------------|------:|------:|----------|
| D1  | A completed poll replaces the search field while the status menu is open                 | internal/backend/swiftappkit/main.go:133 (emitPoll)                                                                 |     1 |     4 | medium   |
| D2  | Preview compilation fails for valid Swift actions                                        | internal/backend/swiftappkit/preview.go:22 (EmitPreview)                                                            |     1 |     4 | medium   |
| D3  | Synchronous quit buttons reply before AppKit receives terminateLater                     | internal/backend/swiftappkit/window.go:137 (emitQuitDelegate)                                                       |     1 |     2 | medium   |
| D4  | Mirroring status shortcuts makes them eligible outside menu tracking                     | internal/backend/swiftappkit/window.go:46 (emitWindowSetup)                                                         |     1 |     2 | medium   |
| D5  | Closing a minimized window leaves generated menu validation treating it as open          | internal/backend/swiftappkit/window.go:111 (emitWindowActions)                                                      |     1 |     1 | low      |
| D6  | A typo in the window URL scheme is not rejected and builds an app with a blank window    | internal/backend/swiftappkit/window.go:26 (emitWindowMembers)                                                       |     2 |     2 | medium   |
| D7  | A malformed HTTP watch URL is not rejected and survives the build                        | internal/backend/swiftappkit/main.go:152 (watchCall)                                                                |     3 |     1 | medium   |
| D8  | Hiding the app leaves its Dock icon up with no visible window                            | internal/backend/swiftappkit/window.go:43 (emitWindowSetup)                                                         |     3 |     1 | medium   |
| D9  | Actual Size can increase the page zoom away from 100 percent                             | internal/backend/swiftappkit/window.go:94 (emitWindowActions)                                                       |     3 |     1 | low      |
| D10 | A window can start outside its configured zoom range                                     | internal/backend/swiftappkit/window.go:21 (emitWindowMembers)                                                       |     4 |     1 | low      |
| D11 | The Status mirror keeps stale actions when a poll finishes while it is open              | internal/backend/swiftappkit/main.go:134 (emitPoll)                                                                 |     5 |     5 | medium   |
| D12 | An open status menu can suspend periodic polling                                         | internal/backend/swiftappkit/main.go:58 (emitMain)                                                                  |     5 |     4 | medium   |
| D13 | A window reload offered before the first open silently succeeds without loading          | internal/backend/swiftappkit/window.go:68 (emitWindowActions)                                                       |     5 |     4 | medium   |
| D14 | A failed quit-button action leaves the watches stale until the next scheduled poll       | internal/backend/swiftappkit/window.go:138 (emitQuitDelegate)                                                       |     5 |     4 | medium   |
| D15 | A status menu opened empty cannot gain items when a poll finishes                        | internal/backend/swiftappkit/main.go:133 (emitPoll)                                                                 |     6 |     2 | low      |
| D16 | The global shortcut can consume the window's Close Window shortcut                       | internal/backend/swiftappkit/hotkey.go:59 (emitHotkey)                                                              |     6 |     2 | medium   |
| D17 | Adding a window or hotkey can break an existing app through a Swift filename collision   | internal/backend/swiftappkit/emit.go:65 (Emit)                                                                      |     7 |     1 | medium   |
| D18 | A poll can erase text the user is typing in an open search field                         | internal/backend/swiftappkit/main.go:135 (emitPoll)                                                                 |     9 |     1 | medium   |
| D19 | Build accepts a dashboard URL with an impossible TCP port                                | internal/backend/swiftappkit/window.go:26 (emitWindowMembers)                                                       |     9 |     1 | low      |
| D20 | An HTTP preview cannot show a failed transfer after a 200 response                       | internal/backend/swiftappkit/preview.go:59 (sampleCall)                                                             |     9 |     2 | low      |
| D21 | Closing and reopening a renamed app loses its saved window frame                         | internal/backend/swiftappkit/window.go:30 (emitWindowMembers)                                                       |    10 |     4 | low      |
| D22 | Preview status badges bypass the app's single-line normalization                         | internal/backend/swiftappkit/preview.go:49 (emitDriver)                                                             |    11 |     2 | low      |
| D23 | Static HTTP URLs can pass the build and fail Foundation's URL parser on macOS 13         | internal/backend/swiftappkit/window.go:26 (emitWindowMembers), internal/backend/swiftappkit/main.go:164 (watchCall) |    11 |     2 | medium   |
| D24 | Swift action types named app or controller collide with generated globals                | internal/backend/swiftappkit/main.go:84 (emitMain)                                                                  |    12 |     3 | medium   |
| D25 | Adding a global shortcut can break an existing Swift action type                         | internal/backend/swiftappkit/emit.go:69 (Emit)                                                                      |    12 |     2 | medium   |
| D26 | The mirrored Status menu drops menu tint                                                 | internal/backend/swiftappkit/window.go:45 (emitWindowSetup)                                                         |    12 |     1 | low      |
| D27 | A global shortcut can intercept a status menu command with the same key                  | internal/backend/swiftappkit/hotkey.go:59 (emitHotkey)                                                              |    12 |     5 | medium   |
| D28 | Window shortcut protection misses global hotkey collisions on non-US keyboard layouts    | internal/backend/swiftappkit/hotkey.go:55 (emitHotkey)                                                              |    13 |     4 | medium   |
| D29 | The schema says omitting menu leaves only an icon, but the app opens a Quit menu         | internal/backend/swiftappkit/main.go:194 (emitDraw)                                                                 |    13 |     1 | low      |
| D30 | Canceling a status-menu Quit skips the action's immediate poll                           | internal/backend/swiftappkit/window.go:143 (emitQuitDelegate)                                                       |    14 |     2 | low      |
| D31 | A status badge that renders empty still takes up space in the docs preview               | internal/backend/swiftappkit/preview.go:49 (emitDriver)                                                             |    15 |     1 | low      |
| D32 | Generated controllers leave their repeating timers and notification observers registered | internal/backend/swiftappkit/main.go:48 (emitMain)                                                                  |    16 |     1 | low      |
| D33 | Poll results can wait for menu tracking to end before they are applied                   | internal/backend/swiftappkit/main.go:131 (emitPoll)                                                                 |    18 |     1 | medium   |
