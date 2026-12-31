## Merging a growing set of object fields repeatedly copies the entire union
- where: internal/shape/infer.go:255 (unifyObjects)
- scenario: Run `perch shape --sample inventory.json` on a JSON array of singleton maps keyed by distinct inventory identifiers, such as `{"items":[{"host001":true},{"host002":true},...]}`. For 20,000 identifiers, parsing feeds 20,000 small updates into the same element shape, but each update rebuilds the entire accumulated field slice and index. This copies roughly 200 million field entries and inserts roughly as many map entries for a sample of only a few hundred kilobytes. Inference should accumulate the union without rebuilding its existing fields on each observation.
- evidence: read
- severity: medium
- fix: internal/shape/infer.go
- size: design
- cause: whole-object rebuild on each merge
- confidence: sure

## Mixed root types hide which sample has the wrong root
- where: internal/shape/infer.go:87 (inferType)
- scenario: Pass an object sample and a failing sample containing a top-level array to the documented repeated `--sample` flags. The error says the command printed an `any`, which neither sample did. Validate each root before merging so the diagnostic identifies the non-object sample and its actual type.
- evidence: read
- severity: low
- fix: internal/shape/infer.go
- size: function
- cause: root validation after widening
- confidence: sure

## The YAML simple-key limit is measured in bytes instead of characters
- where: internal/shape/infer.go:193 (parseObject)
- scenario: A sampled JSON object has a 400-character Chinese text key, for example a localization catalog keyed by source text. Its quoted YAML spelling is 402 characters but over 1,200 bytes. Inference rejects it with a 1,024-character-limit error instead of emitting it for perch build to diagnose as an unsupported field name, as it does for other names outside the identifier grammar.
- evidence: read
- severity: low
- fix: internal/shape/infer.go
- size: line
- cause: byte length used for a character limit
- confidence: sure

## Files read

internal/shape/infer.go
<!-- done: 3 findings, files read: 1 -->
