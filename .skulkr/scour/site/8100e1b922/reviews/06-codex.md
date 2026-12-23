## An empty YAML example bypasses spec validation
- where: internal/site/build.go:113 (render)
- scenario: Add a bare yaml fence with its closing fence immediately below it → extraction records an empty body, so rendering treats it as ordinary code and publishes it even though the required app block is absent.
- evidence: read
- severity: low
- fix: internal/site/fences.go
- size: design
- cause: empty body doubles as the block kind sentinel
- confidence: sure

## A normal web directory passes the replacement guard
- where: internal/site/build.go:80 (checkReplaceable)
- scenario: Point the site build at a directory holding a hand-maintained index.html, site.css and other pages → both probes pass and publish deletes the entire original directory with its temporary backup.
- evidence: read
- severity: high
- fix:
- size: design
- cause: generic web filenames serve as an ownership marker
- confidence: sure

## A fence inside an HTML comment is still processed
- where: internal/site/fences.go:47 (extractFences)
- scenario: Temporarily hide a draft yaml example by putting its opening and closing fences between standalone HTML comment delimiters → the site still parses the draft as a spec and fails to build if it is unfinished, although Markdown treats the entire region as a comment.
- evidence: read
- severity: low
- fix:
- size: design
- cause: fence scan runs before Markdown block parsing
- confidence: sure

## Fence diagnostics report the line after the opening fence
- where: internal/site/fences.go:54 (extractFences)
- scenario: A YAML example opens on line 5 and fails expression lowering → the error prefix names line 6. An invalid state fence has the same offset from collectStates. The caller supplies a one-based starting line and the split line index is already zero-based.
- evidence: read
- severity: low
- fix:
- size: line
- cause: starting line is incremented twice
- confidence: sure

## Appending an indented schema heading silently drops its section from the published reference structure
- where: internal/site/load.go:109 (sectionStarts)
- scenario: Append a valid Markdown level-two heading with one leading space to docs/schema.md → Goldmark recognizes the heading, but the splitter and the coverage check both skip it. The new section is buried in the preceding page instead of triggering the required nav entry error.
- evidence: read
- severity: medium
- fix:
- size: function
- cause: section discovery matches literal line prefixes
- confidence: sure

## A repeated schema section is silently omitted
- where: internal/site/load.go:156 (checkSchemaIsPublished)
- scenario: Add a second level-two watch heading with new material while editing the reference → the existing watch page takes the first matching section, and the coverage check accepts both because they share a slug. The new material is absent from the site.
- evidence: read
- severity: medium
- fix:
- size: function
- cause: publication coverage tracks slugs instead of section occurrences
- confidence: sure

## Rewriting a link to a published page discards its query string
- where: internal/site/render.go:91 (rewrite)
- scenario: Link to schema.md?from=guide#watch → the link reaches the watch page without from=guide. A query-bearing link to a same-page heading also loses its query, while links routed to GitHub retain theirs.
- evidence: read
- severity: low
- fix:
- size: function
- cause: local link suffix is rebuilt from the fragment alone
- confidence: sure

## Raw HTML links can pass validation with missing targets
- where: internal/site/build.go:439 (checkLinks)
- scenario: A guide uses a raw HTML link with href='missing.html' → Goldmark preserves it and the browser follows it, but the checker scans only double-quoted attributes and publishes the broken link. Conversely, a data-href="missing.html" attribute can fail the build even though it is metadata.
- evidence: read
- severity: medium
- fix:
- size: function
- cause: attribute matching uses an unbounded double-quote-only regex
- confidence: sure

## A failed publish can delete the previous successful build
- where: internal/site/build.go:48 (publish)
- scenario: During a rebuild, another process creates a nonempty output directory in the gap after the old site is moved aside. The new-site rename fails and so does restoring the old site over that directory. Deferred cleanup then deletes the only backup of the previous successful build.
- evidence: read
- severity: medium
- fix:
- size: function
- cause: rollback errors are ignored before backup removal
- confidence: sure

## Files read

internal/site/build.go
internal/site/fences.go
internal/site/load.go
internal/site/nav.go
internal/site/render.go

<!-- done: 9 findings, files read: 5 -->
