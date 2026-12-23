# site: saturation

Repeated blind reviews of the area `site` (5 files, 850 lines) at the frozen commit
`8100e1b922`, with no fixes between them, from `codex`.
Each occasion is one review, or one ingested report; its findings are matched against the ledger of distinct
defects so far. Reviews stop once fewer than 1 defect per thousand lines is estimated unseen, the chance that the next occasion
finds something new falls under 20%, the next defect would cost over $0.22, or 40 occasions have run.
Stopped: D20 has been found 5 times, so it goes to a spot fix first. The next defect should cost about $0.13. `skulkr scour report site` rewrites this file from the ledger.

## Yield by occasion

The estimates on each row are Chao2 over every occasion up to it. "Unseen" is the estimated number of defects no
occasion has found; "next-new" is the chance the next occasion's finding is one of them. "$/defect" is what every
occasion up to the row has cost, divided by the distinct defects found so far.

|   # | source | findings | new | distinct |  Q1 |  Q2 | est. total | unseen | next-new |  cost | $/defect | minutes |
|----:|--------|---------:|----:|---------:|----:|----:|-----------:|-------:|---------:|------:|---------:|--------:|
|   1 | codex  |       13 |  13 |       13 |  13 |   0 |          – |      – |        – | $0.16 |    $0.01 |     2.3 |
|   2 | codex  |       13 |   4 |       17 |   8 |   9 |       18.8 |    1.8 |     9.5% | $0.21 |    $0.02 |     2.2 |
|   3 | codex  |       15 |   2 |       19 |   5 |   6 |       20.4 |    1.4 |     5.5% | $0.24 |    $0.03 |     3.3 |
|   4 | codex  |       15 |  15 |       34 |  20 |   6 |       59.0 |   25.0 |    29.8% | $0.27 |    $0.03 |     1.7 |
|   5 | codex  |       12 |   4 |       38 |  16 |  14 |       45.3 |    7.3 |    16.4% | $0.20 |    $0.03 |     1.2 |
|   6 | codex  |        9 |   0 |       38 |  12 |  13 |       42.6 |    4.6 |    10.9% | $0.20 |    $0.03 |     1.0 |
|   7 | codex  |       14 |   4 |       42 |  14 |  12 |       49.0 |    7.0 |    12.0% | $0.24 |    $0.04 |     1.4 |
|   8 | codex  |       11 |   1 |       43 |  14 |  12 |       50.1 |    7.1 |    11.0% | $0.22 |    $0.04 |     1.0 |

## Estimates

Chao2 over one source is a floor for what that reviewer can find: its reviews resemble each other, so it misses
the same things every time. Chapman between two sources is better while they find different kinds of defect.

| over        | estimator | occasions | distinct | est. total | unseen | next-new | overlap |
|-------------|-----------|----------:|---------:|-----------:|-------:|---------:|--------:|
| codex       | Chao2     |         5 |       24 |       29.4 |    5.4 |    11.1% |       – |
| all sources | Chao2     |         8 |       43 |        8.0 |    7.1 |    11.0% |       – |

## Defects

Each source's column counts the occasions that found the defect.

| id  | defect                                                                                | where                                                                                      | first | codex | severity |
|-----|---------------------------------------------------------------------------------------|--------------------------------------------------------------------------------------------|------:|------:|----------|
| D1  | Each site build leaks its temporary perch executable                                  | internal/site/build.go:161 (Site.perch)                                                    |     1 |     3 | medium   |
| D2  | A misspelled help command publishes a CLI error as documentation                      | internal/site/build.go:150 (Site.help)                                                     |     1 |     3 | medium   |
| D3  | Building into the source directory deletes the source checkout                        | internal/site/build.go:203 (Site.write)                                                    |     1 |     3 | high     |
| D4  | A failing link check replaces a previously working site with the failed build         | internal/site/build.go:33 (Build)                                                          |     1 |     2 | medium   |
| D5  | Four-backtick examples close early when their sample contains a triple-backtick fence | internal/site/fences.go:100 (fenceBody)                                                    |     1 |     3 | medium   |
| D6  | A code comment can cut a reference page in half                                       | internal/site/load.go:97 (schemaSection)                                                   |     1 |     3 | medium   |
| D7  | Broken heading links can pass the site build                                          | internal/site/build.go:316 (checkLinks)                                                    |     1 |     3 | medium   |
| D8  | Links to unpublished Markdown files lose their target heading                         | internal/site/render.go:87 (Site.rewrite)                                                  |     1 |     3 | medium   |
| D9  | The preview cache keeps obsolete binaries indefinitely                                | internal/site/build.go:82 (runPreviews)                                                    |     1 |     3 | medium   |
| D10 | Preview errors cite section-relative lines as schema file lines                       | internal/site/build.go:110 (previewJob.run)                                                |     1 |     2 | low      |
| D11 | An ordinary fence can be consumed as preview state                                    | internal/site/fences.go:76 (collectStates)                                                 |     1 |     2 | low      |
| D12 | The same heading in two reference sections redirects local links to the later section | internal/site/load.go:48 (Load)                                                            |     1 |     1 | medium   |
| D13 | Links to Setext headings land at the top of the page                                  | internal/site/load.go:154 (headings)                                                       |     1 |     1 | low      |
| D14 | Link checking treats ordinary query strings as filesystem paths                       | internal/site/build.go:342 (resolve)                                                       |     2 |     2 | low      |
| D15 | Site previews cannot resolve repository-local templates                               | internal/site/build.go:111 (run)                                                           |     2 |     2 | medium   |
| D16 | State diagnostics point at the app YAML instead of the failing state                  | internal/site/build.go:119 (run)                                                           |     2 |     1 | low      |
| D17 | Relative Markdown images fail when published at a different URL                       | internal/site/render.go:55 (Transform)                                                     |     2 |     2 | medium   |
| D18 | Standalone schema fences without fixtures can publish broken app specs                | internal/site/build.go:51 (Site.render)                                                    |     3 |     1 | medium   |
| D19 | Missing static icon artwork is accepted by the preview build                          | internal/site/build.go:123 (previewJob.run), internal/site/build.go:282 (Site.writeAssets) |     3 |     1 | medium   |
| D20 | Empty YAML examples bypass spec validation                                            | internal/site/build.go:113 (Site.render)                                                   |     4 |     5 | medium   |
| D21 | YAML fences inside Markdown lists can evade example validation                        | internal/site/fences.go:135 (fenceRun)                                                     |     4 |     4 | medium   |
| D22 | Fence diagnostics point one line past the opening fence                               | internal/site/fences.go:53 (extractFences)                                                 |     4 |     4 | low      |
| D23 | Duplicate section slugs silently drop reference content                               | internal/site/load.go:156 (Site.checkSchemaIsPublished)                                    |     4 |     5 | medium   |
| D24 | Rewritten links to local pages lose their query string                                | internal/site/render.go:103 (Site.rewrite)                                                 |     4 |     5 | low      |
| D25 | Artwork vanishes when the checkout path contains brackets                             | internal/site/build.go:412 (Site.writeAssets)                                              |     4 |     2 | medium   |
| D26 | The output check accepts and deletes hand-written sites                               | internal/site/build.go:88 (checkReplaceable)                                               |     4 |     5 | high     |
| D27 | Rebuilding a served site briefly removes its output directory                         | internal/site/build.go:66 (Site.publish)                                                   |     4 |     2 | medium   |
| D28 | Failed rollback can delete the previous site's only copy                              | internal/site/build.go:69 (Site.publish)                                                   |     4 |     3 | medium   |
| D29 | Link checking misses ordinary HTML attribute syntax                                   | internal/site/build.go:432 (checkLinks)                                                    |     4 |     5 | medium   |
| D30 | Markdown reference definitions stop working across schema sections                    | internal/site/load.go:100 (schemaSection)                                                  |     4 |     1 | medium   |
| D31 | Valid tab-separated schema headings bypass section coverage                           | internal/site/load.go:113 (sectionStarts)                                                  |     4 |     2 | medium   |
| D32 | Relative SVG image URLs lose their view fragment                                      | internal/site/render.go:138 (Site.publishImage)                                            |     4 |     2 | low      |
| D33 | A missing dynamic asset breaks the site even though the app omits the icon            | internal/site/build.go:217 (previewJob.run)                                                |     4 |     2 | medium   |
| D34 | Commented-out YAML examples still run through validation                              | internal/site/fences.go:47 (extractFences)                                                 |     4 |     4 | medium   |
| D35 | The link check mistakes data attributes for links                                     | internal/site/build.go:432 (checkLinks)                                                    |     5 |     1 | low      |
| D36 | The link check resolves root-relative browser links as page-relative paths            | internal/site/build.go:496 (resolve)                                                       |     5 |     1 | medium   |
| D37 | A later placeholder can be substituted into an earlier code example                   | internal/site/render.go:59 (renderMarkdown)                                                |     5 |     1 | low      |
| D38 | HTML blocks can hide real schema sections from publication                            | internal/site/load.go:110 (sectionStarts)                                                  |     5 |     1 | low      |
| D39 | An output directory changed during rendering is deleted without being checked again   | internal/site/build.go:62 (Site.publish)                                                   |     7 |     1 | medium   |
| D40 | Links to extensionless published images fail link validation                          | internal/site/build.go:496 (resolve)                                                       |     7 |     2 | low      |
| D41 | Link checking reads text inside raw HTML as if it were a link attribute               | internal/site/build.go:432 (href)                                                          |     7 |     1 | low      |
| D42 | Link checking can accept a file outside the published tree as a valid local target    | internal/site/build.go:466 (checkLinks)                                                    |     7 |     1 | medium   |
| D43 | Markdown headings indented by up to three spaces evade schema section coverage        | internal/site/load.go:113 (sectionStarts)                                                  |     8 |     1 | low      |
