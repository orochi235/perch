## Every help-rendering build leaves a temporary perch binary behind
- where: internal/site/build.go:161 (perch)
- scenario: Rebuild the CLI guide repeatedly. Each Build creates a fresh perch-site-* directory and leaves the compiled executable there after rendering, so temporary disk use grows with every build. A failed Go build also leaves its temporary directory.
- evidence: read
- severity: medium
- size: function
- cause: missing build-scoped temporary directory cleanup
- confidence: sure

## A mistyped help fence publishes an error as usage documentation
- where: internal/site/build.go:150 (help)
- scenario: Mistype a command in a help fence, such as `help isntall`. The CLI prints a diagnostic and exits unsuccessfully. The renderer accepts any nonempty combined output and publishes the diagnostic, while the site build reports success.
- evidence: read
- severity: medium
- fix: cmd/perch/main.go
- size: function
- cause: discarded process exit error
- confidence: sure

## Longer backtick fences end at embedded triple backticks
- where: internal/site/fences.go:98 (fenceBody)
- scenario: Use a four-backtick Markdown fence to show a complete fenced YAML example. The inner triple-backtick opener ends the outer block and remaining lines get parsed as Markdown or separate blocks. The example should appear as a single literal code block.
- evidence: read
- severity: low
- size: function
- cause: closing fence ignores opening length and closing syntax
- confidence: sure

## The output option can erase the source checkout
- where: internal/site/build.go:203 (write)
- scenario: Run the documented site builder from the repo root with `-o .`. It reads and renders the pages, then recursively deletes the checkout before writing HTML. An output that is the source root or contains it should be rejected before deletion.
- evidence: read
- severity: high
- size: function
- cause: unguarded recursive deletion of caller-selected output
- confidence: sure

## A broken link replaces the previous site before validation fails
- where: internal/site/build.go:33 (Build)
- scenario: After a successful build, remove a PNG still referenced by an artwork preview and rebuild into the same output. The old site is erased, its replacement lacks the PNG, and only then does link validation report failure. A failed rebuild should leave the previous usable output available.
- evidence: read
- severity: medium
- size: design
- cause: output replacement precedes validation
- confidence: sure

## The link checker accepts broken section jumps
- where: internal/site/build.go:338 (resolve)
- scenario: Rename the Actions heading in schema.md without updating the Watch section's Actions link. The link remains a local `#actions` after rewriting fails to find the old anchor, and resolve skips it. Links to other pages are also checked only for file existence. The build should reject a missing fragment on a local HTML page.
- evidence: read
- severity: medium
- size: function
- cause: fragment discarded during link validation
- confidence: sure

## Link checking treats ordinary query strings as filesystem paths
- where: internal/site/build.go:342 (resolve)
- scenario: Add an HTML link to `site.css?v=2` on the front page. The browser resolves it to the existing CSS with a cache-busting query, but the checker looks for a filename containing `?v=2` and fails the build.
- evidence: read
- severity: low
- size: function
- cause: link destination split only at fragment
- confidence: sure

## Schema examples containing second-level headings truncate published pages
- where: internal/site/load.go:97 (schemaSection)
- scenario: Add a fenced Markdown example containing `## Example heading` under the Menu reference, followed by more prose. The scanner cuts the section at the heading inside the example and drops the remainder, while the separate publication check skips that fenced heading and reports success.
- evidence: read
- severity: medium
- size: function
- cause: section boundary scan ignores fence context
- confidence: sure

## GitHub fallback links lose their section fragments
- where: internal/site/render.go:87 (rewrite)
- scenario: Link to `../README.md#developing` from schema.md. README.md is outside the site's page table, so the generated link opens the README on GitHub at its top instead of jumping to Developing.
- evidence: read
- severity: low
- size: line
- cause: GitHub fallback drops the parsed fragment
- confidence: sure

## Site previews cannot resolve repository-local templates
- where: internal/site/build.go:111 (run)
- scenario: Add a recipe with a stateful YAML example using a template from the source repo's `menubar/templates`. Normal perch builds support that documented layout, but the preview calls spec.Parse, which supplies an empty local template directory, so the site rejects the example even with the template installed.
- evidence: read
- severity: medium
- size: function
- cause: source root omitted from preview parsing
- confidence: sure

## State diagnostics point at the app YAML instead of the failing state
- where: internal/site/build.go:119 (run)
- scenario: Misspell a watch in the second state block under a late schema section. The error is prefixed with the app YAML's line number within the split page, which can point far above both blocks in docs/schema.md. It should identify the offending state in the source file.
- evidence: read
- severity: low
- fix: internal/site/fences.go, internal/site/load.go
- size: design
- cause: state positions and section source offsets discarded
- confidence: sure

## Site preview builds accumulate obsolete executables indefinitely
- where: internal/site/build.go:82 (runPreviews)
- scenario: Build the site after successive changes to generated Swift or runtime code. The site always enables a persistent user cache, and Renderer.binary adds a new executable for each source hash without removing previous versions. Regular builds keep increasing cache disk use.
- evidence: read
- severity: medium
- fix: internal/preview/preview.go
- size: design
- cause: persistent content-addressed cache has no eviction
- confidence: sure

## Relative Markdown images fail when published at a different URL
- where: internal/site/render.go:55 (Transform)
- scenario: Add an inline image in a guide page using a relative path to an illustration that exists in the docs source tree. Links to unpublished files are rewritten to GitHub, but image destinations retain the source-relative path and the illustration is never copied, so the site build rejects a valid Markdown image.
- evidence: read
- severity: low
- size: function
- cause: destination rewriting handles links only
- confidence: sure


## Files read

internal/site/build.go
internal/site/fences.go
internal/site/load.go
internal/site/nav.go
internal/site/render.go

<!-- done: 13 findings, files read: 5 -->
