## Canceling a committed page load makes the next open discard the page
- where: internal/backend/swiftappkit/runtime/window/Window.swift:150 (webView(_:didFail:withError:))
- scenario: A dashboard sends enough HTML to commit and display its controls while it continues streaming the document. Its script calls window.stop() after the controls are usable. A cancellation delivered after commit sets pageFailed, so closing and reopening requests the configured URL again and discards the displayed state. The schema says cancellation alone should leave the displayed page in place on reopen.
- evidence: read
- severity: medium
- fix: 
- size: function
- cause: cancellation is filtered only in the provisional failure callback
- confidence: likely

## Reopening a cacheable HTTP error can replay the error after the server recovers
- where: internal/backend/swiftappkit/runtime/window/Window.swift:88 (WebWindow.load)
- scenario: A dashboard URL returns a cacheable 404 with Cache-Control: max-age=300 while its route is being deployed. The route starts serving 200, and the user closes and reopens the window within five minutes. The recorded HTTP failure triggers load(), but its default request cache policy permits reusing the fresh cached 404 instead of fetching the recovered page.
- evidence: read
- severity: medium
- fix: 
- size: line
- cause: recovery uses the default protocol cache policy
- confidence: likely

## View → Reload returns to the configured start page
- where: internal/backend/swiftappkit/runtime/window/Window.swift:88 (WebWindow.load)
- scenario: Open a dashboard configured at /, follow an ordinary link to /jobs/42, then press Command-R. The generated reloadWindow action calls load(), which requests / and leaves the job page. Reload should refresh the page being viewed, with the configured URL available as a fallback when the first navigation never committed.
- evidence: read
- severity: medium
- fix: internal/backend/swiftappkit/window.go
- size: function
- cause: initial navigation and explicit reload share the configured URL
- confidence: sure

## Two Hotkey instances claim the same Carbon event identity
- where: internal/backend/swiftappkit/runtime/window/Hotkey.swift:15 (Hotkey.init)
- scenario: An app with a generated app.hotkey retains another Hotkey for a different chord in its documented Sources launch hook. Both registrations pass the same signature and ID to the same event target, and both callbacks filter on that same pair. They cannot dispatch each accepted chord to its own closure. An accepted second registration can intercept the generated shortcut, which should still open the menu.
- evidence: read
- severity: low
- fix:
- size: design
- cause: event identity is static across registrations
- confidence: likely

## Files read

internal/backend/swiftappkit/runtime/window/Hotkey.swift
internal/backend/swiftappkit/runtime/window/Window.swift

<!-- done: 4 findings, files read: 2 -->
