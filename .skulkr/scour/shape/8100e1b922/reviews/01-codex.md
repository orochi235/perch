## An empty sample list erases the element shape learned from populated samples
- where: internal/shape/infer.go:184 (parseArray)
- scenario: Run `perch shape` with an idle sample `{"jobs":[]}` and a busy sample `{"jobs":[{"id":"j1"}]}`. The merged declaration is `jobs: [any]` in either order. The generated Swift decodes each row as JSONValue, so CEL accepts a misspelling such as `it.di` and it renders blank. The empty sample supplies no conflicting element, so the merge should retain `jobs: [{id: string}]` and the build should reject the misspelling. A list observed only as empty can still render as `[any]`.
- evidence: read
- severity: medium
- fix: internal/shape/infer.go
- size: design
- cause: no observations and conflicting observations share the same element type
- confidence: sure

## Inference accepts trailing characters that are illegal JSON whitespace
- where: internal/shape/infer.go:113 (parseDocument)
- scenario: Pass a sample containing `{"count":2}` followed by a form feed (for example, a command appends a page separator to its report). Inference emits `count: int` because bytes.TrimSpace removes the form feed. JSON permits only space, tab, CR and LF outside tokens. The Swift JSON decoder used for the watch rejects this output, so the inferred field cannot supply the displayed count. Shape inference should reject the same malformed sample.
- evidence: read
- severity: low
- fix: internal/shape/infer.go
- size: line
- cause: Unicode whitespace trimming at a JSON document boundary
- confidence: sure

## Merging a list of sparse objects repeatedly copies the accumulated fields
- where: internal/shape/infer.go:226 (unifyObjects)
- scenario: A sample contains a large list of sparse records, with each record introducing a different field, such as a metrics export with one named metric per object. Each element causes inference to copy the entire union and rebuild its field index. A 10,000-element list with one new key per element reindexes about 50 million prior fields, with the same quadratic growth in temporary allocation. Inference should accumulate the fields and their index across merges so processing scales with the observations.
- evidence: read
- severity: low
- fix: internal/shape/infer.go
- size: design
- cause: rebuilding the field slice and index for every merge
- confidence: sure

## Files read

internal/shape/infer.go

<!-- done: 3 findings, files read: 1 -->
