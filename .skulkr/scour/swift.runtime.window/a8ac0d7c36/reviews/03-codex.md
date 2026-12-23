## Closing a minimized window leaves it logically open
- where: internal/backend/swiftappkit/runtime/window/Window.swift:87 (WebWindow.hide)
- scenario: Open Dashboard, minimize it with Command-M, then invoke a status item with `window: close`. The close orders it out and demotes the app, but as the comment in present documents, orderOut leaves isMiniaturized set. isPresented still reports true after close, so a second close still runs the visibility callback and the emitted menu validator still treats the window as open.
- evidence: read
- severity: medium
- size: function
- cause: hidden state inferred from a retained minimization flag
- confidence: sure

## A dashboard whose WebKit process dies reopens blank
- where: internal/backend/swiftappkit/runtime/window/Window.swift:125 (WebWindow navigation delegate)
- scenario: Open a dashboard successfully, hide it, and let WebKit's content process terminate under memory pressure. WebKit reports process termination through its separate navigation delegate callback, which WebWindow does not implement. The last successful navigation left loadFailed false, so reopening presents the invalidated WebView without attempting recovery.
- evidence: read
- severity: medium
- size: function
- cause: content process termination is absent from reload state
- confidence: likely

## Canceling a navigation makes a healthy page reload on reopen
- where: internal/backend/swiftappkit/runtime/window/Window.swift:133 (WebWindow.webView didFailProvisionalNavigation)
- scenario: On a loaded dashboard with expanded rows, follow a slow link and cancel its provisional navigation through the page before the new document commits. If WebKit delivers the cancellation callback, the old document is still displayed but loadFailed becomes true. Close and reopen then starts a fresh request to the configured URL and loses the original page's UI state.
- evidence: read
- severity: medium
- size: function
- cause: cancellation treated as a failed displayed page
- confidence: likely

## The first window reload command silently issues no request
- where: internal/backend/swiftappkit/runtime/window/Window.swift:82 (WebWindow.load)
- scenario: Configure a Dashboard window and a status-menu item with `window: reload`. Select Reload Dashboard before selecting Open Dashboard for the first time after launch. The emitter forwards reload directly to load, which returns without requesting anything because show is the only initializer of webView. The permitted action has no effect and gives no feedback.
- evidence: read
- severity: low
- fix: internal/backend/swiftappkit/window.go
- size: design
- cause: reload action assumes lazy window initialization already ran
- confidence: sure

## Actual Size can select a magnification other than 100 percent
- where: internal/backend/swiftappkit/runtime/window/Window.swift:95 (WebWindow.actualSize)
- scenario: Set zoom to `{min: 1.25, max: 2.0, step: 0.25}` for a dashboard with small text. The parser accepts it and the first opening is at 1.0. After zooming in, selecting Actual Size clamps 1.0 to 1.25, making the initial magnification unreachable through the controls.
- evidence: read
- severity: low
- fix: internal/spec/window.go
- size: design
- cause: accepted zoom bounds can exclude the reset value
- confidence: sure

## A non-WebKit URL scheme builds into an unusable dashboard
- where: internal/backend/swiftappkit/runtime/window/Window.swift:82 (WebWindow.load)
- scenario: Paste a WebSocket endpoint such as `ws://localhost:4747/live` into window.url instead of its HTTP dashboard address. Validation checks only for a scheme and host and the generator passes the string through. WebWindow attempts a top-level navigation to the WebSocket endpoint and can only mark the failure for retry. The build should reject a scheme the emitted window cannot load as a document.
- evidence: read
- severity: medium
- fix: internal/spec/window.go
- size: function
- cause: URL validation checks syntax without checking supported navigation schemes
- confidence: sure

## The mirrored Status menu can lose its configured shortcuts to the main menu
- where: internal/backend/swiftappkit/runtime/window/Window.swift:174 (MainMenu.install)
- scenario: Use the schema's example `{text: Reload, key: cmd+r, run: [repos, --reload]}` in an app with a window. The same item is drawn into Status, but the main menu also binds Command-R to WebView reload, with View preceding Status. When Status key equivalents participate in main-menu dispatch, the earlier enabled View item takes the chord, so it can reload the page instead of running the configured command. The mirror and window commands need an explicit conflict policy.
- evidence: read
- severity: low
- size: design
- cause: built-in and configured key equivalents share the main menu
- confidence: likely

## Files read

internal/backend/swiftappkit/runtime/window/Hotkey.swift
internal/backend/swiftappkit/runtime/window/Window.swift

<!-- done: 7 findings, files read: 2 -->
