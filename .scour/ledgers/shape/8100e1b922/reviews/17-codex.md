## An overlong key loses its sample location during shape inference
- where: internal/shape/infer.go:176 (settle)
- scenario: Run `perch shape` with several `--sample` files, one with a nested object keyed by a URL longer than 1024 characters. Once that field survives the merge, inference reports a clipped key prefix with neither the sample number nor the enclosing field path. For samples containing many URLs with the same prefix, the diagnostic should identify the offending sample and location.
- evidence: read
- severity: low
- fix:
- size: design
- cause: merged observations retain no source location
- confidence: sure

## Files read

internal/shape/infer.go

<!-- done: 1 findings, files read: 1 -->
