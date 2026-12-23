## The hotkey callback consumes other Carbon hotkeys on the same application target
- where: internal/backend/swiftappkit/runtime/window/Hotkey.swift:22 (Hotkey.init)
- scenario: A hand-written Controller launch hook registers another Carbon shortcut on the application event target, alongside the generated app.hotkey. The perch handler accepts every hotkey-pressed event it receives, opens the status menu, and returns noErr without checking which shortcut fired. An unrelated shortcut reaching this handler should fall through to its owner.
- evidence: read
- severity: low
- fix: internal/backend/swiftappkit/hotkey_test.go
- size: function
- cause: event hotkey ID ignored
- confidence: sure

## A configured zoom range can exclude both the initial zoom and Actual Size
- where: internal/backend/swiftappkit/runtime/window/Window.swift:95 (WebWindow.actualSize)
- scenario: A dashboard configures zoom as {min: 1.25, max: 2, step: 0.1}. The parser accepts it and the emitter forwards it. The window opens at WebKit's default 1.0, below its minimum, but choosing Actual Size then sets it to 1.25. The documented initial/reset value and the allowed bounds need to agree, or the build should reject the range.
- evidence: read
- severity: medium
- fix: internal/spec/window.go, internal/spec/window_test.go
- size: function
- cause: zoom validation permits ranges excluding 1.0
- confidence: sure

## Unsupported window URL schemes build successfully
- where: internal/backend/swiftappkit/runtime/window/Window.swift:82 (WebWindow.load)
- scenario: Setting window.url to ftp://example.com/dashboard passes the scheme-and-host check and is emitted verbatim. WKWebView has no FTP page loader, so opening the dashboard fails in the generated app instead of perch rejecting the unsupported URL at build time.
- evidence: read
- severity: medium
- fix: internal/spec/window.go, internal/spec/window_test.go
- size: function
- cause: URL validation accepts schemes the runtime cannot load
- confidence: likely

## Reopening a dashboard after its WebKit content process dies does not reload it
- where: internal/backend/swiftappkit/runtime/window/Window.swift:49 (WebWindow.show)
- scenario: A dashboard finishes loading and is hidden. If its WebKit content process is terminated while the app keeps running, WebKit reports process termination separately from navigation failure. The saved loadFailed flag stays false, so Open just orders the retained window front, with no request to recover its page.
- evidence: read
- severity: medium
- fix: internal/backend/swiftappkit/aqua_test.go
- size: function
- cause: content-process termination callback missing
- confidence: likely

## A temporary HTTP error page survives every close and reopen
- where: internal/backend/swiftappkit/runtime/window/Window.swift:125 (WebWindow.webView didFinish)
- scenario: A local dashboard's reverse proxy returns a 503 HTML error page during startup. WebKit finishes navigating to the error response, and the runtime clears loadFailed without checking the status. After the service becomes healthy, closing and reopening keeps the old 503 page instead of retrying the failed dashboard request.
- evidence: read
- severity: medium
- fix: internal/backend/swiftappkit/aqua_test.go
- size: function
- cause: navigation completion treated as HTTP success
- confidence: sure

## Closing a minimized dashboard leaves it logically presented
- where: internal/backend/swiftappkit/runtime/window/Window.swift:87 (WebWindow.hide)
- scenario: Minimize the dashboard with Command-M, then invoke a status item with window: close. hide orders the window out and demotes the app, but orderOut leaves isMiniaturized set, as present's comment acknowledges. isPresented still returns true for the closed dashboard, and invoking Close again takes the supposedly already-closed window through the demotion callback again.
- evidence: read
- severity: low
- fix: internal/backend/swiftappkit/aqua_test.go
- size: function
- cause: logical presentation inferred from a retained miniaturization flag
- confidence: sure

## Files read

internal/backend/swiftappkit/runtime/window/Hotkey.swift
internal/backend/swiftappkit/runtime/window/Window.swift
<!-- done: 6 findings, files read: 2 -->
