## Valid links to named HTML anchors fail the site build
- where: internal/site/links.go:95 (readPage)
- scenario: A docs page includes a raw HTML compatibility anchor `<a name="old-install"></a>` and a link to `#old-install`. Browsers still scroll to the named anchor, but the checker collects only IDs and rejects the build with “no such heading”.
- evidence: read
- severity: low
- fix: internal/site/links.go
- size: function
- cause: named anchors omitted from fragment targets
- confidence: sure

## Uppercase top fragments fail the site build
- where: internal/site/links.go:62 (checkLinks)
- scenario: A docs author writes `[Back to top](#Top)` with no heading named Top. Browsers treat the special top fragment case-insensitively, but the checker accepts only lowercase `top` and rejects the page.
- evidence: read
- severity: low
- fix: internal/site/links.go
- size: line
- cause: case-sensitive comparison for the special top fragment
- confidence: sure

## Inert template IDs can satisfy links that cannot scroll anywhere
- where: internal/site/links.go:95 (readPage)
- scenario: A docs page defines an example component with `<template><div id="example"></div></template>` and links to `#example` without ever instantiating the template. The build passes because the tokenizer records the ID, but the browser keeps template contents in a separate fragment outside the document's fragment targets.
- evidence: read
- severity: low
- fix: internal/site/links.go
- size: function
- cause: token IDs collected without document context
- confidence: sure

## Splitting the reference drops duplicate-heading fragment suffixes
- where: internal/site/load.go:138 (parseFrom)
- scenario: A docs author adds a `### Troubleshooting` heading under App and another under Watch, then links from the guide to `schema.md#troubleshooting-1`, the second heading in the full Markdown document. Each section is reparsed with fresh heading IDs, so both end up as `troubleshooting`. The rewrite misses `troubleshooting-1`, sends the reader to the reference intro, and the link check rejects the build instead of sending the reader to Watch.
- evidence: read
- severity: medium
- fix: internal/site/render.go
- size: design
- cause: source heading IDs discarded when sections are reparsed
- confidence: sure

## Wrapping a reference section heading changes its navigation key
- where: internal/site/load.go:179 (anchor)
- scenario: A docs author rewrites the existing “Files in a consuming repo” section as a setext heading with a source line break between “a” and “consuming”. It renders with the same words and spacing, but the section key becomes `files-in-aconsuming-repo`. The nav still asks for `files-in-a-consuming-repo` and Load fails.
- evidence: read
- severity: low
- fix: internal/site/load.go
- size: line
- cause: heading line breaks dropped instead of treated as spaces
- confidence: sure

## A typo in an unpublished source link slips past the link check
- where: internal/site/render.go:160 (Site.rewrite)
- scenario: An author mistypes the existing service template link in docs/schema.md as `../internal/spec/template/shipped/servcie.yaml`. The builder converts the missing path to an absolute GitHub URL, which checkLinks skips. The build passes and readers reach a 404 instead of the author getting an error for the missing repository path.
- evidence: read
- severity: medium
- fix: internal/site/render.go
- size: function
- cause: GitHub fallback skips source existence validation
- confidence: sure

## Escaped image filenames fail before Markdown escapes are resolved
- where: internal/site/render.go:170 (Site.publishImage)
- scenario: With `docs/guide/art/Light (compact).png` checked in, a guide author writes `![Preview](art/Light%20\(compact\).png)`. Goldmark leaves the backslashes in the AST destination and normally removes them when rendering the image. The publisher queues a filesystem path with literal backslashes, so writeAssets fails to read the existing image.
- evidence: read
- severity: medium
- fix: internal/site/render.go
- size: function
- cause: file lookup uses unresolved Markdown destination
- confidence: sure

## Cross-section links to raw HTML IDs stay on the wrong page
- where: internal/site/render.go:65 (Page.parse)
- scenario: A docs author adds `<a id="legacy-icons"></a>` under the Icons section and links to `#legacy-icons` from App to preserve a stable fragment while changing a heading. The raw HTML ID renders on Icons, but the rewrite index records only Markdown heading IDs, so the link stays on App and the build rejects a fragment that exists in the reference.
- evidence: read
- severity: medium
- fix: internal/site/render.go
- size: function
- cause: rewrite index excludes raw HTML IDs
- confidence: sure

## Heading links copied from GitHub fail for accented words and underscores
- where: internal/site/render.go:61 (Page.parse)
- scenario: A recipe author adds a “Café setup” heading and links to `#café-setup`, its GitHub fragment. Goldmark's ID generator drops the accented character and renders `caf-setup`, so the generated site fails its link check. An identifier heading like `CACHE_DIR` similarly gets `cache-dir` on the site and `cache_dir` on GitHub.
- evidence: read
- severity: medium
- fix: internal/site/render.go
- size: design
- cause: source and site use different heading slug rules
- confidence: sure

## Missing video poster images pass the built-site link check
- where: internal/site/links.go:90 (readPage)
- scenario: A recipe embeds a video in raw HTML with `poster="../../icons/demo.png"`, and the poster is renamed or never published. The checker can validate the video source, but ignores the poster URL. The build succeeds with a broken image request when the video first appears.
- evidence: read
- severity: low
- fix: internal/site/links.go
- size: line
- cause: poster URLs omitted from attribute scan
- confidence: sure

## Files read

internal/site/links.go
internal/site/load.go
internal/site/nav.go
internal/site/render.go

<!-- done: 10 findings, files read: 4 -->
