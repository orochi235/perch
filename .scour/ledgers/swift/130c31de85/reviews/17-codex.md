## Enabling a window or hotkey can break an existing Swift action
- where: internal/backend/swiftappkit/emit.go:64 (Emit)
- scenario: An app has a hand-written enum `Hotkey` with a static `configure` method and a documented `swift: Hotkey.configure` item. Add the independent setting `app.hotkey: cmd+shift+space`. Build now emits a second top-level `Hotkey` declaration and succeeds, but swiftc fails when `run` or `install` compiles the two together. Adding a `window:` does the same to a hand-written `WebWindow`. The generator already works around named action types for watch-derived declarations, and these feature-specific names should also coexist with existing actions or be diagnosed at build time.
- evidence: read
- severity: medium
- fix: internal/backend/swiftappkit/hotkey.go, internal/backend/swiftappkit/window.go, internal/backend/swiftappkit/runtime/window/Hotkey.swift, internal/backend/swiftappkit/runtime/window/Window.swift
- size: design
- cause: feature-specific runtime types use fixed module-wide names
- confidence: sure

## An app rename loses the saved window frame
- where: internal/backend/swiftappkit/window.go:30 (emitWindowMembers)
- scenario: Resize a dashboard installed as `Dash`, then change `app.name` to `Dashboard` while keeping the bundle ID, and launch the rebuilt app. WebWindow uses the emitted autosave name as its AppKit frame key. The renamed app looks up `DashboardWindow` instead of the saved `DashWindow`, so it opens centered at the YAML size even though the app still has the same preferences domain.
- evidence: read
- severity: low
- size: line
- cause: autosave key derived from the mutable display name
- confidence: sure

## The generated entry point can shadow a hand-written Swift action type
- where: internal/backend/swiftappkit/main.go:84 (emitMain)
- scenario: A repo declares `enum app { static func reset() {} }` in Sources and uses `swift: app.reset`. The action parser accepts the identifier and the renderer deliberately lifts its reference out of menu-local scope, but the generated entry point also declares module-level `let app = NSApplication.shared`. The hook then resolves against the generated global or the names conflict during compilation, so an otherwise valid static action cannot build. The same issue applies to a type named `controller`.
- evidence: read
- severity: low
- size: function
- cause: entry-point temporaries occupy module-level names
- confidence: likely

## Files read

internal/backend/swiftappkit/emit.go
internal/backend/swiftappkit/hotkey.go
internal/backend/swiftappkit/main.go
internal/backend/swiftappkit/preview.go
internal/backend/swiftappkit/window.go

<!-- done: 3 findings, files read: 5 -->
