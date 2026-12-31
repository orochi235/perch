## Swift action types named app or controller collide with generated globals
- where: internal/backend/swiftappkit/main.go:84 (emitMain)
- scenario: Define `enum app { static func reload() {} }` in Sources and use `swift: app.reload` in the menu. The spec parser accepts the target and the renderer emits a reference to it, but main.swift also declares a module-scope `let app` and swiftc rejects the redeclaration. The same collision occurs with `controller`. The schema promises that a type named by a Swift action is taken into account when choosing generated names.
- evidence: read
- severity: medium
- fix: none outside where
- size: function
- cause: unconditional global names in main.swift
- confidence: sure

## Adding a global shortcut can break an existing Swift action type
- where: internal/backend/swiftappkit/emit.go:69 (Emit)
- scenario: A project uses `swift: Hotkey.configure` with its own `enum Hotkey` in Sources. It builds until the author adds `app.hotkey: cmd+shift+space`. The emitter then includes PerchHotkey.swift, whose top-level `final class Hotkey` collides with that declared action type. The same problem occurs for a project that defines `WebWindow` and adds `window:`. The emitter already reserves action types when choosing watch and shape names, but conditional runtime files bypass that protection.
- evidence: read
- severity: medium
- fix: internal/backend/swiftappkit/hotkey.go, internal/backend/swiftappkit/main.go, internal/backend/swiftappkit/window.go, internal/backend/swiftappkit/runtime/window/Hotkey.swift, internal/backend/swiftappkit/runtime/window/Window.swift
- size: design
- cause: conditional runtime types use fixed module-scope names
- confidence: sure

## The mirrored Status menu drops menu tint
- where: internal/backend/swiftappkit/window.go:45 (emitWindowSetup)
- scenario: Configure a window and `app.tint: {color: teal, style: chip, opacity: 0.8, menu: true}` on macOS 26 with the supported toolchain. The status item's dropdown and its submenus get the teal glass and matching foreground. Open the window and use its mirrored Status menu for the same commands. Its glass and foreground use the system appearance because the only emitted MenuGlass observer tracks the status item's own NSMenu.
- evidence: read
- severity: low
- fix: internal/backend/swiftappkit/main.go, internal/backend/swiftappkit/runtime/window/Window.swift
- size: function
- cause: tint tracking is attached to only one live menu
- confidence: sure

## A global shortcut can intercept a status menu command with the same key
- where: internal/backend/swiftappkit/hotkey.go:59 (emitHotkey)
- scenario: Set `app.hotkey: cmd+shift+r` and add `{text: Refresh, key: cmd+shift+r, run: [refresh]}` to the status menu. The spec accepts both bindings. With the menu open, the Carbon registration still consumes the keystroke and the configured menu key cannot run Refresh. The window menu already has a build-time overlap check for this same interception.
- evidence: read
- severity: medium
- fix: internal/spec/validate.go
- size: function
- cause: global registration overlaps a menu-local binding
- confidence: likely

## Files read

internal/backend/swiftappkit/emit.go
internal/backend/swiftappkit/hotkey.go
internal/backend/swiftappkit/main.go
internal/backend/swiftappkit/preview.go
internal/backend/swiftappkit/window.go

<!-- done: 4 findings, files read: 5 -->
