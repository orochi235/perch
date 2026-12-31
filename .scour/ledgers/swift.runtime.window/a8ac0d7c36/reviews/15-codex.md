## Reload turns a page reached by form submission into a GET
- where: internal/backend/swiftappkit/runtime/window/Window.swift:98 (WebWindow.reload)
- scenario: Submit a dashboard search form that POSTs to /search and renders results directly. Choose View > Reload. The window builds a new request from the URL alone, so /search receives a GET without the search fields and may return 405 or an empty search. Reload should fetch the displayed results using the committed navigation's request semantics.
- evidence: read
- severity: medium
- fix:
- size: design
- cause: reload retains only the displayed URL
- confidence: sure

## Global hotkeys can take window commands on non-US keyboards
- where: internal/backend/swiftappkit/runtime/window/Window.swift:290 (MainMenu.editMenuItem)
- scenario: On a German QWERTZ layout, configure a dashboard app with app.hotkey set to cmd+y. The parser accepts it and the emitter registers the physical US Y position, which produces Z on that layout. The Edit menu binds Undo to the character z. Pressing Command-Z in a dashboard field is captured by the global shortcut and opens the status menu instead of undoing the edit.
- evidence: read
- severity: medium
- fix: internal/backend/swiftappkit/runtime/window/Hotkey.swift, internal/backend/swiftappkit/hotkey.go, internal/spec/window.go
- size: design
- cause: collision check equates physical key positions with character shortcuts
- confidence: likely

## Dashboard confirmation dialogs silently cancel the user's action
- where: internal/backend/swiftappkit/runtime/window/Window.swift:145 (WebWindow WKUIDelegate)
- scenario: Click a dashboard's Remove button whose handler calls window.confirm before removing an entry. The UI delegate implements only new-window creation. WebKit's default for an unhandled JavaScript confirmation returns false, so the dashboard behaves as if the user canceled without offering a choice. It should present the confirmation and pass the user's answer to the page.
- evidence: read
- severity: medium
- fix:
- size: function
- cause: JavaScript confirmation has no UI delegate handler
- confidence: likely

## Reopening a committed error page skips recovery while a resource is still loading
- where: internal/backend/swiftappkit/runtime/window/Window.swift:62 (WebWindow.show)
- scenario: The dashboard commits a 503 HTML page whose image request is stalled. The server comes back up and can answer the dashboard URL, but the old resource request remains outstanding. Close and reopen the window during that interval. The 503 has already set pageFailed, but the web view is still loading, so the window keeps the error page and schedules no retry after loading ends. Reopening a committed HTTP error should retry the configured URL.
- evidence: read
- severity: medium
- fix:
- size: function
- cause: retry gate conflates provisional navigation with loading a committed document
- confidence: likely

## Files read

internal/backend/swiftappkit/runtime/window/Hotkey.swift
internal/backend/swiftappkit/runtime/window/Window.swift

<!-- done: 4 findings, files read: 2 -->
