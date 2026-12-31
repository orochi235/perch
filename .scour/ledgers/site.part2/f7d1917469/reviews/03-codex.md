## A mistyped repository link passes the site build and leads to a GitHub 404
- where: internal/site/render.go:160 (Site.rewrite)
- scenario: Change the schema's service template link from `../internal/spec/template/shipped/service.yaml` to `../internal/spec/template/shipped/services.yaml`. The renderer emits a GitHub blob URL without checking the checkout for the target, and checkLinks skips it because it has a scheme and host. The build publishes the broken link instead of identifying the typo.
- evidence: read
- severity: medium
- fix: internal/site/site_test.go
- size: function
- cause: unchecked GitHub fallback
- confidence: sure

## Markdown escapes are resolved after local links and images have already been routed
- where: internal/site/render.go:114 (Site.rewriteLinks)
- scenario: Write `[Watch](../schema.md&num;watch)` in `docs/guide/overview.md`. Goldmark resolves `&num;` to the fragment delimiter when rendering a destination. The rewriter passes the raw destination to url.Parse first, treating `&num;watch` as part of a filename and sending the link through the GitHub fallback instead of reaching the site's Watch page. An image path containing an entity for a character in its filename can likewise fail asset copying before Goldmark renders its URL.
- evidence: read
- severity: low
- fix: internal/site/site_test.go
- size: function
- cause: routing uses unnormalized Markdown destinations
- confidence: sure

## Splitting the schema loses numbered anchors from the full document
- where: internal/site/load.go:54 (Load)
- scenario: Add a `### Defaults` heading under both App and Watch, then link from a guide to `../schema.md#defaults-1` for the second one. The full Markdown document has a distinct numbered anchor for Watch, but each split page runs a fresh ID allocator and calls its heading `defaults`. The index has no entry for `defaults-1`, so rewrite sends the reader to the schema intro with that fragment and checkLinks rejects the build. The numbered source anchor should resolve to the Watch page's heading.
- evidence: read
- severity: medium
- fix: internal/site/render.go, internal/site/site_test.go
- size: design
- cause: source heading IDs discarded during section parsing
- confidence: sure

## Two navbar entries can silently publish to the same output page
- where: internal/site/load.go:35 (Load)
- scenario: Copy the Jobs recipe's nav entry to add a different recipe, updating its title and source but leaving its URL as `recipes/jobs/`. Both entries load. Site.write writes both to the same index.html, with the later entry overwriting Jobs, and checkLinks accepts both sidebar links because the path exists. Loading should fail with both entries identified before the first page is lost.
- evidence: read
- severity: medium
- fix: internal/site/site_test.go
- size: function
- cause: unchecked duplicate output paths
- confidence: sure

## The link check rejects valid named anchors in raw HTML
- where: internal/site/links.go:97 (readPage)
- scenario: Preserve an old documentation bookmark with `<a name="old-install"></a>` and add a link to `#old-install` on that page. A browser scrolls to the named anchor, but the checker records only id attributes and fails the build with no such heading.
- evidence: read
- severity: low
- fix: internal/site/site_test.go
- size: function
- cause: HTML fragment lookup ignores legacy anchor names
- confidence: sure

## The link check rejects valid text fragment links
- where: internal/site/links.go:62 (checkLinks)
- scenario: Add a raw HTML link to `#launchagents:~:text=launchd` on the Builtins page to point to text under the heading. Browsers that support text fragments treat the portion after `:~:` as a directive. The checker instead looks for the entire string as an element ID and fails the build even though the heading exists.
- evidence: read
- severity: low
- fix: internal/site/site_test.go
- size: line
- cause: fragment directives included in element ID lookup
- confidence: sure

## Broken video poster URLs pass the link check
- where: internal/site/links.go:93 (readPage)
- scenario: Add a raw HTML screencast with a valid local video src and a misspelled relative poster URL. The browser requests the missing image, but the build checks the video alone and publishes it without its poster.
- evidence: read
- severity: low
- fix: internal/site/site_test.go
- size: line
- cause: poster omitted from URL attributes
- confidence: sure

## Raw HTML anchors in other schema sections cannot be linked from Markdown
- where: internal/site/load.go:52 (Load)
- scenario: Keep a renamed heading's old bookmark by adding `<a id="old-tint"></a>` in the Icons section, then link to `#old-tint` from the App section. The link works in the unsplit schema, and the generated Icons page still contains the anchor. Load indexes only parsed headings, so rewrite leaves the fragment on the App page and checkLinks rejects the build.
- evidence: read
- severity: low
- fix: internal/site/render.go, internal/site/site_test.go
- size: function
- cause: source link index excludes IDs in raw HTML
- confidence: sure

## Files read

internal/site/links.go
internal/site/load.go
internal/site/nav.go
internal/site/render.go

<!-- done: 8 findings, files read: 4 -->
