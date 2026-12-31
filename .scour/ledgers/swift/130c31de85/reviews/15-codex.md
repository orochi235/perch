## A global shortcut can consume a status menu item's own shortcut
- where: internal/backend/swiftappkit/hotkey.go:59 (emitHotkey)
- scenario: In an app without a window, set `app.hotkey: cmd+r` and give a Reload action `key: cmd+r`. Both declarations pass validation. The first press opens the status menu, but Carbon still owns the combination inside that menu and the generated callback only clicks the status button. The Reload action cannot receive its documented shortcut while the status menu is open.
- evidence: read
- severity: medium
- fix: internal/spec/validate.go
- size: function
- cause: global registration and menu key validation have separate conflict checks
- confidence: likely

## A hotkey that passes window validation can intercept Undo on a German keyboard
- where: internal/backend/swiftappkit/hotkey.go:59 (emitHotkey)
- scenario: On a German QWERTZ layout, declare a window and `app.hotkey: cmd+y`. The parser permits it because the window's Undo shortcut is listed as `cmd+z`. Carbon registers the physical US Y position, which produces Z on that layout, so pressing the window's displayed Command-Z can open the status menu instead of undoing an edit. The earlier dismissal assumes window shortcuts may be taken by design, but this revision explicitly rejects hotkeys that take the window's main-menu commands. The check compares US positions with AppKit character equivalents.
- evidence: read
- severity: medium
- fix: internal/spec/window.go, internal/backend/swiftappkit/runtime/window/Hotkey.swift
- size: design
- cause: physical key position compared with a character-based menu shortcut
- confidence: likely

## A status badge that renders empty still takes up space in the docs preview
- where: internal/backend/swiftappkit/preview.go:49 (emitDriver)
- scenario: Set the status badge to a run watch's `out` and give the docs preview a sample with `out: "\n"`, as from an empty `echo`. The live app passes the badge through `StatusButton.oneLine`, which returns an empty string. The preview passes the raw badge to `frame`, so the site emits an empty badge flex item and keeps a gap next to the icon. On a chip that wraps the badge, the gap widens the chip.
- evidence: read
- severity: low
- fix: internal/backend/swiftappkit/runtime/Preview.swift
- size: line
- cause: preview bypasses live badge normalization
- confidence: sure

## Renaming an app loses its saved dashboard frame
- where: internal/backend/swiftappkit/window.go:30 (emitWindowMembers)
- scenario: Resize and move the dashboard, quit, change only `app.name` from Dashboard to Team Dashboard, then rebuild and relaunch with the same `app.id`. The new generated window reads a different AppKit frame autosave key from the same preference domain and falls back to its default frame. The schema promises to remember the frame across launches, and the installer already accounts for changing the name under the same app ID.
- evidence: read
- severity: low
- fix: internal/backend/swiftappkit/runtime/window/Window.swift
- size: function
- cause: autosave key derived from mutable display name
- confidence: sure

## Files read

internal/backend/swiftappkit/emit.go
internal/backend/swiftappkit/hotkey.go
internal/backend/swiftappkit/main.go
internal/backend/swiftappkit/preview.go
internal/backend/swiftappkit/window.go

<!-- done: 4 findings, files read: 5 -->
