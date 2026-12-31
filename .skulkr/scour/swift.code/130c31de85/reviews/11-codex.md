## Failed JSON watches expose typed zero values as successful-looking data
- where: internal/backend/swiftappkit/swift/shapes.go:329 (Names.DataTypeAndZero)
- scenario: A deployment-count watch declares `shape: {pending: int}` and exits nonzero during an outage. A menu label `Pending: {{deploy.data.pending}}` shows `Pending: 0`, the same display as a successful response of `{"pending":0}`. The schema says a failed watch leaves `.data` null.
- evidence: read
- severity: medium
- fix: internal/backend/swiftappkit/render/results.go, internal/celswift/env.go, internal/celswift/lower.go
- size: design
- cause: Shaped results use the same concrete zero value for missing data and valid data.
- confidence: sure

## Files read

internal/backend/swiftappkit/swift/code.go
internal/backend/swiftappkit/swift/literal.go
internal/backend/swiftappkit/swift/shapes.go

<!-- done: 1 findings, files read: 3 -->
