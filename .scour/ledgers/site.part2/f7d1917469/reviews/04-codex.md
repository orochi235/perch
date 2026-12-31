## Broken links to unpublished repository files pass the site build
- where: internal/site/render.go:160 (Site.rewrite)
- scenario: In the existing schema link for `service.yaml`, mistype the destination as `../internal/spec/template/shipped/servcie.yaml`. With no published page or heading to match, the build emits a GitHub blob URL. The link checker skips it because it has a host, so the build succeeds and readers get a 404.
- evidence: read
- severity: medium
- fix: same file
- size: function
- cause: unchecked repository fallback
- confidence: sure

## Splitting the schema drops numbered fragments for repeated headings
- where: internal/site/load.go:51 (Load)
- scenario: Add a `### Examples` heading to both the watch and menu sections, then link from a guide to `../schema.md#examples-1` for the second heading. In the full source the second heading gets the numbered ID. Each split page gets a fresh parser context, so both headings render as `examples`, and the site rewrites the guide's link to the schema intro where `examples-1` fails validation.
- evidence: read
- severity: medium
- fix: internal/site/render.go
- size: design
- cause: fragment index only uses IDs from the split parses
- confidence: sure

## Markdown entities in local image filenames are resolved after the file lookup
- where: internal/site/render.go:166 (Site.publishImage)
- scenario: Add `docs/guide/art/Before & After.png` and refer to it with `![Menu](<art/Before &amp; After.png>)` in the install guide. The lookup queues a file named `Before &amp; After.png`, while Goldmark resolves the entity for the rendered URL. The build fails copying an image that exists and displays with standard Markdown rendering.
- evidence: read
- severity: medium
- fix: same file
- size: function
- cause: URL rewriting precedes Markdown destination decoding
- confidence: sure

## Two nav entries with the same output URL silently overwrite a page
- where: internal/site/load.go:35 (Load)
- scenario: When adding a guide page by copying the Install entry in `nav.go`, update its title and source but leave `guide/install/` as its URL. Both pages load and write to the same `index.html`. With no links into the overwritten page's own headings, the build publishes both sidebar entries pointing to the last page written.
- evidence: read
- severity: medium
- fix: same file
- size: function
- cause: output path collisions are unchecked during nav loading
- confidence: sure

## The link check rejects valid legacy HTML anchors and mixed-case top fragments
- where: internal/site/links.go:62 (checkLinks)
- scenario: Raw HTML in a guide links to `#details` beside an `<a name="details"></a>`, or links to `#Top` to return to the start. Browsers support both, but the checker only collects `id` and special-cases lowercase `top`, so the site build fails.
- evidence: read
- severity: low
- fix: same file
- size: function
- cause: incomplete HTML fragment resolution
- confidence: sure

## Files read

internal/site/links.go
internal/site/load.go
internal/site/nav.go
internal/site/render.go

<!-- done: 5 findings, files read: 4 -->
