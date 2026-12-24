## Reopening can reuse the cached HTTP error instead of fetching the recovered page
- where: internal/backend/swiftappkit/runtime/window/Window.swift:88 (load)
- scenario: The dashboard serves a cacheable 404 with `Cache-Control: max-age=300` while its route is being deployed. After the route comes up, closing and reopening enters the failure retry path, but its default URLRequest cache policy can reuse the fresh cached 404. The retry should fetch the page again so the recovered dashboard appears immediately.
- evidence: read
- severity: medium
- fix:
- size: line
- cause: failure retry uses the normal cache policy
- confidence: likely

## View Reload returns to the configured start page after following a link
- where: internal/backend/swiftappkit/runtime/window/Window.swift:258 (viewMenuItem)
- scenario: Open a dashboard at `/`, follow a link to `/jobs/42`, and press Cmd-R to refresh that job. The generated reloadWindow action calls load(), which always requests `/` and takes the user away from the job. View Reload should refresh the displayed page and still have a fallback when the initial load left no page.
- evidence: read
- severity: medium
- fix: internal/backend/swiftappkit/window.go
- size: function
- cause: page reload shares the configured entry URL loader
- confidence: sure

## A global shortcut can steal the window’s Close or Quit key
- where: internal/backend/swiftappkit/runtime/window/Hotkey.swift:36 (init)
- scenario: Declare a window and set `app.hotkey: cmd+q`, which passes hotkey validation. When Carbon accepts the registration, it consumes Cmd-Q even with the dashboard focused and opens the status menu. The window schema promises that Cmd-Q closes the window. The same conflict occurs with `cmd+opt+q` and the window’s Quit command.
- evidence: read
- severity: medium
- fix: internal/spec/spec.go, internal/spec/window.go
- size: function
- cause: global shortcut validation ignores the window’s reserved commands
- confidence: likely

## Canceling a navigation after commit marks the visible page failed
- where: internal/backend/swiftappkit/runtime/window/Window.swift:150 (webView(_:didFail:withError:))
- scenario: A dashboard sends its HTML and commits while a slow response is still loading. The page stops the load with `window.stop()` after commit and WebKit delivers a committed-navigation cancellation. The failure callback marks the visible page failed, so the next close and reopen loads the start URL and loses the page state. Cancellations should preserve the state established by the committed response, as the provisional failure callback already does for the previous page.
- evidence: read
- severity: medium
- fix:
- size: line
- cause: cancellation filtering only covers provisional navigation
- confidence: likely

## Files read

internal/backend/swiftappkit/runtime/window/Hotkey.swift
internal/backend/swiftappkit/runtime/window/Window.swift

<!-- done: 4 findings, files read: 2 -->
