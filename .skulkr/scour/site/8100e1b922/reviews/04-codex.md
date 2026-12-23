## Empty YAML examples bypass spec validation
- where: internal/site/build.go:113 (Site.render)
- scenario: An empty `yaml` fence in the reference sets block.yaml to the empty string. The renderer takes the generic code path, emits an empty code block, and ignores any attached states. An empty menubar.yaml should fail the build as an invalid spec.
- evidence: read
- severity: medium
- fix: internal/site/fences.go
- size: line
- cause: empty body doubles as the absence of a YAML fence
- confidence: sure

## YAML fences inside Markdown lists can evade example validation
- where: internal/site/fences.go:135 (fenceRun)
- scenario: A guide puts a YAML example inside a numbered step with four spaces before each fence. Goldmark recognizes the fences within the list, but the scanner rejects their indentation. As a result even an invalid menubar example goes straight to ordinary Markdown rendering and the site build succeeds.
- evidence: read
- severity: medium
- fix: internal/site/render.go, internal/site/load.go
- size: design
- cause: fence detection uses absolute indentation without Markdown container context
- confidence: sure

## Fence diagnostics point one line past the opening fence
- where: internal/site/fences.go:53 (extractFences)
- scenario: A bad example beginning on source line 10 is reported at line 11. The same offset affects invalid state fences, including on split reference pages, because both callers already supply a one-based starting line.
- evidence: read
- severity: low
- fix:
- size: line
- cause: an extra one is added to the one-based source base
- confidence: sure

## Duplicate section slugs silently drop reference content
- where: internal/site/load.go:156 (Site.checkSchemaIsPublished)
- scenario: An editor adds another top-level `## Icons` section while reorganizing the schema. The coverage check treats both sections as published because they share a slug, while schemaSection returns only the first. The second section should be published or cause a build error.
- evidence: read
- severity: medium
- fix:
- size: function
- cause: section coverage checks slug membership without checking uniqueness
- confidence: sure

## Rewritten links to local pages lose their query string
- where: internal/site/render.go:103 (Site.rewrite)
- scenario: A guide link to `install.md?from=overview#signing-and-why-a-rebuild-can-lose-a-permission` is rewritten to the right page and heading with the query removed. The same loss happens for whole-page links. Rewriting the path should preserve the query.
- evidence: read
- severity: low
- fix:
- size: function
- cause: local rewrite branches reconstruct only the path and fragment
- confidence: sure

## Artwork vanishes when the checkout path contains brackets
- where: internal/site/build.go:412 (Site.writeAssets)
- scenario: Build with `-C '/tmp/perch [work]'`. CheckIcons finds the recipe PNGs through files.WithExt, but writeAssets interprets the checkout's brackets as a glob character class and can find no PNGs. The resulting artwork URLs fail link checking. darkArt uses the same pattern and loses the dark variants.
- evidence: read
- severity: medium
- fix:
- size: function
- cause: filesystem directory names are interpolated into glob patterns
- confidence: sure

## The output check accepts and deletes hand-written sites
- where: internal/site/build.go:88 (checkReplaceable)
- scenario: A developer tries the site generator with `-o` pointing to a directory containing their hand-written index.html, site.css and other pages. The two common filenames pass the check. A successful build moves the whole directory into temporary storage and deletes it, despite the promise to replace only previous builds.
- evidence: read
- severity: high
- fix:
- size: design
- cause: generic web filenames are treated as a build ownership marker
- confidence: sure

## Rebuilding a served site briefly removes its output directory
- where: internal/site/build.go:66 (Site.publish)
- scenario: Leave `go run ./cmd/site -serve :8080` running and rebuild into the same output directory in another terminal. A request arriving after the old directory is renamed and before the new one is installed gets a 404. If the rebuild process is interrupted between those renames, the output path stays absent.
- evidence: read
- severity: medium
- fix:
- size: design
- cause: publication removes the live name before installing its replacement
- confidence: sure

## Failed rollback can delete the previous site's only copy
- where: internal/site/build.go:69 (Site.publish)
- scenario: Two rebuilds target the same served directory. A moves the live site aside and B installs its staged site into the vacant path. A's install and rollback both fail because B's output directory is nonempty. A ignores the rollback failure and deletes its temporary directory containing the original site.
- evidence: read
- severity: medium
- fix:
- size: design
- cause: publishers can interleave and cleanup proceeds after a failed restore
- confidence: sure

## Link checking misses ordinary HTML attribute syntax
- where: internal/site/build.go:432 (checkLinks)
- scenario: A guide includes raw HTML such as `<a href='missing.html'>Details</a>`. The Markdown renderer preserves it and the browser follows it, but the checker only scans double-quoted attributes, so the broken link ships. Conversely, the pattern matches `data-src="placeholder.png"` as a real URL and can reject an otherwise valid page.
- evidence: read
- severity: medium
- fix:
- size: function
- cause: raw-text attribute patterns do not follow HTML parsing
- confidence: sure

## Markdown reference definitions stop working across schema sections
- where: internal/site/load.go:100 (schemaSection)
- scenario: A schema editor uses `[Install][install-guide]` in App and puts `[install-guide]: guide/install.md` at the bottom of the reference, as is common for Markdown reference links. GitHub resolves the link in the complete document. The published App page shows literal bracketed text because the parser only receives the App slice, and the link checker sees no link to validate.
- evidence: read
- severity: medium
- fix: internal/site/render.go
- size: design
- cause: splitting the source before parsing drops document-wide link definitions
- confidence: sure

## Valid tab-separated schema headings bypass section coverage
- where: internal/site/load.go:113 (sectionStarts)
- scenario: An editor changes the space after the hashes of a new second-level heading to a tab. Goldmark and GitHub still render it as a level-two heading, but the site folds its content into the previous page and never requires a nav entry for it.
- evidence: read
- severity: low
- fix:
- size: function
- cause: section discovery tests a literal space instead of Markdown heading syntax
- confidence: sure

## Relative SVG image URLs lose their view fragment
- where: internal/site/render.go:138 (Site.publishImage)
- scenario: A guide includes `![Menu](assets/diagram.svg#menu)` to show a named SVG view. The asset is copied correctly, but the emitted URL drops the fragment, so the browser shows the SVG's default view.
- evidence: read
- severity: low
- fix:
- size: line
- cause: image publication rebuilds the URL from its path alone
- confidence: sure

## A missing dynamic asset breaks the site even though the app omits the icon
- where: internal/site/build.go:217 (previewJob.run)
- scenario: A recipe uses `icon: {asset: "{{it.icon}}"}` and a state supplies a valid asset name for which there is no PNG. The schema explicitly says a dynamic name without a file draws no icon, and the runtime returns no image when bundle lookup fails. The preview instead emits an image URL for the absent PNG and checkLinks rejects the site.
- evidence: read
- severity: medium
- fix: internal/site/figure/figure.go
- size: function
- cause: preview rendering assumes a resolved asset name has a corresponding file
- confidence: sure

## Commented-out YAML examples still run through validation
- where: internal/site/fences.go:47 (extractFences)
- scenario: A documentation author wraps an unfinished YAML example in a multiline HTML comment. The fence scanner runs before Markdown identifies the comment, extracts the hidden example and tries to build it. An invalid example that should be invisible blocks publication.
- evidence: read
- severity: medium
- fix: internal/site/render.go, internal/site/load.go
- size: design
- cause: fence detection ignores Markdown HTML block context
- confidence: sure

## Files read

internal/site/build.go
internal/site/fences.go
internal/site/load.go
internal/site/nav.go
internal/site/render.go

<!-- done: 15 findings, files read: 5 -->
