## Site publication can delete an unrelated static site
- where: internal/site/build.go:80 (checkReplaceable)
- scenario: Point the site command at another static site's output directory containing index.html and site.css alongside other files. The check accepts that directory and publication removes it wholesale, although Build promises to refuse output belonging to anything other than an earlier perch build. Even directories with those two names pass the check.
- evidence: read
- severity: high
- fix:
- size: function
- cause: generic filenames used as proof of build ownership
- confidence: sure

## A directory changed during rendering is deleted without being checked
- where: internal/site/build.go:62 (Site.publish)
- scenario: Start a site build with an absent or empty output directory, then place files there while Swift previews compile. Publish renames the newly populated directory into its scratch directory and deletes it on exit. The replaceability decision needs to apply to the directory actually displaced.
- evidence: read
- severity: medium
- fix:
- size: function
- cause: replaceability checked only before expensive rendering
- confidence: sure

## Empty YAML examples bypass build validation
- where: internal/site/build.go:112 (Site.render)
- scenario: Accidentally delete all lines within a yaml fence, leaving its state fences in place. The extractor consumes the states, but the empty YAML body takes the generic code branch. The build succeeds with a blank code block instead of reporting the missing required app and identifying the bad example.
- evidence: read
- severity: medium
- fix: internal/site/fences.go
- size: function
- cause: empty body also represents absence of a YAML example
- confidence: sure

## Example diagnostics point one line below the offending fence
- where: internal/site/fences.go:53 (extractFences)
- scenario: A bad YAML fence opens at line 10 in a guide, or a bad state fence opens at line 20. Load passes a one-based starting line and the extractor adds one again, so the error identifies line 11 or 21 instead of the actual opening fence.
- evidence: read
- severity: low
- fix: internal/site/site_test.go
- size: line
- cause: one-based start incremented twice
- confidence: sure

## Links to extensionless published images fail validation
- where: internal/site/build.go:496 (resolve)
- scenario: Embed a valid PNG stored as docs/guide/art in a guide using Markdown image syntax. publishImage copies the file at that exact path, but link validation checks docs/guide/art/index.html and aborts the build even though the browser can request the copied file.
- evidence: read
- severity: low
- fix:
- size: function
- cause: inferring directory targets from filename extensions
- confidence: sure

## Link checking reads text inside raw HTML as if it were an attribute
- where: internal/site/build.go:432 (href)
- scenario: Put href="missing.html" in an HTML comment while drafting a guide. Rendering preserves the comment, then the checker searches the entire output without regard for element boundaries and rejects the page for a URL the browser never follows.
- evidence: read
- severity: low
- fix:
- size: function
- cause: attribute regex scans the entire serialized document
- confidence: sure

## Reusing a schema section heading silently drops later reference content
- where: internal/site/load.go:95 (schemaSection)
- scenario: Add a second level-two Watch section to schema.md, for example after merging separately edited material. The Watch page stops at the end of the first section and the coverage check accepts both headings because both have the same slug. The second section should be published or trigger a duplicate-section error.
- evidence: read
- severity: medium
- fix:
- size: function
- cause: coverage keyed by slug while extraction selects only the first match
- confidence: sure

## A valid nested Markdown fence can bypass example validation
- where: internal/site/fences.go:133 (fenceRun)
- scenario: In a numbered guide step, indent a yaml fence four spaces under a list marker such as "10. " and put a misspelled menu key inside it. Goldmark recognizes a fenced code block within the item, but extraction rejects the four-space fence before considering the list context. The bad example is published as ordinary Markdown code without being passed to perch.
- evidence: read
- severity: medium
- fix: internal/site/render.go
- size: design
- cause: fence recognition ignores Markdown container indentation
- confidence: sure

## Commented-out examples still run through site validation
- where: internal/site/fences.go:46 (extractFences)
- scenario: Wrap a draft YAML example with a misspelled key in an HTML comment to keep it out of a published guide. The fence scanner recognizes the hidden example and the render step rejects the page before Markdown can hide the comment.
- evidence: read
- severity: medium
- fix: internal/site/render.go
- size: design
- cause: fence scanner ignores enclosing HTML blocks
- confidence: sure

## Links to generated pages lose their query strings
- where: internal/site/render.go:104 (Site.rewrite)
- scenario: Link to install.md?from=overview#signing-and-why-a-rebuild-can-lose-a-permission from a guide. The site correctly maps the page and fragment but drops from=overview. A link to the same Markdown path with no published page keeps its query on the GitHub fallback.
- evidence: read
- severity: low
- fix:
- size: function
- cause: local destination reconstruction preserves only the fragment
- confidence: sure

## Published image URLs lose SVG fragment selectors
- where: internal/site/render.go:138 (Site.publishImage)
- scenario: Embed sprite.svg#warning using Markdown image syntax to display the warning view of a multipurpose SVG. The file is copied, but the generated image URL has no fragment, so the browser draws the SVG's default view. The selector should survive copying.
- evidence: read
- severity: low
- fix:
- size: line
- cause: rebuilt image URL contains only the path
- confidence: sure

## Raw HTML links can bypass the final link check
- where: internal/site/build.go:432 (href)
- scenario: Add a raw HTML link with href='removed/' to a documentation page. Unsafe rendering preserves the link and the browser follows it, but the checker only matches double-quoted values with no spacing around the equals sign. The site publishes with a broken local link.
- evidence: read
- severity: medium
- fix:
- size: function
- cause: regex covers only one legal HTML attribute form
- confidence: sure

## Link checking can mistake a file outside the published tree for a local target
- where: internal/site/build.go:466 (checkLinks)
- scenario: Add a raw relative HTML link that climbs out of the staged site and names an existing file alongside the build output, such as ../../README.md in the front page when building _site beside README.md. The checker stats the checkout file and passes the build, but the built site contains no such file for its file server to serve.
- evidence: read
- severity: medium
- fix:
- size: function
- cause: resolved paths are checked for existence without checking the publication boundary
- confidence: sure

## A missing dynamic menu asset aborts preview publication
- where: internal/site/build.go:216 (previewJob.run)
- scenario: An each row's asset expression yields "logo-unset" for a state with no matching PNG. The schema says that row draws without an icon. The preview runtime serializes the asset name, the figure emits an image URL, and the final link check aborts the site build for the missing PNG.
- evidence: read
- severity: medium
- fix: internal/site/figure/figure.go
- size: function
- cause: figure rendering assumes every runtime asset name has a file
- confidence: sure

## Files read
internal/site/build.go
internal/site/fences.go
internal/site/load.go
internal/site/nav.go
internal/site/render.go

<!-- done: 14 findings, files read: 5 -->
