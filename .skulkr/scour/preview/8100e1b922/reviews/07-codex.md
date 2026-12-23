## A parallel site build can prune a preview another job is about to run
- where: internal/preview/preview.go:386 (Renderer.binary), internal/preview/preview.go:441 (Renderer.prune)
- scenario: The first site build after a month runs a job with an expired cache hit alongside a job that compiles a new preview. If the pruning job reads the old timestamp before the hit refreshes it, it can unlink the file after the hit refreshed it and before Render starts it. The site build fails with a missing executable even though both specs are valid.
- evidence: read
- severity: medium
- fix:
- size: design
- cause: cache lookup, timestamp refresh, and eviction do not protect the executable through launch
- confidence: sure

## Cache hits can repeatedly select an executable the current host cannot run
- where: internal/preview/preview.go:386 (Renderer.binary), internal/preview/preview.go:368 (Renderer.Render)
- scenario: Restore a user's Library/Caches from an Apple silicon Mac onto an Intel Mac, then build the same docs sources. The identical Swift selects the cached arm64 executable. The host rejects it, and each retry refreshes its timestamp and fails again. The first build on the new host should compile a usable executable.
- evidence: read
- severity: low
- fix:
- size: function
- cause: source-only cache identity and no recovery from an unusable hit
- confidence: sure

## A preview built with its cache on a different volume never gets cached
- where: internal/preview/preview.go:423 (Renderer.binary)
- scenario: Build the docs on a Mac with the user's home on an external volume and the system temporary directory on the boot volume. The compiled executable runs from the temporary directory, but the rename to Library/Caches fails across volumes on every build. Every prose edit incurs the Swift compiles again even though the cache is writable.
- evidence: read
- severity: low
- fix:
- size: function
- cause: cache publication renames from an unrelated filesystem
- confidence: sure

## Rendering zero states fails when the slice is nil
- where: internal/preview/preview.go:360 (Renderer.Render)
- scenario: A caller passes a zero-value slice of states to Render for a valid spec. Go sends JSON null, which Swift's decoder for an array rejects. Passing a non-nil empty slice works and produces zero frames. Both inputs represent zero states under Render's contract.
- evidence: read
- severity: low
- fix:
- size: line
- cause: nil slice marshals as null
- confidence: sure

## YAML merge keys work inside a sample's output but fail on the sample itself
- where: internal/preview/yaml.go:42 (value.fields)
- scenario: Declare two run watches and write a state with `first: &result {code: 1, err: unavailable}` followed by `second: {<<: *result, err: offline}`. The shared YAML reader resolves the alias, but fields passes the merge key to parseSample as an outcome field. The build rejects it as an unknown key instead of reading code 1 and the overridden error. The same merge syntax inside a structured out value works through node.JSON.
- evidence: read
- severity: low
- fix:
- size: function
- cause: sample mappings read raw key nodes without applying merges
- confidence: sure

## Files read

internal/preview/preview.go
internal/preview/yaml.go

<!-- done: 5 findings, files read: 2 -->
