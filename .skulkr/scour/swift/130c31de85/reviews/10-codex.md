## A global hotkey can displace the same shortcut on a menu action
- where: internal/backend/swiftappkit/hotkey.go:59 (emitHotkey)
- scenario: Set app.hotkey to cmd+r and give a status-menu Refresh action key: cmd+r. The spec accepts both. After global registration succeeds, Carbon consumes the shortcut and routes it to performClick even while the menu is open. The menu item's key should activate Refresh while the menu is open, or the build should reject the conflict.
- evidence: read
- severity: medium
- fix: internal/spec/validate.go
- size: function
- cause: global registration ignores menu-local shortcut conflicts
- confidence: likely

## Closing and reopening a renamed app loses its saved window frame
- where: internal/backend/swiftappkit/window.go:30 (emitWindowMembers)
- scenario: Resize the Dashboard window, quit, then rebuild with the same app.id and a new app.name. The app keeps its preferences domain, but WebWindow receives a different frame autosave key and opens at the default size and position. The frame should follow the app across launches under the same ID.
- evidence: read
- severity: low
- fix: internal/backend/swiftappkit/runtime/window/Window.swift
- size: function
- cause: frame key derived from mutable display name
- confidence: sure

## A Reload action reports success before the window has ever loaded
- where: internal/backend/swiftappkit/window.go:68 (emitWindowActions)
- scenario: Declare a window and put both Open and Reload in the status menu. Choose Reload immediately after launching the app. The action is offered and Windows.perform reports success and re-polls, but WebWindow.reload makes no request because the web view is only created by Open. Reload should fetch the configured URL when there is no current page, or be unavailable in that state.
- evidence: read
- severity: low
- fix: internal/backend/swiftappkit/runtime/window/Window.swift, internal/backend/swiftappkit/runtime/Actions.swift
- size: function
- cause: always-available action targets a lazily created web view
- confidence: sure

## HTTP previews cannot represent a failed transfer with a successful status
- where: internal/backend/swiftappkit/preview.go:59 (sampleCall)
- scenario: A watch receives HTTP 200 headers but the connection fails before the full response body arrives. When URLSession supplies the HTTP response and the transfer error, Watcher.http records status 200 with ok false. A docs state for the same watch cannot reproduce a menu guarded by `api.status == 200 && !api.ok`. The preview derives ok solely from the status, so 200 hides that menu item and any other status also hides it.
- evidence: read
- severity: low
- fix: internal/preview/preview.go, internal/backend/swiftappkit/runtime/Preview.swift
- size: design
- cause: HTTP sample model cannot express transfer success separately from status
- confidence: likely

## Files read

internal/backend/swiftappkit/emit.go
internal/backend/swiftappkit/hotkey.go
internal/backend/swiftappkit/main.go
internal/backend/swiftappkit/preview.go
internal/backend/swiftappkit/window.go

<!-- done: 4 findings, files read: 5 -->
