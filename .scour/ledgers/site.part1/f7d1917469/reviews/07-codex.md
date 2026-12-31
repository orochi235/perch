## Copying a YAML sample can change its final block scalar
- where: internal/site/fences.go:48 (shown)
- scenario: A complete sample ends with a literal block scalar such as a menu item's `run` argument written with `|` and a final content line of `ready`. The site validates and previews the original YAML, which gives the argument `"ready\n"`. The rendered code omits the final newline, so saving the copied text verbatim gives the command `"ready"` instead.
- evidence: read
- severity: low
- fix: internal/site/build.go
- size: line
- cause: display trims a significant YAML line ending
- confidence: sure

## A non-directory before `..` is silently accepted in the output path
- where: internal/site/build.go:76 (resolveOutput)
- scenario: From the checkout, run `cmd/site` with `-o README.md/../_site`. `files.Resolve` accepts `README.md` as an existing path component and then strips it with `filepath.Join`, so the build can replace `_site`. The requested path cannot be traversed because `README.md` is a regular file, so the build should fail before publishing.
- evidence: read
- severity: low
- fix: internal/files/outside.go
- size: function
- cause: output parent resolution applies dot-dot without checking directory traversal
- confidence: sure

## A preview can publish a broken asset image from a templated name
- where: internal/site/build.go:143 (render)
- scenario: A recipe uses a menu icon whose asset name comes from watch data. A preview state resolves it to `ready` and `docs/recipes/icons/ready.png` is a truncated PNG export. The static asset check only reads that templated file as a regular file, `artOf` treats its existence as sufficient, and the link check accepts the copied file. The site shows a broken image where the app would omit the unusable icon. A truncated `ready~dark.png` similarly breaks the dark preview where the app would use the light image instead.
- evidence: read
- severity: low
- fix: internal/project/project.go, internal/site/figure/figure.go
- size: function
- cause: preview artwork inventory uses filenames without checking whether their PNG data is usable
- confidence: sure

## Concurrent publishers can report success for a site that rollback removes
- where: internal/site/install.go:78 (lockDir)
- scenario: On a shared volume where the lock service returns `ENOLCK`, two builds pass preflight while the output is empty. The user adds notes to the output during rendering. Build A moves the notes aside and installs its site. Build B then replaces A's site and returns success because A's site has a marker. A detects the notes and rolls back, displacing and deleting B's published site because it also has a marker. B reports a completed build even though the output holds the user's notes.
- evidence: read
- severity: low
- fix:
- size: design
- cause: lock-free fallback allows another publisher inside replacement and rollback
- confidence: sure

## Successful publication can leave the old site in a staging directory
- where: internal/site/build.go:96 (publish)
- scenario: Two accounts publish to a shared writable parent. The first account's built site has the normal 0755 directories. The second can move that site aside and publish its own, but cannot unlink files inside the first account's directories. Cleanup drops the error and returns success with the old site still under the staging directory. Later builds leave that staging directory in place.
- evidence: read
- severity: low
- fix:
- size: function
- cause: staging cleanup discards removal failures
- confidence: sure

## A symlink followed by `..` in `-C` can mix documentation and CLI versions
- where: internal/site/build.go:303 (perch)
- scenario: Keep two perch checkouts at `work/perch` and `releases/perch`, and make `work/current` a link to `releases/latest`. With `-C work/current/../perch`, the `filepath.Join` calls in document loading and asset lookup read `work/perch`, but `go build` runs from `releases/perch` because its working directory follows the link before traversing `..`. The generated reference can contain usage text from the wrong revision, or reject a help fence for a command that exists in the docs' checkout.
- evidence: read
- severity: low
- fix:
- size: function
- cause: repository root is joined lexically for reads and traversed by the system for command execution
- confidence: sure

## Files read

internal/site/build.go
internal/site/fences.go
internal/site/install.go

<!-- done: 6 findings, files read: 3 -->
