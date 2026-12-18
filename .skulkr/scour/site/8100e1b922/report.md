# site: saturation

Repeated blind reviews of the area `site` (5 files, 850 lines) at the frozen commit
`8100e1b922`, with no fixes between them, from `codex`.
Each occasion is one review, or one ingested report; its findings are matched against the ledger of distinct
defects so far. Reviews stop once fewer than 1 defect per thousand lines is estimated unseen, the chance that the next occasion
finds something new falls under 20%, the next defect would cost over $1.30, or 40 occasions have run.
Stopped: the next occasion's chance of a new finding is under 20% (5.5%). The next defect should cost about $0.27. `skulkr scour report site` rewrites this file from the ledger.

## Yield by occasion

The estimates on each row are Chao2 over every occasion up to it. "Unseen" is the estimated number of defects no
occasion has found; "next-new" is the chance the next occasion's finding is one of them. "$/defect" is what every
occasion up to the row has cost, divided by the distinct defects found so far.

|   # | source | findings | new | distinct |  Q1 |  Q2 | est. total | unseen | next-new |  cost | $/defect | minutes |
|----:|--------|---------:|----:|---------:|----:|----:|-----------:|-------:|---------:|------:|---------:|--------:|
|   1 | codex  |       13 |  13 |       13 |  13 |   0 |          – |      – |        – | $0.16 |    $0.01 |     2.3 |
|   2 | codex  |       13 |   4 |       17 |   8 |   9 |       18.8 |    1.8 |     9.5% | $0.21 |    $0.02 |     2.2 |
|   3 | codex  |       15 |   2 |       19 |   5 |   6 |       20.4 |    1.4 |     5.5% | $0.24 |    $0.03 |     3.3 |

## Estimates

Chao2 over one source is a floor for what that reviewer can find: its reviews resemble each other, so it misses
the same things every time. Chapman between two sources is better while they find different kinds of defect.

| over        | estimator | occasions | distinct | est. total | unseen | next-new | overlap |
|-------------|-----------|----------:|---------:|-----------:|-------:|---------:|--------:|
| codex       | Chao2     |         3 |       19 |       20.4 |    1.4 |     5.5% |       – |
| all sources | Chao2     |         3 |       19 |        3.0 |    1.4 |     5.5% |       – |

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
