# swift: saturation

Repeated blind reviews of the area `swift` (5 files, 552 lines) at the frozen commit
`130c31de85`, with no fixes between them, from `codex`.
Each occasion is one review, or one ingested report; its findings are matched against the ledger of distinct
defects so far. Reviews stop once fewer than 1 defect per thousand lines is estimated unseen, the chance that the next occasion
finds something new falls under 20%, the next defect would cost over $0.41, or 40 occasions have run.
Not stopped yet. The next defect should cost about $0.14. `skulkr scour report swift` rewrites this file from the ledger.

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

## Estimates

Chao2 over one source is a floor for what that reviewer can find: its reviews resemble each other, so it misses
the same things every time. Chapman between two sources is better while they find different kinds of defect.

| over        | estimator | occasions | distinct | est. total | unseen | next-new | overlap |
|-------------|-----------|----------:|---------:|-----------:|-------:|---------:|--------:|
| codex       | Chao2     |         4 |       10 |       13.1 |    3.1 |    18.8% |       – |
| all sources | Chao2     |         4 |       10 |        4.0 |    3.1 |    18.8% |       – |

## Defects

Each source's column counts the occasions that found the defect.

| id  | defect                                                                                | where                                                          | first | codex | severity |
|-----|---------------------------------------------------------------------------------------|----------------------------------------------------------------|------:|------:|----------|
| D1  | A completed poll replaces the search field while the status menu is open              | internal/backend/swiftappkit/main.go:133 (emitPoll)            |     1 |     4 | medium   |
| D2  | Preview compilation fails for valid Swift actions                                     | internal/backend/swiftappkit/preview.go:22 (EmitPreview)       |     1 |     4 | medium   |
| D3  | Synchronous quit buttons reply before AppKit receives terminateLater                  | internal/backend/swiftappkit/window.go:137 (emitQuitDelegate)  |     1 |     2 | medium   |
| D4  | Mirroring status shortcuts makes them eligible outside menu tracking                  | internal/backend/swiftappkit/window.go:46 (emitWindowSetup)    |     1 |     2 | medium   |
| D5  | Closing a minimized window leaves generated menu validation treating it as open       | internal/backend/swiftappkit/window.go:111 (emitWindowActions) |     1 |     1 | low      |
| D6  | A typo in the window URL scheme is not rejected and builds an app with a blank window | internal/backend/swiftappkit/window.go:26 (emitWindowMembers)  |     2 |     2 | medium   |
| D7  | A malformed HTTP watch URL is not rejected and survives the build                     | internal/backend/swiftappkit/main.go:152 (watchCall)           |     3 |     1 | medium   |
| D8  | Hiding the app leaves its Dock icon up with no visible window                         | internal/backend/swiftappkit/window.go:43 (emitWindowSetup)    |     3 |     1 | medium   |
| D9  | Actual Size can increase the page zoom away from 100 percent                          | internal/backend/swiftappkit/window.go:94 (emitWindowActions)  |     3 |     1 | low      |
| D10 | A window can start outside its configured zoom range                                  | internal/backend/swiftappkit/window.go:21 (emitWindowMembers)  |     4 |     1 | low      |
