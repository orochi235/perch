# swift.runtime.window: saturation

Repeated blind reviews of the area `swift.runtime.window` (2 files, 320 lines) at the frozen commit
`a8ac0d7c36`, with no fixes between them, from `codex`.
Each occasion is one review, or one ingested report; its findings are matched against the ledger of distinct
defects so far. Reviews stop once fewer than 1 defect per thousand lines is estimated unseen, the chance that the next occasion
finds something new falls under 20%, the next defect would cost over $0.41, or 40 occasions have run.
Not stopped yet. The next defect should cost about $0.10. `skulkr scour report swift.runtime.window` rewrites this file from the ledger.

## Yield by occasion

The estimates on each row are Chao2 over every occasion up to it. "Unseen" is the estimated number of defects no
occasion has found; "next-new" is the chance the next occasion's finding is one of them. "$/defect" is what every
occasion up to the row has cost, divided by the distinct defects found so far.

|   # | source | findings | new | distinct |  Q1 |  Q2 | est. total | unseen | next-new |  cost | $/defect | minutes |
|----:|--------|---------:|----:|---------:|----:|----:|-----------:|-------:|---------:|------:|---------:|--------:|
|   1 | codex  |        5 |   5 |        5 |   5 |   0 |          – |      – |        – | $0.11 |    $0.02 |     0.7 |
|   2 | codex  |        7 |   3 |        8 |   4 |   4 |        9.0 |    1.0 |    11.1% | $0.18 |    $0.04 |     1.6 |
|   3 | codex  |        7 |   2 |       10 |   5 |   1 |       13.3 |    3.3 |    21.9% | $0.18 |    $0.05 |     1.3 |
|   4 | codex  |        6 |   0 |       10 |   3 |   2 |       11.7 |    1.7 |     8.3% | $0.17 |    $0.06 |     0.9 |

## Estimates

Chao2 over one source is a floor for what that reviewer can find: its reviews resemble each other, so it misses
the same things every time. Chapman between two sources is better while they find different kinds of defect.

| over        | estimator | occasions | distinct | est. total | unseen | next-new | overlap |
|-------------|-----------|----------:|---------:|-----------:|-------:|---------:|--------:|
| codex       | Chao2     |         4 |       10 |       11.7 |    1.7 |     8.3% |       – |
| all sources | Chao2     |         4 |       10 |        4.0 |    1.7 |     8.3% |       – |

## Defects

Each source's column counts the occasions that found the defect.

| id  | defect                                                                                  | where                                                                                                         | first | codex | severity |
|-----|-----------------------------------------------------------------------------------------|---------------------------------------------------------------------------------------------------------------|------:|------:|----------|
| D1  | Reload does nothing before the dashboard has first opened                               | internal/backend/swiftappkit/runtime/window/Window.swift:82 (WebWindow.load)                                  |     1 |     3 | low      |
| D2  | Actual Size can leave the page permanently zoomed                                       | internal/backend/swiftappkit/runtime/window/Window.swift:95 (WebWindow.actualSize)                            |     1 |     4 | medium   |
| D3  | Reopening leaves a terminated WebKit content process unrecovered                        | internal/backend/swiftappkit/runtime/window/Window.swift:49 (WebWindow.show)                                  |     1 |     4 | medium   |
| D4  | A dashboard that initially serves HTTP 503 stays on the error page after reopening      | internal/backend/swiftappkit/runtime/window/Window.swift:125 (WebWindow.webView(_:didFinish:))                |     1 |     2 | medium   |
| D5  | Unsupported dashboard URL schemes pass the build and fail only in the window            | internal/backend/swiftappkit/runtime/window/Window.swift:84 (WebWindow.load)                                  |     1 |     4 | medium   |
| D6  | The shortcut handler consumes presses for other Carbon hotkeys in the same app          | internal/backend/swiftappkit/runtime/window/Hotkey.swift:22 (Hotkey.init)                                     |     2 |     2 | low      |
| D7  | Closing a minimized window leaves it logically presented                                | internal/backend/swiftappkit/runtime/window/Window.swift:87 (WebWindow.hide)                                  |     2 |     3 | medium   |
| D8  | File Close hides the dashboard even when the About panel is frontmost                   | internal/backend/swiftappkit/runtime/window/Window.swift:205 (MainMenu.fileMenuItem)                          |     2 |     1 | low      |
| D9  | Canceling a navigation is treated as a failed load, so a healthy page reloads on reopen | internal/backend/swiftappkit/runtime/window/Window.swift:133 (WebWindow.webView didFailProvisionalNavigation) |     3 |     1 | medium   |
| D10 | The mirrored Status menu can lose its configured shortcuts to the main menu             | internal/backend/swiftappkit/runtime/window/Window.swift:174 (MainMenu.install)                               |     3 |     1 | low      |
