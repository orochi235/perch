## An unquoted Boolean is accepted as a state condition
- where: internal/spec/template/state.go:41 (ParseStates)
- scenario: Write `state: [{ready: true}, {waiting: null}]` in an otherwise valid spec or template. The state parser passes the raw text of the YAML Boolean to CEL, which accepts it and emits a state that always wins. The schema requires a string condition, so this should fail at build time until the author quotes the CEL expression.
- evidence: read
- severity: low
- fix: none outside the cited file
- size: line
- cause: scalar kind checked without validating its type
- confidence: sure

## Reading a template from a named pipe can hang the build
- where: internal/spec/template/source.go:55 (repoTemplates.Template)
- scenario: In a local checkout, point `menubar/templates/health.yaml` at a project-local named pipe used by a generator, then reference `health` when the generator is stopped. The containment check succeeds, and the build blocks opening the pipe with no writer. Template lookup should reject nonregular targets before reading them.
- evidence: read
- severity: low
- fix: none outside the cited file
- size: function
- cause: source enumeration distinguishes only directories from other file types
- confidence: sure

## Reusing a template can assign the same shortcut to two different actions
- where: internal/spec/template/outlets.go:124 (group)
- scenario: A local template declares a default menu row with `key: cmd+r` and `run: [refresh, "${target}"]`. Instantiate it for two targets with both rows in the same outlet. Both rows pass the shortcut check when their fragments are parsed and then receive the same AppKit key equivalent in the same menu. The keyboard chord can select only one target. Detect the conflicting shortcuts after placement, where both rows are visible together.
- evidence: read
- severity: medium
- fix: internal/spec/validate.go
- size: function
- cause: shortcut validation runs before repeated uses are assembled
- confidence: likely

## Files read

internal/spec/template/outlets.go
internal/spec/template/params.go
internal/spec/template/shipped/shipped.go
internal/spec/template/source.go
internal/spec/template/state.go
internal/spec/template/use.go

<!-- done: 3 findings, files read: 6 -->
