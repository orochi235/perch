# shape: saturation

Repeated blind reviews of the area `shape` (1 file, 319 lines) at the frozen commit
`8100e1b922`, with no fixes between them, from `codex`.
Each occasion is one review, or one ingested report; its findings are matched against the ledger of distinct
defects so far. Reviews stop once fewer than 1 defect per thousand lines is estimated unseen, the chance that the next occasion
finds something new falls under 20%, the next defect would cost over $1.35, or 40 occasions have run.
Stopped: fewer than 1 defect per thousand lines estimated unseen (0.00). No new defect is expected. `skulkr scour report shape` rewrites this file from the ledger.

## Yield by occasion

The estimates on each row are Chao2 over every occasion up to it. "Unseen" is the estimated number of defects no
occasion has found; "next-new" is the chance the next occasion's finding is one of them. "$/defect" is what every
occasion up to the row has cost, divided by the distinct defects found so far.

|   # | source | findings | new | distinct |  Q1 |  Q2 | est. total | unseen | next-new |  cost | $/defect | minutes |
|----:|--------|---------:|----:|---------:|----:|----:|-----------:|-------:|---------:|------:|---------:|--------:|
|   1 | codex  |        3 |   3 |        3 |   3 |   0 |          – |      – |        – | $0.09 |    $0.03 |     1.1 |
|   2 | codex  |        3 |   0 |        3 |   0 |   3 |        3.0 |    0.0 |     0.0% | $0.16 |    $0.09 |     2.0 |
|   3 | codex  |        3 |   0 |        3 |   0 |   0 |        3.0 |    0.0 |     0.0% | $0.16 |    $0.14 |     1.7 |

## Estimates

Chao2 over one source is a floor for what that reviewer can find: its reviews resemble each other, so it misses
the same things every time. Chapman between two sources is better while they find different kinds of defect.

| over        | estimator | occasions | distinct | est. total | unseen | next-new | overlap |
|-------------|-----------|----------:|---------:|-----------:|-------:|---------:|--------:|
| codex       | Chao2     |         3 |        3 |        3.0 |    0.0 |     0.0% |       – |
| all sources | Chao2     |         3 |        3 |        3.0 |    0.0 |     0.0% |       – |

## Defects

Each source's column counts the occasions that found the defect.

| id  | defect                                                                       | where                                       | first | codex | severity |
|-----|------------------------------------------------------------------------------|---------------------------------------------|------:|------:|----------|
| D1  | An empty sample list erases the element shape learned from populated samples | internal/shape/infer.go:184 (parseArray)    |     1 |     3 | medium   |
| D2  | Inference accepts trailing characters that are illegal JSON whitespace       | internal/shape/infer.go:113 (parseDocument) |     1 |     3 | low      |
| D3  | Merging a list of sparse objects repeatedly copies the accumulated fields    | internal/shape/infer.go:226 (unifyObjects)  |     1 |     3 | medium   |
