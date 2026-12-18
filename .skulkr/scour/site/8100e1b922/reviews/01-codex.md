## Each site build leaks its temporary perch executable
- where: internal/site/build.go:161 (Site.perch)
- scenario: Run the normal site build repeatedly. The commands page builds a perch executable in a new temporary directory each time, and neither successful builds nor failed builds remove that directory.
- evidence: read
- severity: medium
- size: function
- cause: missing temporary-directory cleanup
- confidence: sure

## A misspelled help command publishes a CLI error as documentation
- where: internal/site/build.go:150 (Site.help)
- scenario: Change the commands page's help fence from `help build` to `help buidl`. The CLI prints its unknown-command diagnostic and exits unsuccessfully. The site treats the nonempty diagnostic as valid help and publishes it instead of failing the build.
- evidence: read
- severity: medium
- fix: cmd/perch/main.go
- size: function
- cause: the site discards status and the CLI gives legitimate subcommand help the usage-error exit status
- confidence: sure

## Building into the source directory deletes the source checkout
- where: internal/site/build.go:203 (Site.write)
- scenario: Pass the checkout's absolute path to the site command's `-o` flag. After rendering, the writer recursively removes the checkout, including its source and any uncommitted edits, then emits the site into that location.
- evidence: read
- severity: high
- size: function
- cause: output deletion without checking its relationship to the source
- confidence: sure

## A failing link check replaces a previously working site with the failed build
- where: internal/site/build.go:33 (Build)
- scenario: Build a valid site, then add a raw HTML link to a nonexistent local page and rebuild to the same directory. Build reports the broken link after deleting and replacing the prior site, so a server already serving that directory now serves the broken version.
- evidence: read
- severity: medium
- size: design
- cause: publishing before validation
- confidence: sure

## Four-backtick examples close early when their sample contains a triple-backtick fence
- where: internal/site/fences.go:100 (fenceBody)
- scenario: A guide author puts a triple-backtick YAML example inside a four-backtick Markdown sample to show how to write a fence. The first inner backticks end the outer sample and the remaining lines are interpreted as prose or new fences.
- evidence: read
- severity: medium
- fix: internal/site/load.go
- size: function
- cause: closing fence matched without the opening fence length
- confidence: sure

## A code comment can cut a reference page in half
- where: internal/site/load.go:97 (schemaSection)
- scenario: Add the line `## Running locally` as a YAML comment inside a fenced example in a reference section. The section stops at the comment despite the publication check correctly ignoring it, losing the rest of that example and section from the page.
- evidence: read
- severity: medium
- size: function
- cause: section slicing ignores fence state
- confidence: sure

## Broken heading links can pass the site build
- where: internal/site/build.go:316 (checkLinks)
- scenario: Rename the Install guide's signing heading without updating the app reference's Signing link. The rewrite falls back to the Install landing page and drops the fragment. A same-source link with a missing fragment instead keeps it, but the checker skips fragment-only links and strips fragments from other links. Both cases pass the build and leave readers at the wrong place.
- evidence: read
- severity: medium
- fix: internal/site/render.go
- size: design
- cause: links validated only at file granularity
- confidence: sure

## Links to unpublished Markdown files lose their target heading
- where: internal/site/render.go:87 (Site.rewrite)
- scenario: Refine the schema introduction's link to the design document by adding a valid heading fragment. The generated GitHub link still opens the top of the design file because the fallback omits the fragment.
- evidence: read
- severity: low
- size: line
- cause: fallback assembled from the path alone
- confidence: sure

## The preview cache keeps obsolete binaries indefinitely
- where: internal/site/build.go:82 (runPreviews)
- scenario: Rebuild the documentation after each change to an emitted Swift runtime file. Each revision changes the preview source hashes and creates a new set of executables in the persistent user cache. Neither the site nor the renderer expires or bounds those entries.
- evidence: read
- severity: medium
- fix: internal/preview/preview.go
- size: design
- cause: persistent content-addressed cache without eviction
- confidence: sure

## Preview errors cite section-relative lines as schema file lines
- where: internal/site/build.go:110 (previewJob.run)
- scenario: Put an invalid CEL expression in a state-backed example under Icons. The diagnostic names docs/schema.md but uses the fence line counted from the start of Icons, so opening the reported line lands near the beginning of the file. A bad sample state also gets the enclosing YAML's location instead of its own fence's location.
- evidence: read
- severity: low
- fix: internal/site/load.go, internal/site/fences.go
- size: design
- cause: source offsets and state fence positions discarded
- confidence: sure

## An ordinary fence can be consumed as preview state
- where: internal/site/fences.go:76 (collectStates)
- scenario: Follow a YAML example with a fenced `statement` block. The collector interprets it as a state named `ment`, so the code block disappears into preview generation and can fail the build with a state-parsing error.
- evidence: read
- severity: low
- size: line
- cause: prefix match without a token boundary
- confidence: sure

## The same heading in two reference sections redirects local links to the later section
- where: internal/site/load.go:48 (Load)
- scenario: Add a Usage heading under both Watch and Menu and link locally to `#usage` from the Watch section. The shared source-and-slug lookup is overwritten by Menu, so the rendered link jumps to Menu even though the Watch page contains its own Usage heading.
- evidence: read
- severity: medium
- fix: internal/site/render.go
- size: design
- cause: one global slot for headings that share a source and slug
- confidence: sure

## Links to Setext headings land at the top of the page
- where: internal/site/load.go:154 (headings)
- scenario: Add a Setext heading such as `Examples` followed by an underline in a guide, then link to `guide/first-app.md#examples` from the schema. Goldmark can assign an ID to the heading, but the loader indexes only ATX headings, so the site sends the reader to the guide's top.
- evidence: read
- severity: low
- fix: internal/site/render.go
- size: design
- cause: separate heading parser for the link index
- confidence: sure

## Files read

internal/site/build.go
internal/site/fences.go
internal/site/load.go
internal/site/nav.go
internal/site/render.go

<!-- done: 13 findings, files read: 5 -->
