## Splitting the schema loses the original fragment for later headings with the same name
- where: internal/site/load.go:50 (Load)
- scenario: Add a `### Examples` heading under both app and watch, then link from the guide to `../schema.md#examples-1`, the second heading in the unsplit document. Each slice gets a fresh heading-ID context, so both pages publish `#examples` and neither is indexed under `#examples-1`. The link falls back to the schema intro with the missing fragment and the site build fails. The valid source link should land on the watch page's Examples heading.
- evidence: read
- severity: medium
- fix: internal/site/render.go
- size: design
- cause: source fragment lookup indexed only by independently generated output heading IDs
- confidence: sure

## The link check accepts directories where an index file is required
- where: internal/site/links.go:148 (tree.serves)
- scenario: A staged site contains `docs/art/index.html/example.png`, where `index.html` is a directory, and a page links to `docs/art/`. The directory index lookup sees that the name `docs/art/index.html` exists and accepts the link. It should reject it because there is no index file to serve.
- evidence: read
- severity: low
- fix: —
- size: line
- cause: directory index lookup ignores entry type
- confidence: sure

## A typo in a link to a repository file can pass the site build
- where: internal/site/render.go:160 (Site.rewrite)
- scenario: In the schema's existing link to the shipped template, mistype `service.yaml` as `servcie.yaml`. Since that repository path has no site page, the rewrite emits an absolute GitHub blob URL. The link checker skips that URL and the build succeeds, leaving readers a 404. A relative reference to a missing repository file should fail the build.
- evidence: read
- severity: medium
- fix: —
- size: function
- cause: GitHub fallback assumes every unresolved relative file exists
- confidence: sure

## Markdown image paths containing character references are copied under the wrong filename
- where: internal/site/render.go:166 (Site.publishImage)
- scenario: Add `![Before and after](art/before&amp;after.png)` to a guide with `art/before&after.png` beside it. Goldmark's normal image renderer resolves the entity to an ampersand. The asset queue uses the raw destination before that step and the build tries to read the literal filename `before&amp;after.png`, failing despite the referenced image existing.
- evidence: read
- severity: low
- fix: —
- size: function
- cause: asset lookup happens before Markdown destination decoding
- confidence: sure

## Raw HTML images bypass asset publishing
- where: internal/site/render.go:112 (Site.rewriteLinks)
- scenario: A guide uses `<img src="art/menu.png" width="320" alt="Menu">` to size a screenshot kept beside its Markdown in `docs/guide/art/`. Goldmark emits the tag as written, but the site builder never queues the screenshot to copy or adjusts the URL to where it is published. The post-build check rejects the page even though its source image exists. The equivalent Markdown image publishes successfully.
- evidence: read
- severity: medium
- fix: —
- size: function
- cause: asset rewrite only visits Markdown image nodes
- confidence: sure

## The link checker rejects valid named HTML anchors
- where: internal/site/links.go:97 (readPage)
- scenario: Add `<a name="old-install"></a>` to retain a bookmark after renaming a guide heading, and link to `#old-install`. The HTML survives rendering and browsers recognize the named anchor, but the tokenizer's target map records only IDs, so the build fails with `no such heading`.
- evidence: read
- severity: low
- fix: —
- size: function
- cause: fragment target extraction omits anchor name attributes
- confidence: sure

## The link checker rejects uppercase forms of the top-of-page fragment
- where: internal/site/links.go:61 (checkLinks)
- scenario: Add a Back to top link with destination `#TOP` to a page that has no heading with that ID. Browsers recognize the special fragment case-insensitively, but the check only exempts lowercase `top` and fails the build.
- evidence: read
- severity: low
- fix: —
- size: line
- cause: case-sensitive comparison for the HTML top fragment
- confidence: sure

## A duplicate nav entry can replace an entire schema page without failing the build
- where: internal/site/load.go:40 (Load)
- scenario: When adding a page for a new schema section, copy the app nav entry and change its source section and label but leave its URL as `menubar/app/`. Both sections now count as published. The writer writes both to the same `index.html`, so the later section overwrites app. If neither page has links to headings absent from the surviving page, the checker accepts both sidebar entries pointing to the same content. Loading should reject the duplicate output path.
- evidence: read
- severity: medium
- fix: —
- size: function
- cause: navigation entries are never checked for unique output paths
- confidence: sure

## Files read

internal/site/links.go
internal/site/load.go
internal/site/nav.go
internal/site/render.go

<!-- done: 8 findings, files read: 4 -->
