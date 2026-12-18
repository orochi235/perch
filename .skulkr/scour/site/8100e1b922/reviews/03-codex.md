## Rendering CLI help leaves a temporary binary behind on every build
- where: internal/site/build.go:161 (Site.perch)
- scenario: Rebuild the docs with a CLI help fence during prose edits → each build leaves a fresh perch-site directory and compiled executable in the temp directory. Failed CLI builds also leave the directory behind.
- evidence: read
- severity: medium
- fix: internal/site/build.go
- size: function
- cause: no owner cleans up the temporary directory
- confidence: sure

## Invalid help commands are published as usage output
- where: internal/site/build.go:150 (Site.help)
- scenario: Mistype a command name in a help fence → the subprocess prints a command error and exits unsuccessfully, but the site accepts any nonempty output and publishes it as help.
- evidence: read
- severity: medium
- fix: internal/site/build.go
- size: function
- cause: discarded subprocess exit error
- confidence: sure

## Four-backtick examples lose content at the first inner triple-backtick fence
- where: internal/site/fences.go:89 (fenceInfo), internal/site/fences.go:98 (fenceBody)
- scenario: Document Markdown syntax by wrapping a triple-backtick YAML example in four backticks → the opening run leaves a backtick in the language and the inner opening fence closes the outer block, corrupting the rest of the page.
- evidence: read
- severity: medium
- fix: internal/site/fences.go
- size: function
- cause: fence length and closing syntax are ignored
- confidence: sure

## A language starting with state is consumed as a preview fixture
- where: internal/site/fences.go:51 (extractFences), internal/site/fences.go:76 (collectStates)
- scenario: Place a fenced `statechart` example after YAML → it is removed from the prose and parsed as fixture YAML instead of being displayed as its own code block.
- evidence: read
- severity: low
- fix: internal/site/fences.go
- size: function
- cause: prefix matching instead of matching the info-string token
- confidence: sure

## A fenced H2 cuts a schema page in half
- where: internal/site/load.go:85 (schemaSection), internal/site/load.go:97 (schemaSection)
- scenario: Add a YAML comment starting with `## ` to the watch example → the watch page ends inside the example and its remaining reference text disappears. The coverage check skips that fenced line, so it cannot detect the omission.
- evidence: read
- severity: medium
- fix: internal/site/load.go
- size: function
- cause: schema splitting ignores fence state
- confidence: sure

## Preview diagnostics report the wrong source line for split schema sections
- where: internal/site/load.go:43 (Load), internal/site/build.go:110 (previewJob.run)
- scenario: Introduce a typo in the Icons preview fixture in docs/schema.md → the diagnostic names docs/schema.md but reports the YAML fence's section-relative line, sending the author to an unrelated earlier part of the file.
- evidence: read
- severity: low
- fix: internal/site/load.go, internal/site/fences.go, internal/site/build.go
- size: design
- cause: source line offset discarded when splitting
- confidence: sure

## Standalone schema fences without fixtures can publish broken app specs
- where: internal/site/build.go:51 (Site.render)
- scenario: Add a misspelled field to a complete menubar.yaml example with no state fence → the site highlights the example without parsing or lowering it and publishes a spec that perch rejects. The same example with a state fence goes through Parse and EmitPreview.
- evidence: read
- severity: medium
- fix: internal/site/build.go
- size: function
- cause: validation tied to rendering a fixture
- confidence: sure

## A repo-local template works in an app build but fails in the docs preview
- where: internal/site/build.go:111 (previewJob.run)
- scenario: Add a worked recipe and fixture for a template installed in the repo's menubar/templates directory as documented → normal project loading finds it via ParseWith, while the site preview calls Parse with only shipped templates and fails on the use.
- evidence: read
- severity: medium
- fix: internal/site/build.go
- size: function
- cause: project template source omitted
- confidence: sure

## The site command can erase its own source tree
- where: internal/site/build.go:203 (Site.write)
- scenario: From the repo root, pass `-o .` to the site command to place the result in the current directory → after reading the sources into memory the builder recursively removes the repo before writing the site. An absolute output path equal to the repo root has the same risk.
- evidence: read
- severity: high
- fix: internal/site/build.go
- size: function
- cause: recursive deletion without checking output overlaps sources
- confidence: sure

## Relative links to unpublished files lose their section fragments
- where: internal/site/render.go:87 (Site.rewrite)
- scenario: Add a link from the guide to a specific heading in the design document linked from the schema intro → the output points to the GitHub file's top because the fallback discards the fragment.
- evidence: read
- severity: medium
- fix: internal/site/render.go
- size: line
- cause: fallback builds URL from source path alone
- confidence: sure

## Relative Markdown images resolve against the wrong directory
- where: internal/site/render.go:55 (links.Transform), internal/site/build.go:282 (Site.writeAssets)
- scenario: Put a Markdown image pointing to `icons/ci-pass.png` in the artwork recipe, where the path is valid relative to the Markdown source → the renderer leaves the URL unchanged, so the image points into recipes/artwork/icons instead of the output's shared icons directory. Link checking rejects the build.
- evidence: read
- severity: medium
- fix: internal/site/render.go
- size: function
- cause: link transformation skips image nodes
- confidence: sure

## Broken links to headings pass site validation
- where: internal/site/build.go:339 (resolve), internal/site/render.go:84 (Site.rewrite)
- scenario: Rename a schema heading referenced from a recipe and from the same source file → the recipe link silently falls back to the schema landing page and the local fragment can remain broken. The link checker only stats files and skips fragment-only URLs.
- evidence: read
- severity: medium
- fix: internal/site/build.go, internal/site/render.go
- size: design
- cause: fragments discarded or skipped before validation
- confidence: sure

## Downloadable local links with query strings fail the link checker
- where: internal/site/build.go:342 (resolve)
- scenario: Add an HTML download link to `icons/ci-pass.png?v=2` from the overview → the browser resolves the PNG correctly but the validator stats a filename ending in `?v=2` and rejects the build.
- evidence: read
- severity: low
- fix: internal/site/build.go
- size: function
- cause: URL path treated as an unparsed string
- confidence: sure

## A local preview cache grows with every changed example build
- where: internal/site/build.go:82 (runPreviews), internal/site/build.go:135 (cacheDir)
- scenario: Iterate on a recipe's labels or expressions and rebuild after each edit → the renderer stores each distinct emitted Swift binary under a new hash in the persistent user cache, with no size limit or eviction.
- evidence: read
- severity: low
- fix: internal/site/build.go, internal/preview/preview.go
- size: design
- cause: persistent content-addressed cache without retention
- confidence: sure

## Missing static icon artwork is accepted by the preview build
- where: internal/site/build.go:123 (previewJob.run), internal/site/build.go:282 (Site.writeAssets)
- scenario: Change the artwork recipe to reference a static asset absent from docs/recipes/icons → the preview serializes the asset name and only checks missing symbol look-alikes. The PNG copy silently omits the missing file. An equivalent app build rejects a missing static asset during project loading.
- evidence: read
- severity: medium
- fix: internal/site/build.go
- size: function
- cause: the site copies available artwork without validating static references
- confidence: sure

## Files read

internal/site/build.go
internal/site/fences.go
internal/site/load.go
internal/site/nav.go
internal/site/render.go

<!-- done: 15 findings, files read: 5 -->
