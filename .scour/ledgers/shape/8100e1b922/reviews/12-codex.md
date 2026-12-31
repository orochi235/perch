## Decimal notation bypasses the precision guard for exact integer values
- where: internal/shape/infer.go:289 (parse)
- scenario: A producer using exact decimal serialization, such as a database NUMERIC timestamp serialized as a JSON number, emits `{"at":1760000000000000001.0}`. The decimal point makes Int64 reject the token even though its value is a signed 64-bit integer. Inference emits `at: double`, so the generated Double decoder rounds the timestamp to a different value. The same timestamp written without the decimal point keeps its digits. Inference should apply its integer-preservation rule to the exact value or report the loss if it cannot supply a preserving shape.
- evidence: read
- severity: medium
- fix:
- size: function
- cause: integer detection uses spelling instead of exact value
- confidence: sure

## Unsigned 64-bit identifiers silently round in the inferred shape
- where: internal/shape/infer.go:292 (parse)
- scenario: A command uses Go's JSON encoder to print a uint64 fingerprint of `18446744073709551615` in an `id` field. Inference emits `id: double`, and the Swift decoder reads it as 18446744073709551616. An action that interpolates the field can no longer pass back the identifier the command printed. The available numeric shape types cannot represent this integer exactly, so inference should diagnose it and let the author arrange for the producer to send an identifier string.
- evidence: read
- severity: medium
- fix:
- size: function
- cause: integer overflow silently selects a lossy numeric type
- confidence: sure

## Files read

internal/shape/infer.go

<!-- done: 2 findings, files read: 1 -->
