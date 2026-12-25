## Mixed sample roots report a synthetic type instead of the incompatible sample
- where: internal/shape/infer.go:90 (inferType)
- scenario: Run `perch shape --sample healthy.json --sample failing.json` with `{"jobs":[]}` in the first file and `null` or `[]` in the second. The merge produces `any` and the command says it printed an `any`, even though the samples printed an object and a null or list. Check each root before merging so the error can point to the incompatible sample and describe what it actually contained.
- evidence: read
- severity: low
- fix: cmd/perch/main.go if the diagnostic names the source file
- size: function
- cause: root validation after type unification
- confidence: sure

## Numeric widening can change nanosecond timestamps from an integer sample
- where: internal/shape/infer.go:247 (unify)
- scenario: Merge JSON samples from a watch whose healthy response includes integer epoch nanoseconds such as `{"timestamp":1760000000000000001}` and whose fallback response uses `{"timestamp":0.0}`. The inferred `double` makes the generated Swift decoder round the healthy timestamp, so a menu or action that uses it as a record identifier gets a different value. Inference should preserve the observed integer on the emitted decode path, for example by widening to `any` when the observed integers cannot be represented exactly as doubles. The runtime's `JSONValue` decoder tries `Int` before `Double`.
- evidence: read
- severity: low
- fix:
- size: design
- cause: numeric widening ignores observed integer precision
- confidence: sure

## An oversized key aborts inference even when the merged shape would omit it
- where: internal/shape/infer.go:192 (parseObject)
- scenario: Merge a webhook response with a `details` object keyed by callback URLs, including a signed URL longer than 1024 characters, and an error response with `"details":null`. The inferred result would be `details: any` and would never emit the URL as a YAML key. The early key check instead aborts the command, so the author cannot infer the remaining fields from both samples. Apply the rendering limit to keys that survive the merge.
- evidence: read
- severity: low
- fix:
- size: function
- cause: YAML rendering limit applied to intermediate observations
- confidence: sure

## Files read

internal/shape/infer.go

<!-- done: 3 findings, files read: 1 -->
