## A completed poll replaces the search field while the status menu is open
- where: internal/backend/swiftappkit/main.go:133 (emitPoll)
- scenario: Add a watch and the documented Search GitHub field, open the status menu while a poll is outstanding, and type before the poll returns. The completion calls menuNeedsUpdate on the populated menu, and Draw.menu removes every item and creates a new FieldItem with a fresh text field. The query belongs to the removed field and should survive until submission or closing the menu.
- evidence: read
- severity: medium
- size: line
- cause: full menu rebuild during tracking
- confidence: sure

## Preview compilation fails for valid Swift actions
- where: internal/backend/swiftappkit/preview.go:22 (EmitPreview)
- scenario: Put the documented `swift: Search.find` action on a field and supply the matching static method in Sources. The generated app can compile, but a docs state preview of that spec fails with an unresolved Search reference because the preview uses the app renderer and compiles only its emitted files. The preview serializes Swift actions as markers and should be able to render the field without resolving or executing Search.find.
- evidence: read
- severity: medium
- fix: internal/backend/swiftappkit/emit.go, internal/backend/swiftappkit/render/render.go, internal/backend/swiftappkit/render/menu.go
- size: design
- cause: preview shares native action lowering
- confidence: sure

## Synchronous quit buttons reply before AppKit receives terminateLater
- where: internal/backend/swiftappkit/window.go:137 (emitQuitDelegate)
- scenario: Add an Open Logs quit button with `open: ~/Library/Logs` and choose it. Act.open calls its completion inline, so the emitted delegate calls reply(toApplicationShouldTerminate:) while applicationShouldTerminate is still on the stack. Quit.should returns terminateLater only afterward, reversing the deferred reply protocol. The action result should either be returned synchronously or sent once AppKit is waiting for the reply.
- evidence: read
- severity: medium
- fix: internal/backend/swiftappkit/runtime/Actions.swift
- size: function
- cause: inline completion on deferred termination path
- confidence: likely

## Mirroring status shortcuts makes them eligible outside menu tracking
- where: internal/backend/swiftappkit/window.go:46 (emitWindowSetup)
- scenario: Add a window and a status item with `key: cmd+r` that runs a command. Open the window, open its Status menu once so MenuMirror creates the item, dismiss the menu, and press Cmd-R in the WebView. The mirrored item remains in the main menu with its key equivalent, so AppKit can consider it alongside View > Reload even though the schema scopes that shortcut to an open menu. The same conflict applies to Cmd-Q and the window-close binding.
- evidence: read
- severity: medium
- fix: internal/backend/swiftappkit/runtime/window/Window.swift, internal/backend/swiftappkit/runtime/menu/Menu.swift
- size: design
- cause: main-menu mirror retains dropdown key equivalents
- confidence: likely

## Closing a minimized window leaves generated menu validation treating it as open
- where: internal/backend/swiftappkit/window.go:111 (emitWindowActions)
- scenario: Minimize the WebKit window and then choose a status-menu `window: close` action. WebWindow.hide orders the window out and removes the Dock presence, but orderOut preserves the miniaturized flag. The emitted validation still reads window.isPresented as true, so Close and Reload remain logically enabled until the window is explicitly reopened, even though it has already been closed.
- evidence: read
- severity: low
- fix: internal/backend/swiftappkit/runtime/window/Window.swift
- size: function
- cause: miniaturized flag doubles as presentation state
- confidence: sure

## Files read

internal/backend/swiftappkit/emit.go
internal/backend/swiftappkit/hotkey.go
internal/backend/swiftappkit/main.go
internal/backend/swiftappkit/preview.go
internal/backend/swiftappkit/window.go

<!-- done: 5 findings, files read: 5 -->
