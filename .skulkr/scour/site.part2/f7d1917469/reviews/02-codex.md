## Broken relative links to unpublished files escape the site link check
- where: internal/site/render.go:160 (rewrite)
- scenario: Move the design document linked from the schema introduction and leave the old link in place. The builder turns the missing relative path into an absolute GitHub URL, which checkLinks skips. The published link leads to a 404, and the build should identify the missing source target locally.
- evidence: read
- severity: medium
- fix: 
- size: function
- cause: unchecked GitHub fallback
- confidence: sure

## Publishing one schema section twice passes the publication check
- where: internal/site/load.go:153 (checkSchemaIsPublished)
- scenario: While adding a sidebar route, copy the watch entry to a second URL and leave Schema set to "watch". Both pages publish the same content, and links from other source files to `schema.md#watch` then have two targets. Load should reject the duplicate route to the section when checking the nav.
- evidence: read
- severity: low
- fix: 
- size: function
- cause: publication counts collapsed into a boolean
- confidence: sure

## A directory called index.html satisfies a directory link
- where: internal/site/links.go:150 (tree.serves)
- scenario: A raw HTML link points to `guide/` in a build tree that holds `guide/index.html/banner.png` and no guide page. The directory lookup accepts the directory named `index.html` as the response file, so the checker approves a link with no index document.
- evidence: read
- severity: low
- fix: 
- size: line
- cause: index lookup checks existence without checking entry kind
- confidence: sure

## Markdown escapes in destinations can make existing images fail the build
- where: internal/site/render.go:113 (rewriteLinks)
- scenario: Add `![Health chart](health&#32;chart.png)` beside an existing file named `health chart.png`. Goldmark ordinarily resolves the character reference when rendering the image. The rewrite instead parses its raw destination, treats the hash as a fragment delimiter, and queues a nonexistent file named `health&`. The same ordering can corrupt escaped link destinations.
- evidence: read
- severity: medium
- fix:
- size: function
- cause: URL parsing precedes Markdown destination decoding
- confidence: sure

## Splitting the schema loses the source's numbered heading fragments
- where: internal/site/load.go:139 (parseFrom)
- scenario: Add a `### Example` under Watch and another under Menu. A link in a guide to `../schema.md#example-1` names the second heading in the whole source. Each section is reparsed with a fresh Goldmark heading ID registry, so both headings become `example`. The original fragment is left on the schema introduction link and the build fails instead of sending readers to the Menu example.
- evidence: read
- severity: medium
- fix: internal/site/render.go
- size: design
- cause: per-section heading IDs discard source fragment identity
- confidence: sure

## Raw HTML links and anchors cannot follow a schema section to its new page
- where: internal/site/render.go:107 (rewriteLinks)
- scenario: Write `<a href="#shape">Shape</a>` under App in the schema, for example to use HTML attributes on the link. The whole Markdown document links to the Shape heading, but the site emits the raw link on the App page without rewriting it to Watch. Conversely, a Markdown link to a custom `<span id="watch-example">` under Watch cannot find it from App because the anchor index only includes Markdown headings. Both valid source links fail the built-site check.
- evidence: read
- severity: low
- fix: internal/site/load.go
- size: design
- cause: link rewriting and anchor indexing only consider Markdown nodes
- confidence: sure

## The link checker rejects working links to legacy named anchors
- where: internal/site/links.go:97 (readPage)
- scenario: Preserve an old bookmark by adding `<a name="old-install"></a>` to the install guide and link to `#old-install` from that page. Browsers jump to the named anchor, but the checker records only id attributes and fails the build.
- evidence: read
- severity: low
- fix:
- size: line
- cause: fragment target collection ignores anchor names
- confidence: sure

## Two nav entries can silently overwrite each other's page
- where: internal/site/load.go:34 (Load)
- scenario: Copy the server recipe's nav entry to add another recipe and change its title and source while leaving URL as `recipes/server/`. Both entries load and render, and write emits both to the same index.html. The second replaces the first and both sidebar entries open the second. The link check sees a valid route and accepts the build. Load should flag the duplicate output path.
- evidence: read
- severity: medium
- fix:
- size: function
- cause: no uniqueness check for page output paths
- confidence: sure

## Files read

internal/site/links.go
internal/site/load.go
internal/site/nav.go
internal/site/render.go

<!-- done: 8 findings, files read: 4 -->
