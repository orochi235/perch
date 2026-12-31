## A parameter in a POST body key is sent as a literal placeholder
- where: internal/spec/template/params.go:105 (substitute)
- scenario: A template declares `key: project` in `params:` and uses `body: {"${key}": "perch"}` in a menu item's `post:` action → activating the item sends `{"${key}":"perch"}` where the template substitution rule calls for `{"project":"perch"}`. An undeclared parameter in the same position also passes the build. The mapping walk only visits values, and the POST parser serializes the key as written before Swift lowers any CEL holes.
- evidence: read
- severity: medium
- fix:
- size: function
- cause: data keys are skipped with structural keys
- confidence: sure

## A directory named like a local template is passed to the file reader
- where: internal/spec/template/source.go:52 (repoTemplates.Template)
- scenario: A project has `menubar/templates/health.yaml/` as a directory and writes `use: {probe: {health: {}}}` → lookup calls `os.ReadFile` on the directory and returns a filesystem read error. Classification already identified it as a directory and `Names()` excludes it. Lookup should also treat it as an absent template, allowing the standard diagnostic to list the usable names.
- evidence: read
- severity: low
- fix:
- size: line
- cause: lookup ignores the directory classification
- confidence: sure

## Files read

internal/spec/template/outlets.go
internal/spec/template/params.go
internal/spec/template/shipped/shipped.go
internal/spec/template/source.go
internal/spec/template/state.go
internal/spec/template/use.go

<!-- done: 2 findings, files read: 6 -->
