## Reload can fetch a pending link instead of the page on screen
- where: internal/backend/swiftappkit/runtime/window/Window.swift:98 (WebWindow.reload)
- scenario: With the dashboard visible, follow a link to a slow endpoint and press Cmd-R before it returns response headers. WKWebView.url can already report the provisional URL while the dashboard document is still on screen. Reload then restarts the slow request, whereas the schema says it should fetch the page being shown.
- evidence: read
- severity: medium
- size: design
- cause: active URL used as committed document URL
- confidence: likely

## Reload turns a displayed POST result into a GET
- where: internal/backend/swiftappkit/runtime/window/Window.swift:103 (WebWindow.request)
- scenario: Submit a dashboard filter form using POST to an endpoint that renders the filtered results directly, without redirecting. Cmd-R builds a fresh default GET to that endpoint, so a POST-only handler returns 405 instead of reloading the displayed results or asking before resubmitting the form.
- evidence: read
- severity: low
- size: design
- cause: reload reconstructs navigation from the URL alone
- confidence: sure

## A page can open an external browser tab on an unrelated keypress
- where: internal/backend/swiftappkit/runtime/window/Window.swift:149 (WebWindow.webView(_:createWebViewWith:for:windowFeatures:))
- scenario: A dashboard registers a keydown handler that calls window.open with an HTTPS URL. Typing a letter into a filter supplies WebKit user activation even though the user did not follow a link. Once WebKit calls the UI delegate, perch opens the URL based on its scheme alone. The schema limits external opens to links the user clicks.
- evidence: read
- severity: medium
- size: function
- cause: popup eligibility used as proof of link activation
- confidence: likely

## Reloading an anchored dashboard can do a same-document navigation
- where: internal/backend/swiftappkit/runtime/window/Window.swift:103 (WebWindow.request)
- scenario: Follow a table-of-contents link to the dashboard's #jobs section, then choose View > Reload after the server data changes. Loading the current URL with its fragment as an ordinary navigation lets WebKit take its same-document fragment path. No HTTP request is made on that path, so the cache policy cannot deliver the fresh page the schema promises.
- evidence: read
- severity: medium
- size: function
- cause: ordinary fragment navigation used for reload
- confidence: likely

## Files read

internal/backend/swiftappkit/runtime/window/Hotkey.swift
internal/backend/swiftappkit/runtime/window/Window.swift

<!-- done: 4 findings, files read: 2 -->
