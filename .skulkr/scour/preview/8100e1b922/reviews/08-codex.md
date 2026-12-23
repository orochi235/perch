## Pruning can delete a preview as another page reuses it
- where: internal/preview/preview.go:440 (Renderer.prune)
- scenario: A docs build concurrently renders a changed page and an unchanged page whose cached executable is over 30 days old. The changed page's prune can read the old mtime, then the unchanged page can touch the entry and get its path. Prune still unlinks it, so starting the unchanged page's preview can fail with ENOENT. A cache hit should stay runnable or recover as a cache miss.
- evidence: read
- severity: medium
- fix: none outside this file
- size: design
- cause: eviction uses a stale mtime without coordinating with use
- confidence: sure

## A non-runnable cache entry blocks every subsequent render of the same spec
- where: internal/preview/preview.go:386 (Renderer.binary)
- scenario: A developer restores their user cache from a backup that did not preserve executable permissions. The source hash still matches and Stat succeeds, so Render invokes the unusable file and aborts the site build. Each retry touches the same entry and fails again. The renderer should rebuild an unusable cached binary.
- evidence: read
- severity: medium
- fix: none outside this file
- size: function
- cause: cache hit checks existence only
- confidence: sure

## Pruning deletes old regular files regardless of whether perch cached them
- where: internal/preview/preview.go:441 (Renderer.prune)
- scenario: A caller points Renderer.CacheDir at a directory they also use to retain build logs. Compiling a new preview silently deletes any log older than 30 days. Eviction should apply to compiled preview entries owned by the renderer.
- evidence: read
- severity: low
- fix: none outside this file
- size: function
- cause: eviction has no cache entry identity check
- confidence: sure

## A state fence accepts structured stderr and silently substitutes JSON text
- where: internal/preview/preview.go:273 (parseSample)
- scenario: A docs author writes `err: {permission: denied}` for a failed run watch. The fence accepts it and feeds `{"permission":"denied"}` to the emitted Swift as stderr. The state-fence format gives structured JSON shorthand to `out`, while `err` is the command's text. The build should flag the mapping so the author can supply the intended stderr string.
- evidence: read
- severity: low
- fix: internal/preview/yaml.go
- size: function
- cause: stdout JSON shorthand reused for stderr
- confidence: sure

## YAML merge keys work inside sample JSON but fail in the surrounding state mapping
- where: internal/preview/yaml.go:33 (unmarshal), internal/preview/yaml.go:47 (value.fields)
- scenario: A recipe with several similar run watches specifies `first: &failed {code: 1, err: unavailable}` and `second: {<<: *failed, err: timed out}` in one state fence. The shared YAML reader resolves the alias, but preview treats `<<` as a sample field and rejects it. The same merge syntax inside an `out` mapping works through `node.JSON`. The state mapping should apply the inherited code and the explicit stderr override.
- evidence: read
- severity: low
- fix: none outside this file
- size: function
- cause: raw mapping iteration skips YAML merge semantics
- confidence: sure

## Files read

internal/preview/preview.go  
internal/preview/yaml.go

<!-- done: 5 findings, files read: 2 -->
