## Duplicate JSON members infer fields the app can never read
- where: internal/shape/infer.go:325 (parseObject)
- scenario: A command that combines default and current settings emits `{"config":{"debug":false},"config":{"port":8080}}`. Inference declares both `config.debug` and `config.port`. The emitted Swift decodes one `config` through a keyed JSONDecoder container, so whichever occurrence the decoder retains, one declared field comes from the generated zero-value fallback. Both field references build, and `has()` is true for both. Rejecting the ambiguous sample or matching the runtime's duplicate-member selection would avoid declaring a field the app cannot read.
- evidence: read
- severity: low
- fix: internal/shape/block_test.go
- size: function
- cause: duplicate members merged as independent observations
- confidence: sure

## Malformed input in a multi-sample inference loses its sample number
- where: internal/shape/infer.go:106 (inferType)
- scenario: With `perch shape --sample healthy.json --sample failing.json`, a truncated second file ending inside an array can yield only `EOF`. The same message would appear if the first file were truncated. Report the failing sample's position, as this function already does when sample roots disagree, so the caller can identify which input to correct.
- evidence: read
- severity: low
- fix:
- size: line
- cause: parse error returned without sample context
- confidence: sure

## Files read

internal/shape/infer.go

<!-- done: 2 findings, files read: 1 -->
