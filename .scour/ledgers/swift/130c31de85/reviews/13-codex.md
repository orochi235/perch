## A global hotkey can make a status-menu shortcut unreachable
- where: internal/backend/swiftappkit/hotkey.go:55 (emitHotkey)
- scenario: Set app.hotkey to cmd+r and give a top-level Refresh action key: cmd+r. Build accepts both. With the status menu open, Carbon owns that keystroke and the registered handler only clicks the status item. The Refresh action cannot receive its documented shortcut. The build should refuse the conflict or the open menu should receive the keystroke.
- evidence: read
- severity: medium
- fix: internal/spec/validate.go
- size: function
- cause: global registration ignores status-menu key assignments
- confidence: sure

## Window shortcut protection misses collisions on non-US keyboard layouts
- where: internal/backend/swiftappkit/hotkey.go:55 (emitHotkey)
- scenario: On a German QWERTZ keyboard, declare window: and app.hotkey: cmd+y. The window guard accepts it because Undo is recorded as cmd+z. The emitter registers the physical US Y position, which is Z on QWERTZ, while the Edit menu binds the character z. Pressing Command-Z in a WebKit text field opens the status menu and takes Undo. The earlier ruling assumes a conflicting global shortcut was intentionally configured, but the current schema promises to refuse window conflicts and this build accepts one.
- evidence: read
- severity: medium
- fix: internal/spec/window.go, internal/backend/swiftappkit/runtime/window/Window.swift, docs/schema.md
- size: design
- cause: physical hotkey compared with character-based menu shortcut
- confidence: sure

## The schema says omitting menu leaves only an icon, but the app opens a Quit menu
- where: internal/backend/swiftappkit/main.go:194 (emitDraw)
- scenario: Build with only app.name, app.id, app.icon, and app.interval. Clicking the status item opens a one-row Quit menu because the parser supplies the fallback item and the emitter draws it, as the later menu section specifies. The opening paragraph of docs/schema.md instead promises an icon-only app when menu is omitted.
- evidence: read
- severity: low
- fix: docs/schema.md
- size: line
- cause: schema introduction disagrees with the default Quit rule
- confidence: sure

## Files read

internal/backend/swiftappkit/emit.go
internal/backend/swiftappkit/hotkey.go
internal/backend/swiftappkit/main.go
internal/backend/swiftappkit/preview.go
internal/backend/swiftappkit/window.go

<!-- done: 3 findings, files read: 5 -->
