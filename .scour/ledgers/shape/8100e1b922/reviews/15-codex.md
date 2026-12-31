## Shape inference succeeds with declarations that perch build rejects
- where: internal/shape/infer.go:160 (settle)
- scenario: A watch's JSON sample is `{"build-id":"abc","status":"ready"}`. Inference quotes `build-id` and exits successfully, but pasting the emitted shape into the watch fails the spec's identifier validation. Quoting preserves the key in YAML, but cannot make it a legal shape field. The sample command should either produce a usable declaration or report the unsupported key itself.
- evidence: read
- severity: medium
- fix: internal/spec/watch/validate.go
- size: function
- cause: inferred field names are checked for YAML syntax only
- confidence: sure

## Inference silently rounds unsigned 64-bit identifiers
- where: internal/shape/infer.go:288 (parse)
- scenario: A JSON API exposes an unsigned 64-bit ID as a number, for example `{"id":18446744073709551615}`. The token overflows `Int64()`, so inference declares `id: double` without checking representability. The generated field decodes it as a Swift Double, which rounds this ID to 18446744073709551616. A shape inferred from the ID should preserve it or report that the exact value cannot be represented.
- evidence: read
- severity: medium
- size: function
- cause: integer overflow falls through to unchecked double inference
- confidence: sure

## Repeated JSON keys can create fields that the watch never decoded
- where: internal/shape/infer.go:322 (parseObject)
- scenario: A script that concatenates JSON properties emits `{"job":{"id":"j1"},"job":{"name":"test"}}`. Inference declares both `job.id` and `job.name`, so an expression interpolating both passes the build. The generated decoder decodes a single object for the `job` key, and at least one of the inferred fields silently defaults to an empty string. Inference should reject ambiguous duplicate keys or describe the occurrence the runtime decodes.
- evidence: read
- severity: low
- size: function
- cause: duplicate key occurrences are merged as independent observations
- confidence: sure

## Files read

internal/shape/infer.go

<!-- done: 3 findings, files read: 1 -->
