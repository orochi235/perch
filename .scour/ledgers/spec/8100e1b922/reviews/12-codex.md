## A templated quit button can impersonate Cancel and still quit
- where: internal/spec/validate.go:243 (validateQuit)
- scenario: Set a quit button's text to "{{disk.ok ? 'Quit' : 'Cancel'}}" for an exists watch. When the path is absent, the emitted app displays two Cancel buttons. Clicking the first quits, because the runtime handles the rendered text as a label and identifies Cancel by its position. The documented prohibition on a button named Cancel needs to hold for the displayed label.
- evidence: read
- severity: medium
- fix: internal/backend/swiftappkit/runtime/Actions.swift
- size: function
- cause: reserved labels checked before interpolation only
- confidence: sure

## A duplicate unrelated app key blocks uninstall
- where: internal/spec/spec.go:91 (ParseIdentity)
- scenario: Install a widget, then accidentally add a second icon key to its app block while leaving app.name and app.id intact. perch uninstall fails before reading either identifier because yaml.v3 checks every key in the app mapping when decoding the struct. The identity reader should still locate the installed app when only build settings are invalid.
- evidence: read
- severity: medium
- fix: internal/spec/validate_test.go
- size: function
- cause: identity-only read decodes the entire app mapping as a struct
- confidence: sure

## Window URL and title silently take CEL holes as literal text
- where: internal/spec/window.go:63 (parseWindow)
- scenario: Set window.url to "http://localhost:4747/jobs/{{fleet.data.active}}" and window.title to "Job {{fleet.data.active}}". Even an unknown fleet name passes build. The generator quotes both fields directly, so WebKit requests the literal path and the title displays the braces. The expressions reference describes holes outside watches as build-checked CEL, so unsupported holes in window configuration should be diagnosed if these fields are literal-only.
- evidence: read
- severity: medium
- fix: docs/schema.md, internal/schema/schema.go, internal/spec/window_test.go
- size: function
- cause: literal window strings bypass hole validation
- confidence: sure

## Files read

internal/spec/icons.go
internal/spec/spec.go
internal/spec/types.go
internal/spec/validate.go
internal/spec/window.go

<!-- done: 3 findings, files read: 5 -->
