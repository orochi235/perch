## Pruning can remove a cached preview after another render refreshes it
- where: internal/preview/preview.go:549 (prune)
- scenario: The site dispatches preview jobs concurrently. One job reads the old modification time of an entry unused for over 30 days. Another job for that entry then refreshes its timestamp in hit. The first job still removes it using its earlier FileInfo. The second job can be forced to compile despite a cache hit, or the cache can lose the entry after it has just been used.
- evidence: read
- severity: low
- fix:
- size: design
- cause: timestamp check and removal race with cache hits
- confidence: sure

## A cache set to the current directory recompiles every preview
- where: internal/preview/preview.go:397 (Render)
- scenario: A caller sets Renderer.CacheDir to ".". Render publishes the compiled preview in the current directory and hit finds it on the next call. filepath.Join has removed "./", so run passes a bare hash to exec.Command, which looks on PATH instead of opening the cache file. With an ordinary PATH the hit falls back to swiftc every time.
- evidence: read
- severity: low
- fix:
- size: line
- cause: relative cache path loses its directory component
- confidence: sure

## Preview action descriptions claim a POST is sent when the app rejects its duplicate keys
- where: internal/preview/preview.go:66 (Post)
- scenario: A documented post body contains keys "{{target.out}}" and "name". In a fence with target.out equal to "name", LowerJSON supplies the generated action with both resolved keys. Actions.swift checks that list, alerts, and sends nothing. Preview.swift discards the key list, the Go frame carries only URL and body, and the site's action tooltip says it posts the duplicate-key body. The frame needs to preserve the preflight failure so the preview can describe the alert.
- evidence: read
- severity: low
- fix: internal/backend/swiftappkit/runtime/Preview.swift, internal/backend/swiftappkit/runtime/Actions.swift, internal/site/figure/figure.go
- size: design
- cause: preview frame drops POST preflight information
- confidence: sure

## State fences accept run exit codes the runtime cannot produce
- where: internal/preview/preview.go:288 (parseSample)
- scenario: A recipe author puts code: 256 in a run sample and branches on that code. The site accepts the fence and Swift draws the branch. The real watcher masks the process exit status to eight bits, records a signal number, or uses -1 for failures such as a timeout. A sample outside that range should fail the site build.
- evidence: read
- severity: low
- fix:
- size: line
- cause: sample validates integer type alone
- confidence: sure

## State fences accept malformed HTTP status numbers
- where: internal/preview/preview.go:294 (parseSample)
- scenario: A recipe author mistypes status: 200 as status: 2000. The preview accepts it, sets ok false, and can print 2000 as the status. A poll can report a three-digit HTTP status or the no-response sentinel 0 used in docs/recipes/window.md. The malformed status should be an error at the fence.
- evidence: read
- severity: low
- fix:
- size: line
- cause: sample validates integer type alone
- confidence: sure

## Files read

internal/preview/preview.go
internal/preview/yaml.go

<!-- done: 5 findings, files read: 2 -->
