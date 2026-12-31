## The editor accepts a zoom range with no room to zoom
- where: internal/schema/schema.go:218 (JSON)
- scenario: `window.zoom: {min: 1, max: 1, step: 0.1}` passes the editor's independent bounds, but Window.validate refuses equal endpoints. The editor can express this as a single forbidden pair because 1 is the only possible equality.
- evidence: read
- severity: low
- fix: docs/schema.md
- size: line
- cause: missing equal-endpoint exclusion
- confidence: sure

## The editor accepts an app hotkey that takes a shortcut from its own window
- where: internal/schema/schema.go:85 (JSON)
- scenario: Add `hotkey: cmd+w` to an app with a valid window. The schema validates the chord and the window independently, while Window.checkHotkey refuses it because it takes Close. The same check can be expressed at the root for the documented chords, including the zoom-only chords when zoom is present.
- evidence: read
- severity: medium
- fix:
- size: design
- cause: missing app and window shortcut constraint
- confidence: sure

## The editor accepts a URL with a malformed escape in its path
- where: internal/schema/schema.go:232 (JSON)
- scenario: Set a window URL or HTTP watch to `http://localhost:4747/progress/100%`. The pattern matches through the slash before the path and stops. The build's CheckHTTPURL parses the entire URL and refuses the trailing percent sign. The editor should flag the escape and allow `100%25`.
- evidence: read
- severity: low
- fix:
- size: function
- cause: URL pattern stops at the authority
- confidence: sure

## The editor accepts an out-of-range POST port as soon as it contains a hole
- where: internal/schema/schema.go:43 (JSON, holeAuthority)
- scenario: With an integer `worker.pid`, `post: {url: "http://localhost:65536{{worker.pid}}/reload"}` passes the editor's digit-plus-hole branch. CheckHTTPURLHoles strips the varying positions from its two probes and then refuses the written digits 65536. The editor can detect this impossible written port while allowing a valid fixed prefix.
- evidence: read
- severity: low
- fix:
- size: function
- cause: templated port bypasses numeric bounds
- confidence: sure

## A later argument can hide an empty command from the editor
- where: internal/schema/schema.go:230 (JSON, argv)
- scenario: `run: [LANG=C, "", status]` passes the first-element check and satisfies contains with `status`. CheckArgv stops at the first non-assignment, the empty second element, and refuses it as the missing command. The editor should require the first non-assignment to be nonblank, while allowing an empty argument after a real command.
- evidence: read
- severity: medium
- fix:
- size: design
- cause: command existence checked without its position
- confidence: sure

## The editor mistakes braces in a CEL comment for interpolation in a badge expression
- where: internal/schema/schema.go:313 (JSON, badges)
- scenario: Use a declared list shaped as `[{text: string}]` and write `badges: "w.data.badges // No {{ }} needed here"`. The schema's negative pattern treats the braces in the comment as interpolation and rejects the item. ParseBadges accepts the CEL expression and badgesFromExpr lowers the list as usual.
- evidence: read
- severity: low
- fix:
- size: function
- cause: badge expression pattern skips strings but not comments
- confidence: sure

## The editor allows an action on a literal header with a trailing comment
- where: internal/schema/schema.go:346 (JSON, always)
- scenario: `{text: Reload, header: "true // section heading", run: [reload]}` passes the schema because its literal-true pattern ends at whitespace or a closing parenthesis. The build parses the commented expression as a true literal and refuses the unreachable action in checkLook. A genuine conditional header should still be allowed beside an action.
- evidence: read
- severity: low
- fix:
- size: line
- cause: literal header pattern omits comments
- confidence: sure

## Files read

internal/schema/schema.go

<!-- done: 7 findings, files read: 1 -->
