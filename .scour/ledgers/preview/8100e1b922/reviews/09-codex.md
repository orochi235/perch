## A cache rooted at the current directory never reuses its executable
- where: internal/preview/preview.go:391 (Renderer.Render)
- scenario: A caller sets Renderer.CacheDir to "." and renders the same spec twice. The second render finds the cached executable, but filepath.Join has reduced its path to a bare hash. exec.Command searches PATH for that name, so on an ordinary PATH the render recompiles and republishes an executable it already has.
- evidence: read
- severity: low
- fix:
- size: line
- cause: executable path loses its directory component
- confidence: sure

## Concurrent pruning can remove an entry another render just used
- where: internal/preview/preview.go:550 (Renderer.prune)
- scenario: When a cached preview is over 30 days old, a parallel site job can read its stale modification time just before a second job hits it and refreshes that time. The first job still unlinks the refreshed entry using its old FileInfo. The second job can lose the executable before launch and recompile, or successfully launch it but leave the next build with a cache miss.
- evidence: read
- severity: low
- fix:
- size: design
- cause: cache touch and expiry unlink are unsynchronized
- confidence: sure

## Files read

internal/preview/preview.go
internal/preview/yaml.go

<!-- done: 2 findings, files read: 2 -->
