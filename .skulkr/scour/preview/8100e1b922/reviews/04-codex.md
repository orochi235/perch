## Cache pruning can delete a preview another job is about to run
- where: internal/preview/preview.go:433 (Renderer.prune)
- scenario: A site rebuild starts a job that reuses a 31-day-old preview and another that compiles a new preview. The compiler job reads the old entry's mtime, the reuse job refreshes it and returns its path, then the compiler job removes that path before the reuse job starts the executable. The site build fails with a missing executable even though the preview was just reused.
- evidence: read
- severity: medium
- fix: none
- size: design
- cause: cache lookup and executable startup race with eviction based on a stale mtime
- confidence: sure

## An open action loses its kind when its target resolves to empty
- where: internal/preview/preview.go:72 (Action)
- scenario: A visible menu item has open set to "{{target.out}}" and the sampled command returns no stdout. Swift serializes an open action with an empty string. The Go frame cannot distinguish that action from a missing open key, and the site caption falls through to "runs " instead of describing an open action.
- evidence: read
- severity: low
- fix: internal/site/figure/figure.go
- size: design
- cause: empty string doubles as the absent-action sentinel
- confidence: sure

## A YAML merge works inside sample output but fails inside a sample mapping
- where: internal/preview/yaml.go:42 (value.fields)
- scenario: A state fence for two run watches has `first: &failed {code: 1, err: offline}` followed by `second: {<<: *failed, code: 2}`. The alias is resolved, but the preview reports that a run watch does not bind "<<". The merged sample should have exit code 2 and stderr "offline", following the same merge and override rules already used inside structured out values.
- evidence: read
- severity: low
- fix: internal/spec/node/strict.go
- size: function
- cause: sample field iteration treats the YAML merge directive as a literal key
- confidence: sure

## Files read

internal/preview/preview.go
internal/preview/yaml.go

<!-- done: 3 findings, files read: 2 -->
