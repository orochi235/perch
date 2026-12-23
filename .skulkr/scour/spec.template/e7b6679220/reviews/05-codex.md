## Template lookup tries to read a directory as YAML
- where: internal/spec/template/source.go:49 (repoTemplates.Template)
- scenario: A repository has a directory at menubar/templates/health.yaml, or an in-repo symlink to such a directory. A use of health fails with a filesystem read error, while Names omits health and the same directory does not count as a template for shipped-name checks. Lookup should treat it as an absent template.
- evidence: read
- severity: low
- fix: internal/spec/template/source.go
- size: line
- cause: lookup ignores the directory flag collected during discovery
- confidence: sure

## A named pipe in the template directory can hang a build
- where: internal/spec/template/source.go:55 (repoTemplates.Template)
- scenario: A generated-template workflow leaves an in-repo FIFO at menubar/templates/health.yaml after its producer stops. Building a use of health blocks in os.ReadFile waiting for a writer. Template lookup should fail immediately when the source is not a regular file.
- evidence: read
- severity: low
- fix: internal/spec/template/source.go
- size: function
- cause: discovery checks directory status without requiring a regular file
- confidence: sure

## State conditions accept unquoted booleans that the schema rejects
- where: internal/spec/template/state.go:41 (ParseStates)
- scenario: A file or template uses state: [{disabled: false}, {running: null}]. The editor schema rejects false because a state condition must be a string, but ParseStates forwards the boolean node's text and emitStateList lowers it to a Swift false condition, accepting a state that can never be selected. Quoting "false" should be required to request a literal CEL condition.
- evidence: read
- severity: low
- fix: internal/spec/template/state.go
- size: function
- cause: condition scalar kind checked without its YAML type
- confidence: sure

## Files read

internal/spec/template/outlets.go
internal/spec/template/params.go
internal/spec/template/shipped/shipped.go
internal/spec/template/source.go
internal/spec/template/state.go
internal/spec/template/use.go

<!-- done: 3 findings, files read: 6 -->
