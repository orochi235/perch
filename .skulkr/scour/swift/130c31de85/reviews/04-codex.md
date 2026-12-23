## A completed poll replaces the search field while the user is typing
- where: internal/backend/swiftappkit/main.go:133 (emitPoll)
- scenario: Open the documented search field in an app that also polls a watch, then start typing while a poll is in flight. Poll completion calls menuNeedsUpdate on the populated status menu. Draw.menu removes every item and creates a fresh FieldItem and NSSearchField, discarding the current input during the same opening.
- evidence: read
- severity: medium
- fix: internal/backend/swiftappkit/runtime/menu/Menu.swift
- size: function
- cause: unconditional replacement of live menu items after polling
- confidence: sure

## Documentation previews fail to compile valid Swift actions
- where: internal/backend/swiftappkit/preview.go:22 (EmitPreview)
- scenario: Put a valid item such as {text: Refresh, swift: Dash.refresh} in a documentation example with a state fence, with Dash.refresh defined in the app's Sources. The app links, but the preview reuses render.Emit with its reference to Dash.refresh and the preview compiler gets only the emitted files. Compilation fails before Preview.swift can encode the action as a Swift-action marker. The same happens for a field with a Swift submit handler or a Swift quit button.
- evidence: read
- severity: medium
- fix: internal/backend/swiftappkit/emit.go, internal/backend/swiftappkit/render/render.go, internal/backend/swiftappkit/render/menu.go
- size: design
- cause: preview rendering retains references to app-only methods
- confidence: sure

## A menu-only shortcut can act from the web window after Status has opened
- where: internal/backend/swiftappkit/window.go:45 (emitWindowSetup)
- scenario: Give a Status item a cmd+r or cmd+k key and open a WebKit window. Open Status once, then dismiss it. The mirror keeps the native NSMenuItem key equivalents installed in NSApp.mainMenu. AppKit can dispatch them from the window even with Status closed, so a menu-only command can run while the user is interacting with the page. A watched guard can also go stale because the mirror rebuilds only when it opens.
- evidence: read
- severity: medium
- fix: internal/backend/swiftappkit/runtime/window/Window.swift, internal/backend/swiftappkit/runtime/menu/Menu.swift
- size: design
- cause: status menu key equivalents installed as application menu shortcuts
- confidence: likely

## A window can start outside its configured zoom range
- where: internal/backend/swiftappkit/window.go:21 (emitWindowMembers)
- scenario: Configure zoom: {min: 1.25, max: 2.0, step: 0.1} for a dashboard whose text needs enlargement. The parser accepts the range, and the new WKWebView starts at 1.0 because the bounds apply only in setZoom. Actual Size then jumps to 1.25. The build should reject a range that cannot contain the documented reset value, or initialization and reset should agree on the same bounded value.
- evidence: read
- severity: low
- fix: internal/spec/window.go, internal/backend/swiftappkit/runtime/window/Window.swift
- size: function
- cause: zoom limits are applied only after a command
- confidence: sure

## An unsupported window URL scheme passes the build and opens a blank window
- where: internal/backend/swiftappkit/window.go:26 (emitWindowMembers)
- scenario: Misspell https as htps in window.url, for example htps://localhost:4747/. The parser checks for a scheme and host and accepts it. The emitter passes the literal into WebWindow, which has no custom scheme handler. WKWebView fails the navigation and the delegate only sets loadFailed, so the window remains blank and every reopen repeats the failure. The build should report the unsupported scheme.
- evidence: read
- severity: medium
- fix: internal/spec/window.go
- size: function
- cause: window URL validation accepts schemes the emitted WebView cannot load
- confidence: sure

## Files read

internal/backend/swiftappkit/emit.go
internal/backend/swiftappkit/hotkey.go
internal/backend/swiftappkit/main.go
internal/backend/swiftappkit/preview.go
internal/backend/swiftappkit/window.go

<!-- done: 5 findings, files read: 5 -->
