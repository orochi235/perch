## A quoted app.gutter value can silently remove the checkmark column
- where: internal/spec/spec.go:69 (rawApp)
- scenario: Write `gutter: "off"` under `app` in an otherwise valid file. yaml.v3 accepts the quoted string as false when decoding into a bool pointer. ParseWith sets NoGutter and the emitted menu drops its gutter, even though the schema requires a YAML boolean.
- evidence: read
- severity: low
- size: line
- cause: coercive YAML bool decoding
- confidence: sure

## An explicitly empty window title is replaced by the app name
- where: internal/spec/window.go:72 (parseWindow)
- scenario: Set `window: {url: "http://localhost:4747/", title: ""}` to give the dashboard an empty title. The empty string is overwritten with app.name, which the Swift window assigns to NSWindow.title. The default should apply when the title is omitted.
- evidence: read
- severity: low
- size: line
- cause: empty title conflated with omitted title
- confidence: sure

## An empty zoom block silently disables the window's zoom controls
- where: internal/spec/window.go:40 (rawWindow)
- scenario: Add a bare `zoom:` under a valid `window:` while configuring the dashboard. YAML null becomes a nil pointer, so the build treats the key as omitted and emits a View menu without zoom controls. A written zoom block must supply min, max and step.
- evidence: read
- severity: low
- size: function
- cause: null and omission decode to the same pointer
- confidence: sure

## A POST URL template can bypass scheme validation with a fixed invalid prefix
- where: internal/spec/validate.go:144 (checkPostURL)
- scenario: Set a menu item's POST URL to `htp{{'s'}}://localhost:4747/reload` with a body. The literal typo makes an HTTP(S) scheme impossible, but the first hole bypasses validation. CEL lowers the string normally and Swift tries to POST to `htps://localhost:4747/reload` when clicked. The build should flag the invalid prefix.
- evidence: read
- severity: medium
- size: function
- cause: scheme deferral ignores the fixed prefix
- confidence: sure

## Files read

internal/spec/icons.go
internal/spec/spec.go
internal/spec/types.go
internal/spec/validate.go
internal/spec/window.go

<!-- done: 4 findings, files read: 5 -->
