## Reload does nothing before the dashboard has first opened
- where: internal/backend/swiftappkit/runtime/window/Window.swift:82 (WebWindow.load)
- scenario: Put a `window: reload` item in the status menu and select it right after launch. The generated action calls load directly, but show has never assigned webView, so the action reports completion without issuing a request. Reload should be unavailable before there is a page to reload, or perform a load.
- evidence: read
- severity: low
- fix: internal/backend/swiftappkit/window.go
- size: design
- cause: status-menu reload lacks the main menu’s availability check
- confidence: sure

## Actual Size can leave the page permanently zoomed
- where: internal/backend/swiftappkit/runtime/window/Window.swift:95 (WebWindow.actualSize)
- scenario: A dashboard author sets zoom to `{min: 1.25, max: 2, step: 0.25}` to limit the zoom controls. The parser accepts those bounds and the fresh web view starts at 100%. After Zoom In, Actual Size clamps 100% to 125%, so the initial size cannot be restored with the reset command.
- evidence: read
- severity: low
- fix: internal/spec/window.go
- size: line
- cause: accepted zoom range can exclude the reset value
- confidence: sure

## Reopening leaves a terminated WebKit content process unrecovered
- where: internal/backend/swiftappkit/runtime/window/Window.swift:49 (WebWindow.show)
- scenario: Open a dashboard successfully, close it, and leave the status app running while WebKit terminates the background content process under memory pressure. The runtime handles navigation failures only, so the process termination does not mark the discarded page as failed. Reopening presents the old web view without requesting the page again.
- evidence: read
- severity: medium
- size: function
- cause: missing content-process termination delegate
- confidence: likely

## A dashboard that initially serves HTTP 503 stays on the error page after reopening
- where: internal/backend/swiftappkit/runtime/window/Window.swift:125 (WebWindow.webView(_:didFinish:))
- scenario: Point the window at a dashboard behind a reverse proxy and open it while the backend is starting. The proxy serves a 503 HTML page, which WebKit can successfully finish navigating to. After the backend comes up, close and reopen the window. The runtime treats the completed error document as a healthy dashboard and skips the fresh request that would recover it.
- evidence: read
- severity: medium
- size: function
- cause: navigation completion conflates a successful load with an HTTP error response
- confidence: likely

## Unsupported dashboard URL schemes pass the build and fail only in the window
- where: internal/backend/swiftappkit/runtime/window/Window.swift:84 (WebWindow.load)
- scenario: Set `window.url: htp://localhost:4747/` by mistyping the documented HTTP example. The spec validator accepts a URL with any scheme and a host, the emitter passes it unchanged, and load hands the request to a WKWebView with no handler for that scheme. The generated dashboard is blank and reopening repeats the failure. The build should report the unsupported scheme.
- evidence: read
- severity: medium
- fix: internal/spec/window.go
- size: line
- cause: scheme syntax is checked without checking support
- confidence: sure

## Files read

internal/backend/swiftappkit/runtime/window/Hotkey.swift
internal/backend/swiftappkit/runtime/window/Window.swift

<!-- done: 5 findings, files read: 2 -->
