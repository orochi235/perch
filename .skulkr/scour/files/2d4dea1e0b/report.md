# files: saturation

Repeated blind reviews of the area `files` (2 files, 67 lines) at the frozen commit
`2d4dea1e0b`, with no fixes between them, from `codex`.
Each occasion is one review, or one ingested report; its findings are matched against the ledger of distinct
defects so far. Reviews stop once fewer than 1 defect per thousand lines is estimated unseen, the chance that the next occasion
finds something new falls under 20%, the next defect would cost over $0.22, or 40 occasions have run.
Stopped: fewer than 1 defect per thousand lines estimated unseen (0.00). The next defect should cost about $0.08. `skulkr scour report files` rewrites this file from the ledger.

## Yield by occasion

The estimates on each row are Chao2 over every occasion up to it. "Unseen" is the estimated number of defects no
occasion has found; "next-new" is the chance the next occasion's finding is one of them. "$/defect" is what every
occasion up to the row has cost, divided by the distinct defects found so far.

|   # | source | findings | new | distinct |  Q1 |  Q2 | est. total | unseen | next-new |  cost | $/defect | minutes |
|----:|--------|---------:|----:|---------:|----:|----:|-----------:|-------:|---------:|------:|---------:|--------:|
|   1 | codex  |        3 |   3 |        3 |   3 |   0 |          – |      – |        – | $0.11 |    $0.04 |     0.7 |
|   2 | codex  |        3 |   1 |        4 |   2 |   2 |        4.5 |    0.5 |    11.1% | $0.12 |    $0.06 |     0.6 |
|   3 | codex  |        4 |   0 |        4 |   0 |   2 |        4.0 |    0.0 |     0.0% | $0.13 |    $0.09 |     0.6 |

## Estimates

Chao2 over one source is a floor for what that reviewer can find: its reviews resemble each other, so it misses
the same things every time. Chapman between two sources is better while they find different kinds of defect.

| over        | estimator | occasions | distinct | est. total | unseen | next-new | overlap |
|-------------|-----------|----------:|---------:|-----------:|-------:|---------:|--------:|
| codex       | Chao2     |         3 |        4 |        4.0 |    0.0 |     0.0% |       – |
| all sources | Chao2     |         3 |        4 |        3.0 |    0.0 |     0.0% |       – |

## Defects

Each source's column counts the occasions that found the defect.

| id  | defect                                                                              | where                                  | first | codex | severity |
|-----|-------------------------------------------------------------------------------------|----------------------------------------|------:|------:|----------|
| D1  | A directory with an asset suffix aborts bundling                                    | internal/files/files.go:29 (WithExt)   |     1 |     3 | low      |
| D2  | A broken ancestor link is treated as a missing templates directory                  | internal/files/outside.go:14 (Outside) |     1 |     3 | medium   |
| D3  | A spelling that differs only in case can reject an in-project template link         | internal/files/outside.go:23 (Outside) |     1 |     2 | low      |
| D4  | A dangling parent symlink is silently treated as an absent source or icon directory | internal/files/files.go:18 (WithExt)   |     2 |     2 | medium   |
