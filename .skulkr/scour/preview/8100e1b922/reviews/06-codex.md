## Cache-only rebuilds never evict abandoned previews
- where: internal/preview/preview.go:387 (Renderer.binary)
- scenario: After removing a recipe, rebuild the site using the same cache. Once the removed recipe's binary is older than 30 days, every remaining recipe can still be a cache hit. Every hit returns before pruning, so the unused binary stays on disk indefinitely during regular rebuilds until some unrelated preview compiles and is cached.
- evidence: read
- severity: low
- fix:
- size: function
- cause: pruning tied to publishing a cache miss
- confidence: sure

## Concurrent preview jobs can evict a binary another job is reusing
- where: internal/preview/preview.go:440 (Renderer.prune)
- scenario: After a month away, rebuild the site with an edited recipe and an unchanged recipe. The edited recipe compiles and prunes while the unchanged recipe takes a cache hit. If pruning observes the old timestamp before the hit refreshes it, it can unlink the refreshed binary before Render launches it. The unchanged recipe then fails the site build with a missing executable even though it obtained a cache hit.
- evidence: read
- severity: low
- fix:
- size: design
- cause: stale eviction check races with cache acquisition
- confidence: sure

## State fences reject YAML merge keys in watch samples
- where: internal/preview/yaml.go:42 (value.fields)
- scenario: For two run watches, write `one: &sample {code: 1, err: Offline}` followed by `two: {<<: *sample, err: Unreachable}`. Alias resolution supplies the referenced mapping, but fields passes the merge marker through as a literal field. parseSample rejects it with a watch-field error instead of reading code 1 and the overridden error text. The same issue affects merged entries at the fence root and inside a use's watch map, while merges beneath structured out work through node.JSON.
- evidence: read
- severity: low
- fix: internal/spec/node/strict.go
- size: function
- cause: state mapping traversal bypasses YAML merge handling
- confidence: sure

## A cache on another volume recompiles every preview on every build
- where: internal/preview/preview.go:423 (Renderer.binary)
- scenario: Build the site with the user's Library/Caches on a separate home volume and the system temporary directory on the startup volume. The compiled binary starts in the temporary directory, so rename into the cache fails across volumes. The current build succeeds using the temporary binary, but cleanup removes it and every subsequent build compiles the same Swift again.
- evidence: read
- severity: low
- fix:
- size: function
- cause: cross-volume rename used to publish cache entries
- confidence: sure

## Files read

internal/preview/preview.go
internal/preview/yaml.go

<!-- done: 4 findings, files read: 2 -->
