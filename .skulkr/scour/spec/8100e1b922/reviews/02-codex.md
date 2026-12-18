## A second YAML document is silently ignored
- where: internal/spec/spec.go:97 (ParseWith)
- scenario: Put a menu in a second document after a valid app document and a `---` separator. The single yaml.Unmarshal yields the first document, so build emits an app without the authored menu and never checks the second document for invalid keys. The single-document format should reject trailing documents.
- evidence: read
- severity: medium
- size: function
- cause: single decode without an EOF check
- confidence: sure

## App string fields accept unquoted numbers and booleans
- where: internal/spec/spec.go:110 (ParseWith)
- scenario: Write `app: {name: true, id: 123, icon: tray, interval: 5s}`. The YAML decoder coerces scalars into rawApp's Go strings, and the subsequent identity check accepts both resulting strings. The documented and editor-schema string fields should reject these scalar types. ParseIdentity uses the same coercing field types, so it needs to agree with build.
- evidence: read
- severity: low
- size: function
- cause: Go string decoding coerces YAML scalar tags
- confidence: sure

## An explicit empty window size gets the default dimensions
- where: internal/spec/window.go:69 (parseWindow)
- scenario: Set `window: {url: 'http://localhost:4747/', size: []}`. Build succeeds and emits a 1024×768 window. The documented size pair and the editor schema require two values when size is present.
- evidence: read
- severity: low
- size: function
- cause: empty and omitted sizes share the default branch
- confidence: sure

## A mistyped window URL scheme builds a window that cannot load
- where: internal/spec/window.go:87 (Window.validate)
- scenario: Set `window.url: htps://example.com/`. The URL has both a scheme and a host, so build accepts it and emits a WKWebView load for an unsupported scheme. Opening the window produces no page and reopening retries the same load. Build should reject unsupported schemes.
- evidence: read
- severity: medium
- size: line
- cause: URL validation checks scheme presence without checking loadability
- confidence: sure

## Zoom bounds can make Actual Size unable to reset to 100 percent
- where: internal/spec/window.go:104 (Window.validate)
- scenario: Set `zoom: {min: 1.25, max: 2, step: 0.25}`. A new WebView starts at 100 percent, but View → Actual Size calls setZoom(1), which clamps to 125 percent. The startup size and the reset command should agree.
- evidence: read
- severity: low
- fix: internal/backend/swiftappkit/runtime/window/Window.swift, docs/schema.md
- size: design
- cause: permitted zoom ranges can exclude the reset value
- confidence: sure

## Missing status artwork is reported at the wrong source location after outlet expansion
- where: internal/spec/icons.go:19 (Spec.Icons)
- scenario: Use the shipped service template, which inserts a status rule ahead of the file's rules when there is no default outlet. Give the file's first status rule a missing asset. The build error points to status[1].icon although the author wrote status[0].icon. Template artwork likewise gets an index into the expanded list instead of its template location.
- evidence: read
- severity: low
- size: line
- cause: expanded index used in place of the rule's stored source path
- confidence: sure

## A relative literal POST URL passes build and fails every time the item is used
- where: internal/spec/validate.go:125 (Spec.validateAction)
- scenario: Set a menu item's post URL to `/api/reload` after copying a path from a web app. The check only requires a nonempty string. The emitted action passes the URL to URLSession without a base URL, so clicking can only fail. Build can reject a literal endpoint that cannot make an HTTP request while leaving interpolated values to runtime validation.
- evidence: read
- severity: low
- size: function
- cause: literal endpoint checked only for presence
- confidence: sure

## Files read

internal/spec/icons.go
internal/spec/spec.go
internal/spec/types.go
internal/spec/validate.go
internal/spec/window.go

<!-- done: 7 findings, files read: 5 -->
