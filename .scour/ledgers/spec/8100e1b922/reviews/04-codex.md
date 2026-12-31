
## YAML 1.1 boolean spellings silently change the app gutter
- where: internal/spec/spec.go:162 (ParseWith)
- scenario: Write `app.gutter: off` expecting a diagnostic for a non-boolean value. The typed YAML decoder treats the string as false and the generated menu hides the gutter. With a toggle present, the build blames the toggle for using a gutter the author never set to false.
- evidence: read
- severity: low
- fix:
- size: line
- cause: direct decoding into a boolean pointer bypasses the strict boolean reader
- confidence: sure

## Uninstall accepts the first app identity in a multi-document file
- where: internal/spec/spec.go:87 (ParseIdentity)
- scenario: Concatenate two complete specs separated by `---`, with the old app first and its replacement second. Build rejects the ambiguous file, but uninstall loads the first app's ID and name and removes that installation.
- evidence: read
- severity: medium
- fix: internal/spec/node/document.go
- size: function
- cause: identity parsing uses a first-document-only decoder
- confidence: sure

## Window URL validation accepts an impossible TCP port
- where: internal/spec/window.go:107 (Window.validate)
- scenario: Write `window: {url: "http://localhost:65536/"}` and a menu item that opens it. The build succeeds because Go's URL parser only checks that the port contains digits and the helper only checks the scheme and hostname. The generated WebKit window can never load that endpoint. An out-of-range literal port should be diagnosed during the build.
- evidence: read
- severity: medium
- fix: internal/spec/node/url.go
- size: function
- cause: HTTP URL validation omits the port range
- confidence: sure

## A null zoom declaration silently disables zoom controls
- where: internal/spec/window.go:75 (parseWindow)
- scenario: Leave `zoom:` blank while editing a valid window declaration. The YAML decoder sets the pointer to nil, the build succeeds, and the emitted View menu has no zoom controls. The schema requires an object with min, max and step when the key is supplied.
- evidence: read
- severity: low
- fix:
- size: function
- cause: decoding collapses an explicit null into an omitted key
- confidence: sure

## An explicitly blank window title is replaced by the app name
- where: internal/spec/window.go:72 (parseWindow)
- scenario: Use `title: ""` to leave the title bar text blank on a dashboard. The schema accepts the empty string, but the emitted window initializer receives the app name, and the runtime assigns that name to the window title.
- evidence: read
- severity: low
- fix:
- size: line
- cause: title default depends on value instead of key presence
- confidence: sure

## POST URL validation rejects a hole that supplies a percent escape
- where: internal/spec/validate.go:149 (checkPostURL)
- scenario: Use `post: {url: "https://example.com/items/%{{code.out}}", body: {}}` with a command watch that emits a two-digit hex code such as `2F`. Validation substitutes one digit and rejects the resulting incomplete escape `%1`. Its fallback also rejects the raw braces after the percent sign. The emitted template would produce the valid path `/items/%2F`.
- evidence: read
- severity: low
- fix:
- size: function
- cause: a single placeholder cannot represent all valid URL components
- confidence: sure

## Files read

internal/spec/icons.go
internal/spec/spec.go
internal/spec/types.go
internal/spec/validate.go
internal/spec/window.go

<!-- done: 6 findings, files read: 5 -->
