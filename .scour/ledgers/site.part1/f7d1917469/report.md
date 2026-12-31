# site.part1: saturation

Repeated blind reviews of the area `site.part1` (3 files, 672 lines) at the frozen commit
`f7d1917469`, with no fixes between them, from `codex`.
Each occasion is one review, or one ingested report; its findings are matched against the ledger of distinct
defects so far. Reviews stop once fewer than 1 defect per thousand lines is estimated unseen, the chance that the next occasion
finds something new falls under 20%, the next defect would cost over $0.26, or 40 occasions have run.
Stopped: D42 has been found 5 times, so it goes to a spot fix first. The next defect should cost about $0.25. `skulkr ledger report site.part1` rewrites this file from the ledger.

## Yield by occasion

The estimates on each row are Chao2 over every occasion up to it. "Unseen" is the estimated number of defects no
occasion has found; "next-new" is the chance the next occasion's finding is one of them. "$/defect" is what every
occasion up to the row has cost, divided by the distinct defects found so far.

|   # | source | findings | new | distinct |  Q1 |  Q2 | est. total | unseen | next-new |  cost | $/defect | minutes |
|----:|--------|---------:|----:|---------:|----:|----:|-----------:|-------:|---------:|------:|---------:|--------:|
|   1 | codex  |        4 |   4 |        3 |   3 |   0 |          – |      – |        – | $0.31 |    $0.10 |     1.6 |
|   2 | codex  |        4 |   1 |        4 |   1 |   3 |        4.1 |    0.1 |     2.0% | $0.31 |    $0.16 |     1.7 |
|   3 | codex  |        5 |   2 |        6 |   3 |   0 |        8.0 |    2.0 |    16.7% | $0.28 |    $0.15 |     1.6 |
|   4 | codex  |        5 |   2 |        8 |   5 |   0 |       15.5 |    7.5 |    25.2% | $0.30 |    $0.15 |     1.7 |
|   5 | codex  |        6 |   2 |       10 |   5 |   2 |       15.0 |    5.0 |    18.1% | $0.27 |    $0.15 |     1.7 |
|   6 | codex  |        4 |   0 |       10 |   4 |   3 |       12.2 |    2.2 |    11.8% | $0.30 |    $0.18 |     1.7 |
|   7 | codex  |        6 |   6 |       16 |  10 |   3 |       30.3 |   14.3 |    28.4% | $0.31 |    $0.13 |     2.2 |
|   8 | codex  |        5 |   4 |       20 |  13 |   4 |       38.5 |   18.5 |    32.3% | $0.28 |    $0.12 |     1.5 |
|   9 | codex  |        6 |   2 |       22 |  12 |   6 |       32.7 |   10.7 |    24.8% | $0.25 |    $0.12 |     1.6 |
|  10 | codex  |        6 |   1 |       23 |  12 |   4 |       39.2 |   16.2 |    22.8% | $0.28 |    $0.13 |     1.8 |
|  11 | codex  |        4 |   0 |       23 |  11 |   5 |       34.0 |   11.0 |    19.0% | $0.34 |    $0.14 |     2.1 |

## Estimates

Chao2 over one source is a floor for what that reviewer can find: its reviews resemble each other, so it misses
the same things every time. Chapman between two sources is better while they find different kinds of defect.

| over        | estimator | occasions | distinct | est. total | unseen | next-new | overlap |
|-------------|-----------|----------:|---------:|-----------:|-------:|---------:|--------:|
| codex       | Chao2     |         5 |       13 |       22.8 |    9.8 |    22.7% |       – |
| all sources | Chao2     |        19 |       53 |       11.0 |   12.2 |    13.8% |       – |

## Defects

Each source's column counts the occasions that found the defect.

| id  | defect                                                                                                                       | where                                                                                      | first | codex | severity |
|-----|------------------------------------------------------------------------------------------------------------------------------|--------------------------------------------------------------------------------------------|------:|------:|----------|
| D1  | Each site build leaks its temporary perch executable                                                                         | internal/site/build.go:161 (Site.perch)                                                    |     – |     0 | medium   |
| D2  | A misspelled help command publishes a CLI error as documentation                                                             | internal/site/build.go:150 (Site.help)                                                     |     – |     0 | medium   |
| D3  | Building into the source directory deletes the source checkout                                                               | internal/site/build.go:203 (Site.write)                                                    |     – |     0 | high     |
| D4  | A failing link check replaces a previously working site with the failed build                                                | internal/site/build.go:33 (Build)                                                          |     – |     0 | medium   |
| D5  | Four-backtick examples close early when their sample contains a triple-backtick fence                                        | internal/site/fences.go:100 (fenceBody)                                                    |     – |     0 | medium   |
| D6  | Broken heading links can pass the site build                                                                                 | internal/site/build.go:316 (checkLinks)                                                    |     – |     0 | medium   |
| D7  | The preview cache keeps obsolete binaries indefinitely                                                                       | internal/site/build.go:82 (runPreviews)                                                    |     – |     0 | medium   |
| D8  | Preview errors cite section-relative lines as schema file lines                                                              | internal/site/build.go:110 (previewJob.run)                                                |     – |     0 | low      |
| D9  | An ordinary fence can be consumed as preview state                                                                           | internal/site/fences.go:76 (collectStates)                                                 |     – |     0 | low      |
| D10 | Link checking treats ordinary query strings as filesystem paths                                                              | internal/site/build.go:342 (resolve)                                                       |     – |     0 | low      |
| D11 | Site previews cannot resolve repository-local templates                                                                      | internal/site/build.go:111 (run)                                                           |     – |     0 | medium   |
| D12 | State diagnostics point at the app YAML instead of the failing state                                                         | internal/site/build.go:119 (run)                                                           |     – |     0 | low      |
| D13 | Standalone schema fences without fixtures can publish broken app specs                                                       | internal/site/build.go:51 (Site.render)                                                    |     – |     0 | medium   |
| D14 | Missing static icon artwork is accepted by the preview build                                                                 | internal/site/build.go:123 (previewJob.run), internal/site/build.go:282 (Site.writeAssets) |     – |     0 | medium   |
| D15 | Empty YAML examples bypass spec validation                                                                                   | internal/site/build.go:113 (Site.render)                                                   |     – |     0 | medium   |
| D16 | YAML fences inside Markdown lists can evade example validation                                                               | internal/site/fences.go:135 (fenceRun)                                                     |     – |     0 | medium   |
| D17 | Fence diagnostics point one line past the opening fence                                                                      | internal/site/fences.go:53 (extractFences)                                                 |     – |     0 | low      |
| D18 | Artwork vanishes when the checkout path contains brackets                                                                    | internal/site/build.go:412 (Site.writeAssets)                                              |     – |     0 | medium   |
| D19 | The output check accepts and deletes hand-written sites                                                                      | internal/site/build.go:88 (checkReplaceable)                                               |     – |     0 | high     |
| D20 | Rebuilding a served site briefly removes its output directory                                                                | internal/site/build.go:66 (Site.publish)                                                   |     – |     0 | medium   |
| D21 | Failed rollback can delete the previous site's only copy                                                                     | internal/site/build.go:69 (Site.publish)                                                   |     – |     0 | medium   |
| D22 | Link checking misses ordinary HTML attribute syntax                                                                          | internal/site/build.go:432 (checkLinks)                                                    |     – |     0 | medium   |
| D23 | A missing dynamic asset breaks the site even though the app omits the icon                                                   | internal/site/build.go:217 (previewJob.run)                                                |     – |     0 | medium   |
| D24 | Commented-out YAML examples still run through validation                                                                     | internal/site/fences.go:47 (extractFences)                                                 |     – |     0 | medium   |
| D25 | The link check mistakes data attributes for links                                                                            | internal/site/build.go:432 (checkLinks)                                                    |     – |     0 | low      |
| D26 | The link check resolves root-relative browser links as page-relative paths                                                   | internal/site/build.go:496 (resolve)                                                       |     – |     0 | medium   |
| D27 | An output directory changed during rendering is deleted without being checked again                                          | internal/site/build.go:62 (Site.publish)                                                   |     – |     0 | medium   |
| D28 | Links to extensionless published images fail link validation                                                                 | internal/site/build.go:496 (resolve)                                                       |     – |     0 | low      |
| D29 | Link checking reads text inside raw HTML as if it were a link attribute                                                      | internal/site/build.go:432 (href)                                                          |     – |     0 | low      |
| D30 | Link checking can accept a file outside the published tree as a valid local target                                           | internal/site/build.go:466 (checkLinks)                                                    |     – |     0 | medium   |
| D31 | Rolling back a refused publish can undo another successful publish                                                           | internal/site/install.go:50 (install)                                                      |     1 |     6 | medium   |
| D32 | A symlink to a hand-written site passes the final replacement check                                                          | internal/site/install.go:62 (checkDisplaced)                                               |     1 |     2 | medium   |
| D33 | Publication can use a different output directory from the one preflight checked                                              | internal/site/build.go:50 (publish)                                                        |     1 |     5 | medium   |
| D34 | Fence extraction drops data from a final YAML block scalar                                                                   | internal/site/fences.go:112 (fenceText)                                                    |     1 |     5 | medium   |
| D35 | Rebuilding into the current directory stages the site inside its own destination                                             | internal/site/build.go:54 (publish)                                                        |     2 |     1 | low      |
| D36 | A fallback swap can return failure after the new site has already gone live                                                  | internal/site/install.go:87 (swap)                                                         |     3 |     1 | low      |
| D37 | Help fence failures omit the location of the bad fence                                                                       | internal/site/build.go:133 (render)                                                        |     3 |     2 | low      |
| D38 | A help fence can run the command itself and write a file during the site build                                               | internal/site/build.go:241 (Site.help)                                                     |     4 |     2 | medium   |
| D39 | A directory named like the build marker passes the output check and authorizes deleting a hand-written site                  | internal/site/build.go:92 (checkHolds)                                                     |     4 |     2 | medium   |
| D40 | A state fence missing its name is accepted and produces an unlabeled preview tab                                             | internal/site/fences.go:89 (takeFences)                                                    |     5 |     1 | low      |
| D41 | Preview artwork can overwrite a different image used in a page                                                               | internal/site/build.go:432 (writeAssets)                                                   |     5 |     1 | low      |
| D42 | Copying a displayed YAML sample can change the content of its final block scalar                                             | internal/site/fences.go:48 (shown)                                                         |     7 |     5 | low      |
| D43 | A non-directory component before `..` in the output path is silently accepted                                                | internal/site/build.go:76 (resolveOutput)                                                  |     7 |     4 | low      |
| D44 | A preview can publish a broken asset image when the asset name comes from a template                                         | internal/site/build.go:143 (render)                                                        |     7 |     1 | low      |
| D45 | Concurrent publishers can report success for a site that another publisher's rollback removes                                | internal/site/install.go:78 (lockDir)                                                      |     7 |     1 | low      |
| D46 | A successful publication can leave the old site behind in a staging directory                                                | internal/site/build.go:96 (publish)                                                        |     7 |     1 | low      |
| D47 | A symlink followed by `..` in `-C` can mix documentation and CLI from different versions                                     | internal/site/build.go:303 (perch)                                                         |     7 |     3 | low      |
| D48 | Preview artwork is published from a second, unchecked read, so the published file can differ from the one that was validated | internal/site/build.go:476 (writeAssets)                                                   |     8 |     1 | medium   |
| D49 | A bare help fence with no command silently renders as a code sample instead of being reported as an error                    | internal/site/fences.go:100 (takeFences)                                                   |     8 |     2 | low      |
| D50 | Canceling publication partway through the swap can leave the served site stranded away from its output path                  | internal/site/install.go:103 (swap)                                                        |     8 |     2 | medium   |
| D51 | Publishing images can block indefinitely when an image path is a named pipe                                                  | internal/site/build.go:455 (writeAssets)                                                   |     8 |     4 | medium   |
| D52 | Artwork whose names differ only by case silently overwrites another published file when no preview is rendered               | internal/site/build.go:480 (writeAssets)                                                   |     9 |     1 | low      |
| D53 | Restoring a displaced file during the swap can delete a file created at the output path during publication                   | internal/site/install.go:107 (swap)                                                        |     9 |     1 | low      |
| D54 | Interrupting the help build leaves its temporary directory behind                                                            | internal/site/build.go:296 (perch)                                                         |    10 |     1 | low      |
