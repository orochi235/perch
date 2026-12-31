## A preview says it sends a POST that the app rejects for duplicate keys
- where: internal/preview/preview.go:66 (Post)
- scenario: A menu item has `post.body: {mode: automatic, "{{cfg.out}}": manual}`, and the state fence supplies `cfg: {out: mode}`. The Go frame carries only the URL and the resolved body, so the site says clicking the item posts the body with both `mode` keys. The live action checks those resolved keys, sends no request, and raises the duplicate-key alert documented in the schema. The preview should describe that failure.
- evidence: read
- severity: medium
- fix: internal/backend/swiftappkit/runtime/Preview.swift, internal/backend/swiftappkit/runtime/Actions.swift, internal/site/figure/figure.go
- size: design
- cause: the preview action drops the resolved POST key validation result
- confidence: sure

## Concurrent pruning can delete a preview that was just reused
- where: internal/preview/preview.go:548 (Renderer.prune)
- scenario: The site renders two different examples concurrently after a month away. The first job's prune reads the old timestamp of the second example's cached binary. The second job touches and successfully runs that binary. The first job resumes and removes it based on the timestamp it already read. The next build recompiles a preview that was just used and should have stayed cached.
- evidence: read
- severity: low
- fix:
- size: design
- cause: cache touches and stale-entry deletion are unsynchronized
- confidence: sure

## A renderer using the current directory as its cache never gets a cache hit
- where: internal/preview/preview.go:391 (Renderer.Render)
- scenario: A caller sets `Renderer{CacheDir: "."}` in a directory dedicated to preview artifacts. The first render writes the binary and the second finds and touches it, but the joined executable name has no slash. Go searches PATH for that name instead of running the file in the current directory, so each render falls back to compiling again.
- evidence: read
- severity: low
- fix:
- size: line
- cause: the cache path loses its explicit current-directory prefix
- confidence: sure

## A run sample can show a command exit status the watcher cannot produce
- where: internal/preview/preview.go:288 (parseSample)
- scenario: A docs example watches `run: [/bin/sh, -c, 'exit 256']` and its fence says `job: {code: 256}`. The preview accepts the sample and draws the failure branch. The live watcher reads the eight-bit exit status, which is 0 for this command, and draws the success branch. The state parser should reject 256 as an impossible watcher result so the author can state the actual status.
- evidence: read
- severity: low
- fix:
- size: line
- cause: run samples accept integers outside the watcher's exit status range
- confidence: sure

## Files read

internal/preview/preview.go
internal/preview/yaml.go

<!-- done: 4 findings, files read: 2 -->
