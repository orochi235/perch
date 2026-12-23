## A poll can replace the search field while someone is typing
- where: internal/backend/swiftappkit/main.go:133 (emitPoll)
- scenario: Open the status menu after a watch has begun polling and type into a field. If the watch completes during tracking, the completion calls menuNeedsUpdate on the populated menu. Draw.menu removes every item and creates a fresh FieldItem with an empty search field. The text and active editor should survive until the menu closes.
- evidence: read
- severity: medium
- fix: internal/backend/swiftappkit/main.go
- size: line
- cause: unconditional menu redraw on poll completion
- confidence: likely

## Previews cannot compile specs that use hand-written Swift actions
- where: internal/backend/swiftappkit/preview.go:22 (EmitPreview)
- scenario: Preview a menu with `swift: Search.show` and a valid static method in menubar/Sources. EmitPreview uses the normal render emitter, which writes `.swift(Search.show)`, but the preview compiler only receives emitted files. Swift compilation fails on the missing Search type before Preview.swift can encode the action as `{"swift":true}`. A field action with a hand-written method has the same problem.
- evidence: read
- severity: medium
- fix: internal/backend/swiftappkit/preview.go, internal/backend/swiftappkit/render/menu.go
- size: design
- cause: preview render retains references to app-only code
- confidence: sure

## Synchronous quit actions reply before termination becomes pending
- where: internal/backend/swiftappkit/window.go:138 (emitQuitDelegate)
- scenario: Select a quit prompt button with `open: https://example.com` or a hand-written `swift:` action. Act.perform invokes the completion synchronously for those actions, so the generated delegate calls reply(toApplicationShouldTerminate:) before returning terminateLater. AppKit's deferred termination protocol requires the reply after the delegate returns, so quitting can fail to complete. The same ordering affects rejection when an open action fails.
- evidence: read
- severity: medium
- fix: internal/backend/swiftappkit/runtime/Actions.swift
- size: function
- cause: synchronous completion in an asynchronous termination handshake
- confidence: likely

## A typo in the window URL scheme builds an app with a blank window
- where: internal/backend/swiftappkit/window.go:26 (emitWindowMembers)
- scenario: Set `window.url: htps://localhost:4747/` and build. Window validation only requires a parsed scheme and host, so the emitter passes the typo to WebWindow. URL(string:) accepts it as a URL, but the default WKWebView has no handler for that scheme. Opening the dashboard fails to load, and the navigation delegate merely records the failure for the next reopen. The build should flag the unsupported scheme.
- evidence: read
- severity: medium
- fix: internal/spec/window.go
- size: line
- cause: URL syntax validation without checking the loadable scheme
- confidence: sure

## Files read

internal/backend/swiftappkit/emit.go
internal/backend/swiftappkit/hotkey.go
internal/backend/swiftappkit/main.go
internal/backend/swiftappkit/preview.go
internal/backend/swiftappkit/window.go

<!-- done: 4 findings, files read: 5 -->
