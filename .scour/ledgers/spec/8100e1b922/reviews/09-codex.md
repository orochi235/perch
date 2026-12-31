## An explicit empty window title is replaced by the app name
- where: internal/spec/window.go:72 (parseWindow)
- scenario: Set `window: {url: "http://localhost:4747/", title: ""}` to give the dashboard a blank title. The parser substitutes the app name and the Swift backend emits that name for the window title. The documented default applies when the title is omitted, and an explicit empty string is a valid title.
- evidence: read
- severity: low
- fix:
- size: line
- cause: empty title used as the absence sentinel
- confidence: sure

## A POST URL hole can bypass the HTTP scheme requirement
- where: internal/spec/validate.go:144 (checkPostURL)
- scenario: Set an action's URL to `"{{'ftp'}}://example.com/upload"`. The leading hole bypasses URL validation, CEL lowers the constant string, and the Swift POST path accepts the interpolated target as a Foundation URL and attempts to send it. The fixed result is outside the documented HTTP(S) contract and should fail the build.
- evidence: read
- severity: medium
- fix: internal/backend/swiftappkit/render/menu.go, internal/backend/swiftappkit/runtime/Actions.swift
- size: design
- cause: scheme check skipped for interpolated prefixes
- confidence: sure

## A templated POST URL can be rejected even when it resolves to a valid HTTP URL
- where: internal/spec/validate.go:143 (checkPostURL)
- scenario: Use `post: {url: "https:{{'//'}}example.com/api", body: {refresh: true}}`. The colon before the hole blocks the deferred-validation path, and both the digit-substituted text and the original text have no parsed host. The build rejects the action even though its supported string interpolation produces `https://example.com/api`.
- evidence: read
- severity: low
- fix:
- size: function
- cause: digit substitution assumes holes cannot supply URL delimiters
- confidence: sure

## An empty zoom declaration silently disables the zoom controls
- where: internal/spec/window.go:75 (parseWindow)
- scenario: Add a `zoom:` line under a valid window URL while editing its configuration, leaving its value empty. YAML decodes it as a nil pointer, so the build succeeds and the backend omits the zoom configuration and controls. An explicit zoom declaration requires a mapping with min, max and step.
- evidence: read
- severity: low
- fix:
- size: function
- cause: null and omitted zoom share the same representation
- confidence: sure

## A mistyped dashboard port passes build validation
- where: internal/spec/window.go:107 (Window.validate)
- scenario: Write `window: {url: "http://localhost:80800/"}` after mistyping port 8080. Go URL parsing retains the digits and the shared validator finds a host, so the build emits the URL. The WebKit window cannot connect to that port. The build should identify the invalid port in the URL.
- evidence: read
- severity: medium
- fix: internal/spec/node/url.go
- size: function
- cause: HTTP URL check never validates the explicit port range
- confidence: sure

## A null app gutter is silently treated as the default
- where: internal/spec/spec.go:162 (ParseWith)
- scenario: Write `app.gutter:` without a value. The scalar is null, so the pointer is nil and the emitted menu keeps its checkmark column. The declared gutter option requires a boolean and should identify the unfinished setting at build time.
- evidence: read
- severity: low
- fix:
- size: function
- cause: nullable boolean decoding loses key presence
- confidence: sure

## Files read

internal/spec/icons.go
internal/spec/spec.go
internal/spec/types.go
internal/spec/validate.go
internal/spec/window.go

<!-- done: 6 findings, files read: 5 -->
