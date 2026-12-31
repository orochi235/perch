## Shape inference refuses top-level JSON lists that watches can decode
- where: internal/shape/infer.go:93 (inferType)
- scenario: Sample a command that prints `[{"name":"web"},{"name":"db"}]` → `perch shape` fails with “a shape describes an object,” even though the same watch works with `shape: [{name: string}]` and can iterate its data with `each: w.data`. Inference should produce the supported list declaration.
- evidence: read
- severity: medium
- fix: cmd/perch/main.go, internal/shape/block_test.go
- size: design
- cause: object-only root validation and rendering
- confidence: sure

## Shape inference accepts a sample whose encoding makes HTTP watch data empty
- where: internal/shape/infer.go:131 (parseDocument)
- scenario: Save an HTTP response containing a Latin-1 name such as `{"name":"café"}`, with byte E9 for the é, and pass it to `perch shape --sample` → Go's JSON decoder substitutes U+FFFD and inference emits `name: string`. Polling the same endpoint with a 200 response gives an empty output string because Runtime.swift requires UTF-8, so the generated watch falls back to its zero value and the name is blank. Inference should diagnose the sample's invalid UTF-8.
- evidence: read
- severity: low
- fix: internal/shape/block_test.go
- size: line
- cause: JSON decoder silently replaces malformed UTF-8
- confidence: sure

## Files read
internal/shape/infer.go
<!-- done: 2 findings, files read: 1 -->
