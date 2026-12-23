## Unquoted YAML booleans are accepted as state condition strings
- where: internal/spec/template/state.go:41 (ParseStates)
- scenario: Write `state: [{ready: true}, {waiting: null}]` in a spec or template. The parser takes the boolean node's text and CEL lowers it as a constant, so the build succeeds and waiting is unreachable. The schema requires a string condition, for which the author can write `"true"` explicitly.
- evidence: read
- severity: low
- size: line
- cause: condition parsing checks the node kind without checking its scalar type
- confidence: sure

## Template fragment names accept bare booleans that outlet declarations reject
- where: internal/spec/template/outlets.go:31 (parseMenuFragments), internal/spec/template/outlets.go:69 (parseStatusFragments)
- scenario: A template with a fragment keyed by bare `false:` builds and sends its entries to the fallback location. The corresponding `outlet: false` is rejected as a boolean, so a typo in the fragment silently changes placement. A string outlet name should be validated on both sides, with `"false"` available when intended.
- evidence: read
- severity: low
- size: function
- cause: fragment parsers take raw mapping key text while outlet markers use node.String
- confidence: sure

## A template path backed by a named pipe can hang a build
- where: internal/spec/template/source.go:55 (repoTemplates.Template)
- scenario: A developer experimenting with a locally generated template points `menubar/templates/worker.yaml` at a named pipe inside the project. Discovery lists worker and a spec using it blocks in os.ReadFile until a writer opens the pipe and closes its end. The template source should reject the nonregular file and report its path.
- evidence: read
- severity: low
- size: function
- cause: source discovery distinguishes directories from everything else and reads special files as ordinary files
- confidence: sure

## Binary YAML parameters render their encoded spelling as the label
- where: internal/spec/template/params.go:32 (bindParams), internal/spec/template/params.go:65 (bindParams)
- scenario: Give the shipped service template `noun: !!binary V29ya2Vy`. The label becomes V29ya2Vy, even though the YAML scalar decodes to Worker and the parameter schema only accepts strings, numbers and booleans. The parser should reject that unsupported tag instead of silently producing an encoded label. Unlike timestamps, binary tags have encoded content whose decoded value differs from its written text.
- evidence: read
- severity: low
- size: function
- cause: binding accepts every scalar tag and copies the raw node value
- confidence: sure

## Files read

internal/spec/template/outlets.go
internal/spec/template/params.go
internal/spec/template/shipped/shipped.go
internal/spec/template/source.go
internal/spec/template/state.go
internal/spec/template/use.go

<!-- done: 4 findings, files read: 6 -->
