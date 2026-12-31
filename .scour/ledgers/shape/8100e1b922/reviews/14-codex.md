## An out-of-range integer silently becomes a rounded double
- where: internal/shape/infer.go:288 (parse)
- scenario: Run the documented `perch shape --from` on a Go helper that JSON-encodes an unsigned 64-bit file fingerprint from `hash/fnv.Sum64()`, for example `{"fingerprint":18446744073709551615}`. The signed `Int64` conversion fails and inference emits `fingerprint: double`. The generated Swift decoder then rounds the fingerprint to 18446744073709551616, so interpolating it or passing it to an action uses a different identifier. Inference should diagnose the unrepresentable integer instead of emitting a declaration that silently changes it.
- evidence: read
- severity: medium
- fix: internal/shape/infer_test.go
- size: function
- cause: signed integer overflow is treated as evidence of a double
- confidence: sure

## A malformed sample in a batch is reported without identifying the sample
- where: internal/shape/infer.go:105 (inferType)
- scenario: Run `perch shape --sample healthy.json --sample idle.json --sample failing.json` with valid first and second files and a third file truncated at `{"jobs":[`. Inference returns a bare `EOF`, which `runShape` forwards unchanged. The user must inspect or retry the inputs individually to locate the bad sample. Root-kind disagreement already identifies the sample by ordinal, which would identify this failure too.
- evidence: read
- severity: low
- fix: internal/shape/infer_test.go
- size: line
- cause: parse errors are returned without the sample ordinal
- confidence: sure

## Files read

internal/shape/infer.go

<!-- done: 2 findings, files read: 1 -->
