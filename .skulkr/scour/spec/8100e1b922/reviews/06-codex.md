## A templated POST scheme bypasses validation of a missing host
- where: internal/spec/validate.go:143 (checkPostURL)
- scenario: Set a menu action's post.url to "{{'https'}}://". The first hole can supply the scheme, so the validator accepts the entire target. The backend lowers the hole to a string and the runtime attempts a POST with no host, which fails when clicked. Build should reject the literal empty authority.
- evidence: read
- severity: medium
- fix:
- size: function
- cause: scheme-hole exception skips validation of the rest of the URL
- confidence: sure

## An explicit null app gutter silently enables the gutter
- where: internal/spec/spec.go:162 (ParseWith)
- scenario: Accidentally leave `app.gutter:` blank while trying to disable it. YAML decodes the null into a nil pointer and the generated menu keeps showing the column, although the boolean field requires a value when present.
- evidence: read
- severity: low
- fix:
- size: line
- cause: nullable boolean decoding conflates omission with null
- confidence: sure

## An explicit null window zoom silently removes zoom controls
- where: internal/spec/window.go:75 (parseWindow)
- scenario: Leave `window.zoom:` blank while entering the min, max and step configuration. YAML decodes the null to a nil pointer and the backend omits the zoom config, so the View menu has no zoom commands. The schema allows omission or a mapping with all three settings. An explicitly empty value should fail the build.
- evidence: read
- severity: low
- fix:
- size: function
- cause: pointer decoding conflates a null zoom block with omission
- confidence: sure

## A window URL with an out-of-range port passes build validation
- where: internal/spec/window.go:107 (Window.validate)
- scenario: Mistype a local dashboard's port as `http://localhost:47470` with an extra digit, for example `http://localhost:474700/`. Go's URL parser accepts the all-digit port and the host is nonempty, so perch emits the URL unchanged. WebKit cannot connect to a TCP port above 65535, so opening the dashboard fails. The invalid literal port can be rejected during build.
- evidence: read
- severity: medium
- fix: internal/spec/node/url.go
- size: function
- cause: URL validation checks port syntax without checking its range
- confidence: sure

## Files read

internal/spec/icons.go
internal/spec/spec.go
internal/spec/types.go
internal/spec/validate.go
internal/spec/window.go

<!-- done: 4 findings, files read: 5 -->
