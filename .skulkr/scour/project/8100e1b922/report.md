# project: saturation

Repeated blind reviews of the area `project` (1 file, 142 lines) at the frozen commit
`8100e1b922`, with no fixes between them, from `codex`.
Each occasion is one review, or one ingested report; its findings are matched against the ledger of distinct
defects so far. Reviews stop once fewer than 1 defect per thousand lines is estimated unseen, the chance that the next occasion
finds something new falls under 20%, the next defect would cost over $0.22, or 40 occasions have run.
Stopped: D9 has been found 5 times, so it goes to a spot fix first. The next defect should cost about $0.24. `skulkr scour report project` rewrites this file from the ledger.

## Yield by occasion

The estimates on each row are Chao2 over every occasion up to it. "Unseen" is the estimated number of defects no
occasion has found; "next-new" is the chance the next occasion's finding is one of them. "$/defect" is what every
occasion up to the row has cost, divided by the distinct defects found so far.

|   # | source | findings | new | distinct |  Q1 |  Q2 | est. total | unseen | next-new |  cost | $/defect | minutes |
|----:|--------|---------:|----:|---------:|----:|----:|-----------:|-------:|---------:|------:|---------:|--------:|
|   1 | codex  |        4 |   4 |        4 |   4 |   0 |          – |      – |        – | $0.12 |    $0.03 |     3.4 |
|   2 | codex  |        4 |   1 |        5 |   2 |   3 |        5.3 |    0.3 |     6.3% | $0.13 |    $0.05 |     1.8 |
|   3 | codex  |        4 |   1 |        6 |   3 |   0 |        8.0 |    2.0 |    16.7% | $0.15 |    $0.07 |     1.4 |
|   4 | codex  |        4 |   4 |       10 |   7 |   0 |       25.8 |   15.8 |    39.4% | $0.19 |    $0.06 |     0.9 |
|   5 | codex  |        5 |   3 |       13 |   8 |   2 |       25.8 |   12.8 |    33.9% | $0.19 |    $0.06 |     0.9 |
|   6 | codex  |        2 |   0 |       13 |   8 |   0 |       36.3 |   23.3 |    32.9% | $0.15 |    $0.07 |     0.6 |
|   7 | codex  |        3 |   1 |       14 |   8 |   1 |       26.0 |   12.0 |    29.5% | $0.16 |    $0.08 |     0.7 |
|   8 | codex  |        3 |   0 |       14 |   7 |   2 |       24.7 |   10.7 |    22.3% | $0.17 |    $0.09 |     0.8 |

## Estimates

Chao2 over one source is a floor for what that reviewer can find: its reviews resemble each other, so it misses
the same things every time. Chapman between two sources is better while they find different kinds of defect.

| over        | estimator | occasions | distinct | est. total | unseen | next-new | overlap |
|-------------|-----------|----------:|---------:|-----------:|-------:|---------:|--------:|
| codex       | Chao2     |         5 |        8 |       11.2 |    3.2 |    18.8% |       – |
| all sources | Chao2     |         8 |       14 |        8.0 |   10.7 |    22.3% |       – |

## Defects

Each source's column counts the occasions that found the defect.

| id  | defect                                                                                                              | where                                            | first | codex | severity |
|-----|---------------------------------------------------------------------------------------------------------------------|--------------------------------------------------|------:|------:|----------|
| D1  | Build accepts static icon paths that cannot supply artwork                                                          | internal/project/project.go:84 (checkIcons)      |     1 |     3 | medium   |
| D2  | Project paths containing brackets are interpreted as source globs                                                   | internal/project/project.go:113 (SwiftSources)   |     1 |     3 | medium   |
| D3  | Failed generation can erase the previous generated sources                                                          | internal/project/project.go:95 (WriteGenerated)  |     1 |     3 | medium   |
| D4  | An unreadable Sources directory silently omits hand-written Swift                                                   | internal/project/project.go:113 (SwiftSources)   |     1 |     1 | low      |
| D5  | A symlink at menubar redirects generated-file replacement outside the project                                       | internal/project/project.go:95 (WriteGenerated)  |     2 |     1 | medium   |
| D6  | Build accepts icon files with uppercase PNG extensions that bundling then skips                                     | internal/project/project.go:84 (checkIcons)      |     3 |     1 | medium   |
| D7  | Concurrent builds can strand the previous generated tree                                                            | internal/project/project.go:171 (WriteGenerated) |     4 |     4 | medium   |
| D8  | Interrupting a build can leave the Generated directory missing                                                      | internal/project/project.go:171 (WriteGenerated) |     4 |     1 | medium   |
| D9  | An in-repo menubar symlink can make generation replace a separate Generated directory                               | internal/project/project.go:142 (WriteGenerated) |     4 |     5 | medium   |
| D10 | A rebuild can change the Swift files under a running compile                                                        | internal/project/project.go:204 (SwiftSources)   |     4 |     2 | medium   |
| D11 | A relative project path beginning with a dash is passed to the Swift compiler as an option instead of a source path | internal/project/project.go:204 (SwiftSources)   |     5 |     1 | low      |
| D12 | Build accepts unreadable icon artwork that bundling always copies                                                   | internal/project/project.go:85 (CheckIcons)      |     5 |     1 | low      |
| D13 | A missing icon shared by several uses is reported at an arbitrary occurrence                                        | internal/project/project.go:89 (CheckIcons)      |     5 |     1 | low      |
| D14 | Adding a window can make an existing handwritten Window.swift fail compilation                                      | internal/project/project.go:203 (SwiftSources)   |     7 |     2 | medium   |
