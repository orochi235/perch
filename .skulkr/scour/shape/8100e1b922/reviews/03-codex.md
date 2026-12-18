## An empty array erases element types observed in other samples
- where: internal/shape/infer.go:184 (parseArray)
- scenario: Run `perch shape --sample idle.json --sample busy.json` with `{"jobs":[]}` and `{"jobs":[{"id":"j1"}]}`. The result is `jobs: [any]` in either order. The empty array contributes no element observations, so the result should retain `jobs: [{id: string}]`. With the inferred list pasted into a watch, the CEL lowerer accepts a typo such as `it.di` in an `each:` row, and the generated app shows a blank value.
- evidence: read
- severity: medium
- size: function
- cause: empty lists use the same element type as observed dynamic values
- confidence: sure

## Shape inference accepts non-JSON whitespace after an otherwise valid object
- where: internal/shape/infer.go:114 (parseDocument)
- scenario: Pass `--sample` a file containing `{"jobs":[]}` followed by a nonbreaking space, for example after copying the payload from a rendered page. Inference succeeds because the remainder is trimmed as Unicode whitespace. JSON allows only space, tab, CR and LF outside the document, so the command should report trailing content.
- evidence: read
- severity: low
- size: line
- cause: Unicode whitespace trimming in the JSON tail check
- confidence: sure

## Inferring a list of sparse objects repeatedly copies every field seen so far
- where: internal/shape/infer.go:226 (unifyObjects)
- scenario: Use `--sample` on a metrics export such as `{"series":[{"host_1":1},{"host_2":1},...]}` with 20,000 distinct host keys. Each row rebuilds the name index and recopies all fields from the previous rows, for about 200 million field copies and map inserts on an input of a few hundred kilobytes. The field union should accumulate these keys without rebuilding the entire object for each observation.
- evidence: read
- severity: medium
- size: design
- cause: pairwise object merges rebuild the accumulated field index
- confidence: sure

## Files read

internal/shape/infer.go

<!-- done: 3 findings, files read: 1 -->
