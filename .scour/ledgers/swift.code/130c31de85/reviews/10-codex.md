## Failed watches with a declared shape expose default data where the schema promises null
- where: internal/backend/swiftappkit/swift/shapes.go:329 (DataTypeAndZero)
- scenario: A command watch with `json: true` and `shape: {jobs: [{id: string}]}` exits nonzero. The generated result starts with a concrete data object whose jobs list is empty, so a badge using `fleet.data.jobs.size()` shows 0 after the failure. The watch reference says failed watches leave data null. The typed defaults are deliberate and exercised by the decode tests, so the reference needs to describe what shaped watches expose on failure.
- evidence: read
- severity: low
- fix: docs/schema.md
- size: line
- cause: watch failure documentation describes the untyped default for shaped watches too
- confidence: sure

## Files read

internal/backend/swiftappkit/swift/code.go
internal/backend/swiftappkit/swift/literal.go
internal/backend/swiftappkit/swift/shapes.go

<!-- done: 1 findings, files read: 3 -->
