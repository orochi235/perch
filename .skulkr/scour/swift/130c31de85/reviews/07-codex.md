## The window’s open Status menu can offer an action that a new poll has made invalid
- where: internal/backend/swiftappkit/main.go:133 (emitPoll)
- scenario: Open the window’s Status menu while a launch agent is loaded and Stop is available, then have the agent unload externally while the menu stays open. The next poll refreshes the status item’s menu only. MenuMirror rebuilds on menuNeedsUpdate, so the already-open mirror still offers Stop against an unloaded job, or uses an outdated action argument captured from the previous poll. Both menus should reflect the same poll while open.
- evidence: read
- severity: medium
- fix: internal/backend/swiftappkit/runtime/window/Window.swift, internal/backend/swiftappkit/runtime/menu/Menu.swift
- size: design
- cause: poll completion updates only the status item’s menu
- confidence: sure

## Polls cannot repopulate a status menu that has become empty
- where: internal/backend/swiftappkit/main.go:133 (emitPoll)
- scenario: Give the menu one explicit Quit guarded by an exists watch, so there is no automatic Quit. Open the menu while the file is present, remove the file and let a poll remove the item, then create the file again. Later polls skip the redraw because the menu has zero items. The Quit row should return on the next poll, but only a separate menuNeedsUpdate can rebuild it.
- evidence: read
- severity: low
- fix:
- size: line
- cause: item count stands in for menu lifecycle state
- confidence: sure

## Adding a window or hotkey can break an existing app through a Swift filename collision
- where: internal/backend/swiftappkit/emit.go:65 (Emit)
- scenario: An existing app keeps its own Swift helpers in menubar/Sources/Window.swift. Add a valid window block and run perch build, then perch run. Emit adds Generated/Window.swift, and SwiftSources gives both files to one swiftc invocation. Swift rejects duplicate basenames even when the files declare different types. The same collision occurs with Hotkey.swift when adding app.hotkey. Adding a YAML feature should not require renaming an unrelated source file.
- evidence: read
- severity: medium
- fix: internal/project/project.go, cmd/perch/main.go
- size: design
- cause: generated and handwritten files share Swift’s basename namespace
- confidence: sure

## A window reload before the first open reports success without loading anything
- where: internal/backend/swiftappkit/window.go:68 (emitWindowActions)
- scenario: Declare both Open Dashboard and Reload Dashboard with window: open and window: reload. Click Reload Dashboard first. The emitted handler calls WebWindow.load, which uses optional chaining on a web view created only by show. No request is sent, but Windows.perform reports success and the action re-polls. The reload should either perform a load or be unavailable or report failure until a window exists, as the View menu’s Reload already does through validation.
- evidence: read
- severity: medium
- fix: internal/backend/swiftappkit/runtime/window/Window.swift, internal/backend/swiftappkit/runtime/Actions.swift
- size: design
- cause: unconditional action success for an uninitialized web view
- confidence: sure

## Files read

internal/backend/swiftappkit/emit.go
internal/backend/swiftappkit/hotkey.go
internal/backend/swiftappkit/main.go
internal/backend/swiftappkit/preview.go
internal/backend/swiftappkit/window.go

<!-- done: 4 findings, files read: 5 -->
