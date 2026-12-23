## HTTP previews cannot represent a failed response with a 2xx status
- where: internal/preview/preview.go:328 (sampleKeys)
- scenario: A response sends HTTP 200 headers and then fails during the body transfer. The live HTTP watcher can preserve status 200 while setting ok to false because URLSession supplied an error. The state fence rejects an explicit ok field and Preview.swift derives ok solely from status, so the preview cannot show the same failure menu and numeric status together.
- evidence: read
- severity: medium
- fix: internal/backend/swiftappkit/runtime/Preview.swift
- size: design
- cause: HTTP sample success inferred from status alone
- confidence: sure

## Preview cache never fills when temporary files and the cache are on different volumes
- where: internal/preview/preview.go:423 (Renderer.binary)
- scenario: Build the docs on macOS with TMPDIR on a separate scratch volume from the user cache. swiftc succeeds, but os.Rename cannot publish the binary across volumes. Every preview runs from its temporary directory and deletes its binary, so the next unchanged site build recompiles every preview.
- evidence: read
- severity: medium
- fix:
- size: function
- cause: cache publication assumes a same-volume rename
- confidence: sure

## A cache hit can lose its binary to a concurrent prune
- where: internal/preview/preview.go:387 (Renderer.binary)
- scenario: After a month without a site build, one parallel preview job starts pruning after a cache miss and reads an expired entry's old mtime. A second job hits that entry and refreshes its mtime before the first job removes the path based on its earlier read. The second job can then fail to start the binary and abort the site build.
- evidence: read
- severity: medium
- fix:
- size: design
- cause: cache lookup and eviction are unsynchronized
- confidence: sure

## An unusable cached preview can block every rebuild of the same page
- where: internal/preview/preview.go:386 (Renderer.binary)
- scenario: Reuse a user cache restored from an Intel Mac on an Apple Silicon Mac without Rosetta. If the emitted Swift is identical, the cache hits the Intel executable, refreshes its age and returns it. Starting it fails, and later builds repeat the error despite having a working local compiler. The build should regenerate the unusable entry.
- evidence: read
- severity: medium
- fix:
- size: function
- cause: source-only cache key and no recovery from launch failure
- confidence: sure

## YAML merge keys work inside sample output but fail in the sample mapping
- where: internal/preview/yaml.go:42 (value.fields)
- scenario: For two HTTP watches, write `primary: &down {status: 503, out: unavailable}` and `backup: {<<: *down, out: maintenance}` in a state fence. Alias resolution succeeds, but the second sample is rejected as having an unknown field named <<. The equivalent YAML merge within an out mapping is expanded by node.JSON.
- evidence: read
- severity: low
- fix:
- size: function
- cause: raw mapping traversal treats YAML merge directives as sample fields
- confidence: sure

## Files read

internal/preview/preview.go
internal/preview/yaml.go

<!-- done: 5 findings, files read: 2 -->
