# files: saturation

Repeated blind reviews of the area `files` (6 files, 67 lines) at the frozen commit
`2d4dea1e0b`, with no fixes between them, from `codex`.
Each occasion is one review, or one ingested report; its findings are matched against the ledger of distinct
defects so far. Reviews stop once fewer than 1 defect per thousand lines is estimated unseen, the chance that the next occasion
finds something new falls under 20%, the next defect would cost over $0.26, or 40 occasions have run.
Stopped: D5 has been found 5 times, so it goes to a spot fix first. The next defect should cost about $0.18. `skulkr ledger report files` rewrites this file from the ledger.

## Yield by occasion

The estimates on each row are Chao2 over every occasion up to it. "Unseen" is the estimated number of defects no
occasion has found; "next-new" is the chance the next occasion's finding is one of them. "$/defect" is what every
occasion up to the row has cost, divided by the distinct defects found so far.

|   # | source | findings | new | distinct |  Q1 |  Q2 | est. total | unseen | next-new |  cost | $/defect | minutes |
|----:|--------|---------:|----:|---------:|----:|----:|-----------:|-------:|---------:|------:|---------:|--------:|
|   1 | codex  |        3 |   3 |        3 |   3 |   0 |          – |      – |        – | $0.11 |    $0.04 |     0.7 |
|   2 | codex  |        3 |   1 |        4 |   2 |   2 |        4.5 |    0.5 |    11.1% | $0.12 |    $0.06 |     0.6 |
|   3 | codex  |        4 |   0 |        4 |   0 |   2 |        4.0 |    0.0 |     0.0% | $0.13 |    $0.09 |     0.6 |
|   4 | codex  |        1 |   1 |        5 |   1 |   2 |        5.2 |    0.2 |     3.9% | $0.19 |    $0.11 |     1.0 |
|   5 | codex  |        2 |   1 |        6 |   1 |   3 |        6.1 |    0.1 |     3.1% | $0.20 |    $0.12 |     1.1 |
|   6 | codex  |        1 |   0 |        6 |   1 |   2 |        6.2 |    0.2 |     4.0% | $0.17 |    $0.15 |     1.0 |
|   7 | codex  |        3 |   2 |        8 |   3 |   2 |        9.9 |    1.9 |    14.4% | $0.15 |    $0.13 |     0.7 |
|   8 | codex  |        1 |   0 |        8 |   3 |   2 |       10.0 |    2.0 |    14.0% | $0.18 |    $0.15 |     0.9 |

## Estimates

Chao2 over one source is a floor for what that reviewer can find: its reviews resemble each other, so it misses
the same things every time. Chapman between two sources is better while they find different kinds of defect.

| over        | estimator | occasions | distinct | est. total | unseen | next-new | overlap |
|-------------|-----------|----------:|---------:|-----------:|-------:|---------:|--------:|
| codex       | Chao2     |         5 |        4 |        6.4 |    2.4 |    30.0% |       – |
| all sources | Chao2     |         8 |        8 |        8.0 |    2.0 |    14.0% |       – |

## Defects

Each source's column counts the occasions that found the defect.

| id  | defect                                                                                                         | where                                           | first | codex | severity |
|-----|----------------------------------------------------------------------------------------------------------------|-------------------------------------------------|------:|------:|----------|
| D1  | A directory with an asset suffix aborts bundling                                                               | internal/files/files.go:29 (WithExt)            |     1 |     3 | low      |
| D2  | A broken ancestor link is treated as a missing templates directory                                             | internal/files/outside.go:14 (Outside)          |     1 |     3 | medium   |
| D3  | A spelling that differs only in case can reject an in-project template link                                    | internal/files/outside.go:23 (Outside)          |     1 |     2 | low      |
| D4  | A dangling parent symlink is silently treated as an absent source or icon directory                            | internal/files/files.go:18 (WithExt)            |     2 |     2 | medium   |
| D5  | A named pipe in the Icons directory can hang perch build                                                       | internal/files/files.go:32 (WithExt)            |     4 |     5 | medium   |
| D6  | A missing templates directory masks a link that leads outside the project, so the outside link is not reported | internal/files/outside.go:14 (Outside)          |     5 |     1 | low      |
| D7  | Rebuilds fail on macOS volumes that do not support atomic exchange                                             | internal/files/exchange_darwin.go:13 (Exchange) |     7 |     1 | medium   |
| D8  | Builds fail when a volume refuses flock with an unsupported-operation error                                    | internal/files/lock_darwin.go:18 (Lock)         |     7 |     1 | medium   |
