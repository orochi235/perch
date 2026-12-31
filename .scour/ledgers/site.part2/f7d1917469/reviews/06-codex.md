## A typo in a repository-relative Markdown link passes the site build
- where: internal/site/render.go:160 (Site.rewrite)
- scenario: Change the schema's existing link to `../internal/spec/template/shipped/service.yaml` to `../internal/spec/template/shipped/services.yaml`. The site build succeeds and publishes a GitHub link to a nonexistent file. It should flag the missing local target before publishing.
- evidence: read
- severity: medium
- fix:
- size: function
- cause: the GitHub fallback converts unchecked local paths to external URLs before link validation
- confidence: sure

## Markdown image paths containing an HTML entity are copied from the wrong filename
- where: internal/site/render.go:170 (Site.publishImage)
- scenario: Add `![Status](../art/Build&amp;Test.png)` to a guide page with `docs/art/Build&Test.png` present. Goldmark resolves the entity when rendering URLs, but the asset queue asks writeAssets to copy `docs/art/Build&amp;Test.png`. The site build fails instead of publishing the image that the Markdown names.
- evidence: read
- severity: low
- fix:
- size: function
- cause: the rewrite pass resolves paths before applying Markdown URL escaping and entity resolution
- confidence: sure

## The link checker rejects working links to named HTML anchors
- where: internal/site/links.go:97 (readPage)
- scenario: A guide page containing `<a name="compatibility"></a>` and `[Compatibility](#compatibility)` works in a browser, but the site build reports no such heading because only IDs are indexed.
- evidence: read
- severity: low
- fix:
- size: function
- cause: fragment validation omits legacy named anchors
- confidence: sure

## Links to explicit HTML IDs fail when the schema section moves to its own page
- where: internal/site/render.go:65 (Page.parse)
- scenario: Add `<a id="legacy-install"></a>` in the schema's app section and link to it with `[Installation](#legacy-install)` from the schema introduction. The link works in the unsplit document. The site writes the ID on the app page but leaves the link pointing into the introduction, so checkLinks fails the build instead of the rewrite sending the link to the app page.
- evidence: read
- severity: low
- fix:
- size: function
- cause: the rewrite index includes Markdown headings only, while the rendered pages also contain raw HTML IDs
- confidence: sure

## Two navigation entries can silently publish to the same page
- where: internal/site/load.go:35 (Load)
- scenario: Add a recipe by copying the Homebrew entry in nav.go and changing the title and source while accidentally leaving `recipes/brew/` as its URL. Both entries load and render, then the later entry overwrites the earlier one's index.html. Both sidebar links resolve to that one file and pass the link checker. The build should report the conflicting route.
- evidence: read
- severity: medium
- fix:
- size: function
- cause: navigation output paths are accepted without a uniqueness check
- confidence: sure

## Files read
internal/site/links.go
internal/site/load.go
internal/site/nav.go
internal/site/render.go

<!-- done: 5 findings, files read: 4 -->
