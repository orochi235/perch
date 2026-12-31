## An interpolated quit choice can masquerade as Cancel
- where: internal/spec/validate.go:243 (Spec.validateQuit)
- scenario: Set a quit button's text to `"{{'Cancel'}}"`. The source passes the label check, CEL lowers it to Cancel, and the alert presents two Cancel buttons. Clicking the first quits the app, and runs its action if present. A label such as `"{{' '}}"` likewise reaches the alert as a blank choice. The prompt must preserve an unambiguous Cancel and give every quitting choice a visible label, including after interpolation.
- evidence: read
- severity: medium
- fix: internal/backend/swiftappkit/render/quit.go, internal/backend/swiftappkit/runtime/Actions.swift
- size: function
- cause: validation checks the template source instead of its rendered label
- confidence: sure

## A run action can reject an absolute executable path supplied by a hole
- where: internal/spec/validate.go:145 (Spec.validateAction)
- scenario: Use `run: ["{{'/opt/tools'}}/build=debug"]` for a local executable named `build=debug`. Validation deletes the hole, leaving `/build=debug`, which still works. With the equally valid spelling `run: ["{{'/opt/tools/'}}build=debug"]`, validation instead sees `build=debug` and rejects the item as variables with no command. CEL would produce the same absolute path, which the Swift runner recognizes as the executable.
- evidence: read
- severity: low
- fix: internal/spec/node/argv.go
- size: function
- cause: command detection discards a leading hole that can supply the slash
- confidence: sure

## A window title can contain an invalid CEL hole and still build
- where: internal/spec/window.go:67 (parseWindow)
- scenario: Set `window: {url: "http://localhost:4747/", title: "Dashboard {{missing.name}}"}` and open it from a menu item. The parser accepts the title as a string, the backend emits it verbatim, and WebWindow displays the braces and name. The expression contract says a hole outside a watch is CEL, so an unknown name should fail the build.
- evidence: read
- severity: low
- fix: internal/backend/swiftappkit/window.go, docs/schema.md
- size: function
- cause: window title bypasses expression validation
- confidence: sure

## Files read

internal/spec/icons.go
internal/spec/spec.go
internal/spec/types.go
internal/spec/validate.go
internal/spec/window.go

<!-- done: 3 findings, files read: 5 -->
