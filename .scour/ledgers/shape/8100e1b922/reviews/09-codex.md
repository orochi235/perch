## Shape inference refuses top-level lists and scalars that watches can decode
- where: internal/shape/infer.go:91 (inferType)
- scenario: Run `perch shape --sample repos.json` on a JSON API response such as `[{"name":"perch"}]`. Inference errors that a shape describes an object. The schema allows a list at the root, the spec parser accepts `shape: [{name: string}]`, and the generated decoder can decode that array directly into the watch's `.data` for an `each: repos.data` menu. The command should produce the usable declaration for that same sample. Boolean and numeric root responses hit the same guard.
- evidence: read
- severity: medium
- fix: cmd/perch/main.go, internal/shape/infer_test.go, internal/shape/block_test.go, internal/shape/roundtrip_test.go
- size: design
- cause: object-only root check and renderer
- confidence: sure

## Files read

internal/shape/infer.go

<!-- done: 1 findings, files read: 1 -->
