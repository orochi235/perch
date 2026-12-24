## Stopping a page after it commits makes the next reopen discard it
- where: internal/backend/swiftappkit/runtime/window/Window.swift:150 (webView(_:didFail:withError:))
- scenario: A dashboard streams a 200 HTML response and renders its controls while the response is still arriving. The page calls window.stop() after the document commits, as a Stop control can do. A cancellation delivered through didFail marks the visible page failed, so closing and reopening loads the configured URL again and loses the page's state. The schema excludes canceled navigations from reload-on-reopen, and the provisional failure callback already excludes this same cancellation.
- evidence: read
- severity: medium
- fix: internal/backend/swiftappkit/aqua_test.go
- size: function
- cause: cancellation is filtered only before commit
- confidence: likely

## Reload can reuse a fresh cached response instead of fetching the dashboard
- where: internal/backend/swiftappkit/runtime/window/Window.swift:88 (load)
- scenario: A dashboard sends its HTML with Cache-Control: max-age=300. The user changes something on the server and selects View > Reload or a generated window: reload item before the five minutes elapse. Both go through a default-policy URLRequest, which can serve the cached HTML, even though the user explicitly asked to reload and the schema calls for a fresh load.
- evidence: read
- severity: medium
- fix: internal/backend/swiftappkit/aqua_test.go
- size: line
- cause: reload uses the default request cache policy
- confidence: likely

## Two Hotkey instances cannot route presses to their own callbacks
- where: internal/backend/swiftappkit/runtime/window/Hotkey.swift:15 (Hotkey.init)
- scenario: A window app configures app.hotkey and hand-written Sources code uses the same available Swift class to bind a different chord for an app action. Both instances register the same Carbon event ID, and both application-target handlers match that ID. A handler that receives either chord consumes the event after firing its own closure, so the two shortcuts cannot dispatch independently.
- evidence: read
- severity: low
- fix: internal/backend/swiftappkit/hotkey_test.go
- size: design
- cause: a constant event ID is shared by all instances
- confidence: sure

## Dashboard links that request a new tab silently do nothing
- where: internal/backend/swiftappkit/runtime/window/Window.swift:64 (show)
- scenario: A dashboard links to its documentation with an ordinary HTTPS anchor using target="_blank". Clicking it asks WebKit to create another browsing context. The generated view sets only a navigation delegate and supplies no UI delegate to handle that request, so the click neither navigates the existing window nor opens the documentation elsewhere.
- evidence: read
- severity: medium
- fix: internal/backend/swiftappkit/aqua_test.go
- size: function
- cause: no handler for new browsing contexts
- confidence: likely

## The open Status mirror keeps offering actions invalidated by a poll
- where: internal/backend/swiftappkit/runtime/window/Window.swift:179 (MenuMirror.menuNeedsUpdate)
- scenario: Open the window's Status menu while a watched LaunchAgent is loaded. If an in-flight poll completes after the agent stops or is unloaded elsewhere, the controller refreshes the status item's rows only. The open mirror still offers the old Stop action, which can now fail when selected. The two menus should show the same actions against the latest results.
- evidence: read
- severity: medium
- fix: internal/backend/swiftappkit/main.go, internal/backend/swiftappkit/runtime/menu/Menu.swift
- size: design
- cause: live poll refresh only updates the status-item menu
- confidence: sure

## Files read

internal/backend/swiftappkit/runtime/window/Hotkey.swift
internal/backend/swiftappkit/runtime/window/Window.swift

<!-- done: 5 findings, files read: 2 -->
