## App gutter accepts YAML values outside the boolean schema
- where: internal/spec/spec.go:69 (rawApp)
- scenario: Write `app.gutter: off` while configuring the top-level menu. yaml.v3's typed bool decoder treats the YAML 1.1 spelling as false, so the emitted menu loses its gutter, and a toggle row can fail validation for the missing gutter. The documented boolean field should reject the value at app.gutter. An explicit null also bypasses validation by becoming a nil pointer and leaving the gutter on.
- evidence: read
- severity: low
- fix: internal/spec/spec.go
- size: function
- cause: permissive YAML decoding into a bool pointer
- confidence: sure

## A leading POST URL hole bypasses checks on the literal host and port
- where: internal/spec/validate.go:144 (checkPostURL)
- scenario: Use `post: {url: "{{ 'http' }}://localhost:eighty/reload", body: {}}`. The initial hole skips URL validation entirely. Lowering emits the string with its invalid literal port, and activating the item fails in Actions.post. The fixed part should cause a build error, even when the scheme is supplied by a hole.
- evidence: read
- severity: low
- fix: internal/spec/validate.go
- size: function
- cause: whole-target validation bypass for a scheme hole
- confidence: sure

## An out-of-range literal port passes build validation
- where: internal/spec/window.go:107 (Window.validate)
- scenario: Declare `window: {url: "http://localhost:65536/"}` and open it from the menu. Go's URL parser accepts the numeric port and the validator checks only scheme and hostname. The emitted WebKit window cannot request that endpoint. The same validator accepts the same target in a literal post.url, where the error surfaces on activation. A port outside the usable range should fail at build time.
- evidence: read
- severity: low
- fix: internal/spec/node/url.go
- size: function
- cause: numeric port parsed without a range check
- confidence: sure

## An explicitly empty window title is replaced with the app name
- where: internal/spec/window.go:72 (parseWindow)
- scenario: Set `window: {url: "http://localhost:4747/", title: ""}` to leave the native window title blank. The parser substitutes app.name and the emitted runtime assigns that value to the title. The documented string should be preserved when specified.
- evidence: read
- severity: low
- fix: internal/spec/window.go
- size: line
- cause: omission and empty string share the same default check
- confidence: sure

## A POST URL hole cannot supply the authority delimiter after a literal scheme
- where: internal/spec/validate.go:148 (checkPostURL)
- scenario: Use `post: {url: "https:{{endpoint.out}}/reload", body: {}}` with a run watch that returns `//localhost:4747` without a trailing newline. The resulting target would be `https://localhost:4747/reload`, but checking either the digit substitution or the raw template finds no host and rejects the build before lowering. A template whose hole supplies the delimiter and host should be eligible for runtime resolution, as one whose hole includes the scheme already is.
- evidence: read
- severity: low
- fix: internal/spec/validate.go
- size: function
- cause: digit stand-in cannot represent URL delimiters
- confidence: sure

## Files read

internal/spec/icons.go
internal/spec/spec.go
internal/spec/types.go
internal/spec/validate.go
internal/spec/window.go

<!-- done: 5 findings, files read: 5 -->
