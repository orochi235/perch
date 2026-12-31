## Late shape errors omit the sample that supplied the offending key
- where: internal/shape/infer.go:131 (inferType)
- scenario: Merge healthy and failing API captures with `perch shape --sample`, where one capture includes a map keyed by long request URLs. A URL whose quoted key exceeds the YAML key limit makes inference fail after merging. The error gives only the first 32 bytes of the key, which many URLs on the same service share, and omits the sample number. The caller should be able to locate the offending sample as they can for a JSON parse error or a root type mismatch.
- evidence: read
- severity: low
- fix: internal/shape/block_test.go
- size: design
- cause: merged fields discard sample provenance before validation
- confidence: sure

## Files read

internal/shape/infer.go

<!-- done: 1 findings, files read: 1 -->
