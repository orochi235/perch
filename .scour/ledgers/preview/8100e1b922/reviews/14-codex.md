## Cache pruning can delete an entry another preview just used
- where: internal/preview/preview.go:550 (Renderer.prune)
- scenario: The first docs build after a month starts two preview jobs. One job's prune reads the other job's old cache entry, and the other job then touches the entry on a cache hit. The pruner unlinks it using the earlier modification time, so the other job either recompiles or loses the warm entry for the next build. A hit should keep the entry for another 30 days.
- evidence: read
- severity: low
- fix:
- size: design
- cause: cache eviction checks age and unlinks without coordinating with cache hits
- confidence: sure

## Preview says a POST will be sent when its expanded body has duplicate keys
- where: internal/preview/preview.go:66 (Post)
- scenario: A menu action has a POST body with keys `name` and `"{{target.out}}"`. In a state where `target.out` is `name`, the compiler emits the resolved keys alongside the body, and the app uses them to reject the POST and show an alert. Preview.swift drops the keys, the Go frame has no way to carry the rejection, and the docs row's tooltip says it posts the body to the URL. The preview should show that activating the row raises an error before sending.
- evidence: read
- severity: low
- fix: internal/backend/swiftappkit/runtime/Preview.swift, internal/backend/swiftappkit/runtime/Actions.swift, internal/site/figure/figure.go
- size: design
- cause: preview action encoding discards the duplicate-key check's inputs
- confidence: sure

## Files read

internal/preview/preview.go
internal/preview/yaml.go

<!-- done: 2 findings, files read: 2 -->
