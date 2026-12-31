## Reload can fetch a pending destination while the previous page is still displayed
- where: internal/backend/swiftappkit/runtime/window/Window.swift:98 (WebWindow.reload)
- scenario: From a loaded dashboard, follow a link whose server is slow to send its response, then press ⌘R before the new document commits. WKWebView.url reflects the provisional destination during the load, so Reload starts another request for the slow link. It should fetch the dashboard document that is still on screen.
- evidence: read
- severity: medium
- size: function
- cause: provisional URL used as displayed URL
- confidence: sure

## Restoring a cached HTTP error page can clear the retry flag
- where: internal/backend/swiftappkit/runtime/window/Window.swift:175 (WebWindow.webView(_:didCommit:))
- scenario: A dashboard link renders a cacheable 404 page with a working link to another page. Follow that link, then use the site's history.back() control to return. When WebKit restores the 404 document from its back-forward cache without a navigation response, the provisional start resets answeredError and the commit marks the 404 healthy. Closing and reopening leaves the user on the 404 instead of fetching window.url.
- evidence: read
- severity: medium
- size: design
- cause: HTTP failure state only stored for the current response
- confidence: likely

## Reload replaces a displayed POST result with a GET
- where: internal/backend/swiftappkit/runtime/window/Window.swift:103 (WebWindow.request)
- scenario: A dashboard submits a read-only filter form by POST and displays the resulting report at a POST-only endpoint. Pressing ⌘R constructs a new URLRequest with the default GET method and no form data. The server responds with 405 instead of refreshing the report being shown.
- evidence: read
- severity: medium
- size: design
- cause: reload discards the document request method and body
- confidence: sure

## Dashboard confirmation dialogs silently cancel actions
- where: internal/backend/swiftappkit/runtime/window/Window.swift:149 (WebWindow WKUIDelegate)
- scenario: A local dashboard's Restart button calls window.confirm before sending the restart request. WebWindow installs itself as the UI delegate but supplies no JavaScript confirmation handler. WebKit returns false without showing the prompt, so the user cannot confirm the action inside the dashboard.
- evidence: read
- severity: medium
- size: function
- cause: no UI delegate handler for JavaScript confirmation
- confidence: sure

## Files read

internal/backend/swiftappkit/runtime/window/Hotkey.swift
internal/backend/swiftappkit/runtime/window/Window.swift

<!-- done: 4 findings, files read: 2 -->
