## A second YAML document is silently ignored
- where: internal/spec/spec.go:95 (ParseWith)
- scenario: Put a valid app in the first YAML document and a menu after a second `---` marker. The build emits the first document's app with the default Quit menu and drops the authored menu. The single-document format should reject the extra document.
- evidence: read
- severity: medium
- fix:
- size: function
- cause: single-document unmarshal without an end-of-stream check
- confidence: sure

## An explicit empty window size silently uses the default size
- where: internal/spec/window.go:68 (parseWindow)
- scenario: Write `window: {url: "http://localhost:4747/", size: []}`. The build emits a 1024×768 window, even though a supplied size must contain width and height. The default is for an omitted size.
- evidence: read
- severity: low
- fix:
- size: function
- cause: omitted and empty size treated alike
- confidence: sure

## Actual Size can set the page to 125% zoom
- where: internal/spec/window.go:94 (Window.validate)
- scenario: Set `zoom: {min: 1.25, max: 2.0, step: 0.1}`. A fresh window opens at 100%, but after Zoom In, Actual Size calls setZoom(1) and clamps to 125%. The configuration should either require bounds containing 1.0 or support the 1.0 reset consistently.
- evidence: read
- severity: low
- fix:
- size: function
- cause: accepted zoom bounds exclude the reset value
- confidence: sure

## A mistyped window URL scheme builds a window that cannot load
- where: internal/spec/window.go:87 (Window.validate)
- scenario: Write `window: {url: "htps://localhost:4747/"}`. Go accepts the scheme and host, and the generated window passes the URL directly to WKWebView, which has no handler for that scheme. Opening the window yields a failed navigation instead of a build error.
- evidence: read
- severity: medium
- fix:
- size: line
- cause: URL validation checks for any scheme instead of a supported scheme
- confidence: sure

## Fractional window dimensions are silently truncated
- where: internal/spec/window.go:40 (rawWindow)
- scenario: Write `size: [1280.5, 860]`. The editor schema requires integers, but YAML decoding into Go ints truncates 1280.5 to 1280 and the emitted window uses that width. The build should reject the fractional dimension.
- evidence: read
- severity: low
- fix:
- size: function
- cause: YAML numeric coercion before validating dimensions
- confidence: sure

## A run action with an empty executable passes validation
- where: internal/spec/validate.go:121 (Spec.validateAction)
- scenario: Write `{text: Refresh, run: ["", --refresh]}`, for example after clearing a command copied from another config. The build emits an enabled Refresh item that passes an empty executable name to the process launcher and fails on every click. The static empty executable should be rejected during the build.
- evidence: read
- severity: low
- fix:
- size: line
- cause: argv validation checks only the list length
- confidence: sure

## Files read

internal/spec/icons.go
internal/spec/spec.go
internal/spec/types.go
internal/spec/validate.go
internal/spec/window.go

<!-- done: 6 findings, files read: 5 -->
