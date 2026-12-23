## An unrelated static site passes the replacement guard
- where: internal/site/build.go:88 (checkReplaceable)
- scenario: Point the site builder at another site's output containing index.html, site.css and other files. The two names pass the guard and publication discards the directory, although Build promises to refuse output other than an earlier build.
- evidence: read
- severity: high
- size: design
- cause: generic filenames used as ownership proof
- confidence: sure

## A failed rollback deletes the last good site
- where: internal/site/build.go:70 (publish)
- scenario: Two builds publish to the same destination. After one moves the current site to old, the other can publish a nonempty out before the first installs new. Both the first install and its rollback then fail against nonempty out. Deferred cleanup deletes the backup despite the failure.
- evidence: read
- severity: medium
- size: design
- cause: uncoordinated replacement and unconditional backup cleanup
- confidence: sure

## Fence-looking lines inside HTML comments are processed as live examples
- where: internal/site/fences.go:46 (extractFences)
- scenario: Temporarily comment out an invalid YAML example with an HTML comment around its fences. The site still parses the hidden example and fails the build, although Markdown treats the whole comment as hidden.
- evidence: read
- severity: medium
- size: design
- cause: fence detection without Markdown container context
- confidence: sure

## An empty YAML fence bypasses spec validation
- where: internal/site/build.go:112 (render)
- scenario: Leave an empty yaml fence while drafting a page, with or without a following state fence. extractFences classifies it as a complete spec but render treats the empty body as ordinary code and publishes it without reporting the missing app.
- evidence: read
- severity: low
- fix: internal/site/fences.go
- size: design
- cause: empty source doubles as the block kind sentinel
- confidence: sure

## Raw HTML links with single-quoted attributes escape validation
- where: internal/site/build.go:432 (checkLinks)
- scenario: Add a raw HTML link with href='missing.html' to a guide page. The Markdown renderer passes the link through and browsers follow it, but the validator only matches double-quoted attributes and publishes the broken link.
- evidence: read
- severity: low
- size: function
- cause: link extraction matches text without checking for an HTML attribute
- confidence: sure

## Invalid examples are reported one line below their fence
- where: internal/site/fences.go:53 (extractFences)
- scenario: A fence opens on line 1 of a guide page. bodyFor gives parse a 1-based starting line of 1, so adding both the zero-based offset and another 1 reports line 2. A malformed state fence is similarly reported one line late by collectStates.
- evidence: read
- severity: low
- fix: internal/site/site_test.go
- size: line
- cause: double conversion to one-based lines
- confidence: sure

## A duplicate schema section title silently hides the later section
- where: internal/site/load.go:168 (checkSchemaIsPublished)
- scenario: Add a second level-two Icons heading to schema.md with new reference text. schemaSection always chooses the first matching slug and the coverage check accepts both headings as published because their slug is in nav.
- evidence: read
- severity: medium
- size: function
- cause: coverage tracks slugs without checking uniqueness
- confidence: sure

## Markdown headings indented by up to three spaces evade schema section coverage
- where: internal/site/load.go:113 (sectionStarts)
- scenario: Add a valid Markdown level-two section written with two leading spaces. Goldmark recognizes the heading, but schema splitting and coverage both ignore it. Its content is attached to the preceding page and its heading is left unpromoted.
- evidence: read
- severity: low
- size: function
- cause: column-zero prefix scan differs from Markdown parsing
- confidence: sure

## Rewriting a link to a published page drops its query parameters
- where: internal/site/render.go:104 (rewrite)
- scenario: Link to install.md?source=guide#signing from another guide page. When the installed page and heading are found, the output contains only the page URL and fragment, so the browser never sends source=guide.
- evidence: read
- severity: low
- size: function
- cause: only the fallback URL carries RawQuery
- confidence: sure

## Validation rejects extensionless image files that the builder successfully copies
- where: internal/site/build.go:497 (resolve)
- scenario: A Markdown image references a PNG stored under the extensionless name screenshot. publishImage and writeAssets copy that file and emit its correct URL. The link check instead looks for screenshot/index.html and rejects the build.
- evidence: read
- severity: low
- size: function
- cause: file extensions used to distinguish files from directories
- confidence: sure

## Nested fenced examples can bypass the build and preview checks
- where: internal/site/fences.go:136 (fenceRun)
- scenario: Put an invalid YAML example in a blockquote using > before each fence line, or use a four-space-indented fence inside an ordered list item. Goldmark still emits a fenced code block, but the site never sees a yaml block to validate and never renders its states.
- evidence: read
- severity: medium
- fix: internal/site/render.go
- size: design
- cause: fence recognition ignores container-relative syntax
- confidence: sure

## Files read
internal/site/build.go
internal/site/fences.go
internal/site/load.go
internal/site/nav.go
internal/site/render.go

<!-- done: 11 findings, files read: 5 -->
