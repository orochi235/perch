# swift.runtime.window: saturation

Repeated blind reviews of the area `swift.runtime.window` (2 files, 320 lines) at the frozen commit
`a8ac0d7c36`, with no fixes between them, from `codex`.
Each occasion is one review, or one ingested report; its findings are matched against the ledger of distinct
defects so far. Reviews stop once fewer than 1 defect per thousand lines is estimated unseen, the chance that the next occasion
finds something new falls under 20%, the next defect would cost over $0.22, or 40 occasions have run.
Stopped: D12 has been found 5 times, so it goes to a spot fix first. The next defect should cost about $0.16. `skulkr scour report swift.runtime.window` rewrites this file from the ledger.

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
|   5 | codex  |        3 |   3 |       13 |   6 |   2 |       20.2 |    7.2 |    18.4% | $0.18 |    $0.06 |     0.8 |
|   6 | codex  |        4 |   1 |       14 |   4 |   5 |       15.3 |    1.3 |     8.3% | $0.17 |    $0.07 |     0.7 |
|   7 | codex  |        4 |   1 |       15 |   4 |   4 |       16.7 |    1.7 |     8.3% | $0.18 |    $0.08 |     0.8 |
|   8 | codex  |        4 |   1 |       16 |   4 |   4 |       17.8 |    1.8 |     7.8% | $0.18 |    $0.08 |     0.8 |
|   9 | codex  |        5 |   1 |       17 |   4 |   5 |       18.4 |    1.4 |     6.8% | $0.20 |    $0.09 |     0.9 |

## Estimates

Chao2 over one source is a floor for what that reviewer can find: its reviews resemble each other, so it misses
the same things every time. Chapman between two sources is better while they find different kinds of defect.

| over        | estimator | occasions | distinct | est. total | unseen | next-new | overlap |
|-------------|-----------|----------:|---------:|-----------:|-------:|---------:|--------:|
| codex       | Chao2     |         5 |        7 |        7.1 |    0.1 |     2.0% |       – |
| all sources | Chao2     |         9 |       17 |        9.0 |    1.4 |     6.8% |       – |

## Defects

Each source's column counts the occasions that found the defect.

| id  | defect                                                                                               | where                                                                                                         | first | codex | severity |
|-----|------------------------------------------------------------------------------------------------------|---------------------------------------------------------------------------------------------------------------|------:|------:|----------|
| D1  | Reload does nothing before the dashboard has first opened                                            | internal/backend/swiftappkit/runtime/window/Window.swift:82 (WebWindow.load)                                  |     1 |     3 | low      |
| D2  | Actual Size can leave the page permanently zoomed                                                    | internal/backend/swiftappkit/runtime/window/Window.swift:95 (WebWindow.actualSize)                            |     1 |     4 | medium   |
| D3  | Reopening leaves a terminated WebKit content process unrecovered                                     | internal/backend/swiftappkit/runtime/window/Window.swift:49 (WebWindow.show)                                  |     1 |     4 | medium   |
| D4  | A dashboard that initially serves HTTP 503 stays on the error page after reopening                   | internal/backend/swiftappkit/runtime/window/Window.swift:125 (WebWindow.webView(_:didFinish:))                |     1 |     2 | medium   |
| D5  | Unsupported dashboard URL schemes pass the build and fail only in the window                         | internal/backend/swiftappkit/runtime/window/Window.swift:84 (WebWindow.load)                                  |     1 |     4 | medium   |
| D6  | The shortcut handler consumes presses for other Carbon hotkeys in the same app                       | internal/backend/swiftappkit/runtime/window/Hotkey.swift:22 (Hotkey.init)                                     |     2 |     2 | low      |
| D7  | Closing a minimized window leaves it logically presented                                             | internal/backend/swiftappkit/runtime/window/Window.swift:87 (WebWindow.hide)                                  |     2 |     3 | medium   |
| D8  | File Close hides the dashboard even when the About panel is frontmost                                | internal/backend/swiftappkit/runtime/window/Window.swift:205 (MainMenu.fileMenuItem)                          |     2 |     1 | low      |
| D9  | Canceling a navigation is treated as a failed load, so a healthy page reloads on reopen              | internal/backend/swiftappkit/runtime/window/Window.swift:133 (WebWindow.webView didFailProvisionalNavigation) |     3 |     1 | medium   |
| D10 | The mirrored Status menu can lose its configured shortcuts to the main menu                          | internal/backend/swiftappkit/runtime/window/Window.swift:174 (MainMenu.install)                               |     3 |     1 | low      |
| D11 | Two different shortcuts registered through Hotkey can dispatch the same callback                     | internal/backend/swiftappkit/runtime/window/Hotkey.swift:15 (Hotkey.init)                                     |     5 |     4 | low      |
| D12 | Canceling a committed navigation is treated as a failed load, so reopening discards the visible page | internal/backend/swiftappkit/runtime/window/Window.swift:150 (webView(_:didFail:withError:))                  |     5 |     5 | medium   |
| D13 | Reload and failure recovery can reuse a fresh cached response instead of refetching the page         | internal/backend/swiftappkit/runtime/window/Window.swift:88 (load)                                            |     5 |     4 | medium   |
| D14 | View → Reload loads the configured start page instead of reloading the page currently shown          | internal/backend/swiftappkit/runtime/window/Window.swift:88 (WebWindow.load)                                  |     6 |     2 | medium   |
| D15 | A global shortcut registered through Hotkey can steal the window's Close or Quit key equivalent      | internal/backend/swiftappkit/runtime/window/Hotkey.swift:36 (init)                                            |     7 |     2 | medium   |
| D16 | Dashboard links that open a new tab silently do nothing                                              | internal/backend/swiftappkit/runtime/window/Window.swift:63 (WebWindow.show)                                  |     8 |     2 | medium   |
| D17 | The open Status mirror menu keeps offering actions that a poll has invalidated                       | internal/backend/swiftappkit/runtime/window/Window.swift:179 (MenuMirror.menuNeedsUpdate)                     |     9 |     1 | medium   |
