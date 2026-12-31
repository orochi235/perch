## An interpolated program name is rejected as an empty command
- where: internal/spec/validate.go:145 (validateAction)
- scenario: A menu item uses `run: ["{{config.data.program}}", "--version"]` with a declared string field populated by a JSON watch. Build rejects the first argument as empty because CheckArgv removes its hole before checking for a command. The action lowerer can emit the program name as one argv element, just as it emits interpolated arguments.
- evidence: read
- severity: medium
- fix: internal/spec/node/argv.go
- size: function
- cause: validation treats a hole as a guaranteed empty string
- confidence: sure

## An interpolated quit choice can impersonate Cancel
- where: internal/spec/validate.go:243 (validateQuit)
- scenario: Set a quit choice's text to `{{config.data.label}}`. When the watch supplies `Cancel`, the prompt contains two Cancel buttons, and clicking the configured one proceeds with quitting. If the watch supplies an empty string, the choice has a blank label. The documented restrictions on button labels apply to the choices users see.
- evidence: read
- severity: medium
- fix: internal/backend/swiftappkit/runtime/Actions.swift
- size: function
- cause: label validation checks the template source only
- confidence: sure

## A window accepts CEL holes and emits their source as literal text
- where: internal/spec/window.go:63 (parseWindow)
- scenario: Set `title: "Dashboard — {{config.data.environment}}"` and `url: "https://example.com/dashboard?team={{config.data.team}}"`. The schema reference says holes outside watches are build-time CEL, but the window emitter passes both strings directly into WebWindow. The window title shows braces and the request carries the placeholder instead of the team. Misspelled fields inside these holes also pass the build. The build should either lower these holes or refuse them for fields that must be static.
- evidence: read
- severity: medium
- fix: internal/backend/swiftappkit/window.go, docs/schema.md, internal/schema/schema.go
- size: design
- cause: static window fields accept interpolation syntax
- confidence: sure

## A global menu hotkey can collide with a menu item's shortcut
- where: internal/spec/validate.go:94 (validate)
- scenario: Set `app.hotkey: cmd+r` and give a Refresh menu action `key: cmd+r`. The file builds because shared-key validation compares only items and the global hotkey check compares only window commands. The system-wide Carbon registration takes the keystroke for the menu opener, so the Refresh item cannot reliably receive its documented shortcut while the menu is open.
- evidence: read
- severity: medium
- fix: docs/schema.md
- size: function
- cause: global shortcut omitted from menu collision validation
- confidence: likely

## A POST URL cannot interpolate an entire bracketed IPv6 address
- where: internal/spec/validate.go:152 (validateAction)
- scenario: Use `post: {url: "http://[{{config.data.address}}]:8080/reload"}` with a declared string field containing `::1`. The editor schema accepts the bracketed host hole, and the lowered URL would be `http://[::1]:8080/reload`. On Go 1.27.4, the build validator tries `[1]` and then the raw bracketed hole, and Go's URL parser rejects both as invalid IPv6 before the action can be lowered.
- evidence: read
- severity: low
- fix: internal/spec/node/url.go
- size: function
- cause: numeric placeholder is invalid as a complete IPv6 literal
- confidence: sure

## Files read

internal/spec/icons.go
internal/spec/spec.go
internal/spec/types.go
internal/spec/validate.go
internal/spec/window.go

<!-- done: 5 findings, files read: 5 -->
