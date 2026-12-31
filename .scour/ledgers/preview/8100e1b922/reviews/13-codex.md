## A preview says it sends a POST that the app rejects for duplicate keys
- where: internal/preview/preview.go:67 (Post)
- scenario: Use the documented templated POST body keys, for example `body: {"{{watch.out}}": 1, fixed: 2}` with a sample whose `out` is `fixed`. The preview tooltip says it posts the body to the URL, but the app alerts and sends nothing. The emitted action contains the resolved key groups that Actions.swift checks, but Preview.swift discards them and Post can only represent a URL and body.
- evidence: read
- severity: medium
- fix: internal/backend/swiftappkit/runtime/Preview.swift, internal/backend/swiftappkit/runtime/Actions.swift, internal/site/figure/figure.go
- size: design
- cause: preview POST payload omits the runtime rejection outcome
- confidence: sure

## A concurrent cache prune can delete an entry after another renderer refreshed it
- where: internal/preview/preview.go:550 (Renderer.prune)
- scenario: On a site rebuild after a month away, preview A's prune reads an old entry for preview B. B's renderer touches the entry and gets a hit before A removes it using the old modification time. B then recompiles if it has yet to start the executable, or leaves a hole in the cache for the next build if it already started. The cache is supposed to retain previews it just used, and the site runs preview jobs concurrently.
- evidence: read
- severity: low
- size: design
- cause: age check and deletion race with cache refresh
- confidence: sure

## Render accepts frames that do not correspond to the requested states
- where: internal/preview/preview.go:430 (run)
- scenario: cache_test.go's fake compiler emits a preview that always prints a frame named fresh, including when Render requests only state x. Render reports success with that unrelated frame. The same path accepts an empty array for a nonempty request, so a cached executable producing valid but mismatched JSON can silently omit the requested preview tabs. Render promises one frame per input state in input order.
- evidence: read
- severity: low
- size: function
- cause: stdout is checked for JSON syntax and shape but never matched to the request
- confidence: sure

## A run sample can display an exit code that the watcher cannot return
- where: internal/preview/preview.go:288 (parseSample)
- scenario: A docs author writes `worker: {code: 256}` to illustrate a command that exits with 256, with menu text showing `worker.code`. The preview renders 256 as a failure. The watcher's wait status yields an eight-bit exit code, so the command's actual result is code 0 and success. The only negative code the watcher supplies is -1. Reject impossible codes at the state fence so a preview cannot illustrate them as poll results.
- evidence: read
- severity: low
- size: line
- cause: run samples accept unrestricted integers as exit codes
- confidence: sure

## Files read

internal/preview/preview.go
internal/preview/yaml.go

<!-- done: 4 findings, files read: 2 -->
