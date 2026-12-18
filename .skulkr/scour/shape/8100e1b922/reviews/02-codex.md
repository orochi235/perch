## Empty arrays erase element types found in other samples
- where: internal/shape/infer.go:196 (parseArray)
- scenario: Run `perch shape --sample idle.json --sample busy.json` with `{"jobs":[]}` and `{"jobs":[{"id":"j1"}]}`. The result is `jobs: [any]` in either order, so `it.id` in a jobs loop loses declared-field checking and a typo can show a blank row. The idle sample supplies no element evidence, so the merged declaration should retain `jobs: [{id: string}]`.
- evidence: read
- severity: medium
- fix: internal/shape/infer_test.go
- size: function
- cause: empty element evidence becomes a conflicting type before merging
- confidence: sure

## Shape accepts trailing bytes that are illegal JSON whitespace
- where: internal/shape/infer.go:113 (parseDocument)
- scenario: A `--sample` file containing `{"jobs":[]}` followed by a nonbreaking space outside the object produces a shape. The sample is invalid JSON and should be rejected. The token reader stops at the closing brace, then `bytes.TrimSpace` removes the nonbreaking space even though JSON permits only space, tab, carriage return, and line feed as whitespace.
- evidence: read
- severity: low
- fix: internal/shape/infer_test.go
- size: line
- cause: Unicode whitespace trimming at the JSON boundary
- confidence: sure

## Merging arrays of sparse objects rebuilds the growing field union for every row
- where: internal/shape/infer.go:226 (unifyObjects)
- scenario: Infer a shape from a metrics export with an array of thousands of one-key objects such as `{"metrics":[{"host_0001":12},{"host_0002":9},...]}`. Every row rebuilds the index and copies all accumulated fields before adding its own. A compact export with 10,000 distinct keys incurs roughly 50 million accumulated field copies plus repeated map construction, so a one-off shape command can stall on a modest sample. The merge should index the growing union once and retain first-seen field order.
- evidence: read
- severity: low
- fix: internal/shape/infer_test.go
- size: design
- cause: repeated copying and reindexing of the field union
- confidence: sure

## Files read

internal/shape/infer.go

<!-- done: 3 findings, files read: 1 -->
