## An empty YAML example bypasses menubar validation
- where: internal/site/fences.go:57 (extractFences)
- scenario: A docs author leaves a bare YAML fence empty, with or without a following state fence. The site emits an empty generic code block and discards the states, although the example lacks the required app block and should fail the build.
- evidence: read
- severity: medium
- fix: internal/site/build.go
- size: function
- cause: block kind inferred from nonempty body
- confidence: sure

## YAML examples inside Markdown lists bypass validation
- where: internal/site/fences.go:136 (fenceRun)
- scenario: Under an ordered list item starting with “1.  ”, a docs author indents a YAML example by four spaces. Goldmark recognizes the list's nested fence, but the extractor leaves it untouched, so a malformed menubar example publishes without validation and attached states cannot generate a preview.
- evidence: read
- severity: medium
- size: design
- cause: fence scanning ignores container indentation
- confidence: sure

## A second schema section with the same slug is silently omitted
- where: internal/site/load.go:96 (schemaSection)
- scenario: A docs author accidentally adds a second top-level App section. The App page uses the first match, while the publication check accepts both heading occurrences because their shared slug has a page.
- evidence: read
- severity: medium
- size: function
- cause: section coverage tracked by slug only
- confidence: sure

## Published Markdown links lose their query parameters
- where: internal/site/render.go:100 (rewrite)
- scenario: A link to schema.md?mode=print#watch resolves to the Watch page and heading, but the generated URL drops mode=print. A Markdown link that falls back to GitHub keeps its query.
- evidence: read
- severity: low
- size: function
- cause: internal destinations rebuilt from path and fragment alone
- confidence: sure

## An unrelated static site passes the output deletion guard
- where: internal/site/build.go:89 (checkReplaceable)
- scenario: A maintainer mistypes -o to name an existing unrelated static site with index.html, site.css, and hand-authored content. The guard accepts it and publish removes the entire old directory on success.
- evidence: read
- severity: high
- size: design
- cause: common filenames used as build ownership proof
- confidence: sure

## Rebuilding temporarily removes the site from a running server
- where: internal/site/build.go:66 (publish)
- scenario: A maintainer rebuilds the docs while a previous -serve process is serving the output directory. A request arriving after the first rename and before the second receives a 404, even though both builds have the requested page.
- evidence: read
- severity: medium
- size: design
- cause: output replacement uses separate renames without coordination
- confidence: sure

## The link check misses single-quoted HTML links
- where: internal/site/build.go:432 (checkLinks)
- scenario: A docs author adds a raw HTML anchor with href='gone.html'. The Markdown renderer passes the anchor through and the browser follows it, but the checker matches only double quotes and the broken link publishes.
- evidence: read
- severity: medium
- size: function
- cause: link extraction assumes one attribute syntax
- confidence: sure

## Data attributes are mistaken for links
- where: internal/site/build.go:432 (checkLinks)
- scenario: A raw HTML example uses a data-src="placeholder.png" attribute as metadata with no browser request for that path. The regex matches the src suffix and refuses the site when the file is absent.
- evidence: read
- severity: low
- size: function
- cause: attribute matching has no name boundary
- confidence: sure

## Root-relative browser links are checked as page-relative paths
- where: internal/site/build.go:496 (resolve)
- scenario: When using -serve, raw HTML on the App page links to /guide/install/. The browser visits the site's Install page, while Go's path join checks menubar/app/guide/install/index.html and fails the build.
- evidence: read
- severity: medium
- size: function
- cause: leading slash ignored when selecting the resolution base
- confidence: sure

## A later placeholder can be substituted into an earlier code example
- where: internal/site/render.go:59 (renderMarkdown)
- scenario: A raw HTML example or an earlier fence's generated HTML contains the literal comment matching a later placeholder before the later fence's position. Sequential replacement searches all generated HTML from the beginning, can consume that earlier occurrence, and leaves the real later fence as an invisible comment.
- evidence: read
- severity: low
- fix: internal/site/fences.go
- size: function
- cause: placeholder substitution has no collision protection
- confidence: sure

## HTML blocks can hide real schema sections from publication
- where: internal/site/load.go:110 (sectionStarts)
- scenario: A docs maintainer puts a literal line of Markdown beginning with a fence marker in a multiline HTML comment before the Watch section. Goldmark treats it as comment text, but the section scanner treats it as a real opener and can hide Watch up to the next compatible closing marker, making Load fail to find that section.
- evidence: read
- severity: low
- fix: internal/site/fences.go
- size: design
- cause: section scanning ignores Markdown HTML block context
- confidence: sure

## Checkout paths containing brackets can drop preview artwork
- where: internal/site/build.go:378 (darkArt), internal/site/build.go:415 (writeAssets)
- scenario: A maintainer builds with -C pointing at a checkout under a directory named “perch [local]”. Icon validation reads the literal path, but both globs interpret the brackets as a character class, so the site loses dark variants and skips copying the PNGs. A preview referencing the missing PNG then fails link validation.
- evidence: read
- severity: medium
- size: function
- cause: literal directory interpolated into glob pattern
- confidence: sure

## Files read

internal/site/build.go
internal/site/fences.go
internal/site/load.go
internal/site/nav.go
internal/site/render.go

<!-- done: 12 findings, files read: 5 -->
