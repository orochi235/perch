# shape: saturation

Repeated blind reviews of the area `shape` (1 file, 319 lines) at the frozen commit
`8100e1b922`, with no fixes between them, from `codex`.
Each occasion is one review, or one ingested report; its findings are matched against the ledger of distinct
defects so far. Reviews stop once fewer than 1 defect per thousand lines is estimated unseen, the chance that the next occasion
finds something new falls under 20%, the next defect would cost over $0.22, or 40 occasions have run.
Stopped: the next pass is expected to find fewer than 1 new defect (0.94). The next defect should cost about $0.19. `skulkr scour report shape` rewrites this file from the ledger.

## Yield by occasion

The estimates on each row are Chao2 over every occasion up to it. "Unseen" is the estimated number of defects no
occasion has found; "next-new" is the chance the next occasion's finding is one of them. "$/defect" is what every
occasion up to the row has cost, divided by the distinct defects found so far.

|   # | source | findings | new | distinct |  Q1 |  Q2 | est. total | unseen | next-new |  cost | $/defect | minutes |
|----:|--------|---------:|----:|---------:|----:|----:|-----------:|-------:|---------:|------:|---------:|--------:|
|   1 | codex  |        3 |   3 |        2 |   2 |   0 |          – |      – |        – | $0.09 |    $0.05 |     1.1 |
|   2 | codex  |        3 |   0 |        2 |   0 |   2 |        2.0 |    0.0 |     0.0% | $0.16 |    $0.13 |     2.0 |
|   3 | codex  |        3 |   0 |        2 |   0 |   0 |        2.0 |    0.0 |     0.0% | $0.16 |    $0.21 |     1.7 |
|   4 | codex  |        3 |   2 |        4 |   2 |   0 |        4.8 |    0.8 |    15.0% | $0.16 |    $0.14 |     0.7 |
|   5 | codex  |        3 |   1 |        5 |   1 |   2 |        5.2 |    0.2 |     4.5% | $0.16 |    $0.15 |     0.7 |
|   6 | codex  |        3 |   1 |        6 |   2 |   0 |        6.8 |    0.8 |    10.2% | $0.18 |    $0.15 |     0.9 |
|   7 | codex  |        3 |   2 |        8 |   4 |   0 |       13.1 |    5.1 |    21.2% | $0.16 |    $0.14 |     0.9 |
|   8 | codex  |        2 |   2 |       10 |   6 |   0 |       23.1 |   13.1 |    29.9% | $0.18 |    $0.13 |     0.8 |
|   9 | codex  |        1 |   0 |       10 |   5 |   1 |       14.4 |    4.4 |    23.8% | $0.17 |    $0.14 |     0.7 |
|  10 | codex  |        2 |   0 |       10 |   4 |   1 |       12.7 |    2.7 |    17.2% | $0.18 |    $0.16 |     0.8 |

## Estimates

Chao2 over one source is a floor for what that reviewer can find: its reviews resemble each other, so it misses
the same things every time. Chapman between two sources is better while they find different kinds of defect.

| over        | estimator | occasions | distinct | est. total | unseen | next-new | overlap |
|-------------|-----------|----------:|---------:|-----------:|-------:|---------:|--------:|
| codex       | Chao2     |         7 |        8 |       10.6 |    2.6 |    23.1% |       – |
| all sources | Chao2     |        10 |       10 |       10.0 |    2.7 |    17.2% |       – |

## Defects

Each source's column counts the occasions that found the defect.

| id  | defect                                                                               | where                                       | first | codex | severity |
|-----|--------------------------------------------------------------------------------------|---------------------------------------------|------:|------:|----------|
| D1  | An empty sample list erases the element shape learned from populated samples         | internal/shape/infer.go:184 (parseArray)    |     1 |     3 | medium   |
| D2  | Inference accepts trailing characters that are illegal JSON whitespace               | internal/shape/infer.go:113 (parseDocument) |     1 |     3 | low      |
| D3  | Merging a list of sparse objects repeatedly copies the accumulated fields            | internal/shape/infer.go:226 (unifyObjects)  |     1 |     4 | medium   |
| D4  | Mixed root types hide which sample has the wrong root                                | internal/shape/infer.go:87 (inferType)      |     4 |     4 | low      |
| D5  | The YAML simple-key limit is measured in bytes instead of characters                 | internal/shape/infer.go:193 (parseObject)   |     4 |     3 | low      |
| D6  | A UTF-8 BOM prevents inference from an otherwise valid sample                        | internal/shape/infer.go:132 (parseDocument) |     5 |     1 | low      |
| D7  | Non-UTF-8 input can produce a successful shape for JSON the HTTP watcher cannot read | internal/shape/infer.go:131 (parseDocument) |     6 |     2 | low      |
| D8  | Numeric widening can change nanosecond timestamps from an integer sample             | internal/shape/infer.go:247 (unify)         |     7 |     1 | low      |
| D9  | An oversized key aborts inference even when the merged shape would omit it           | internal/shape/infer.go:192 (parseObject)   |     7 |     1 | low      |
| D10 | Shape inference rejects top-level lists and scalars that declared shapes support     | internal/shape/infer.go:92 (inferType)      |     8 |     3 | medium   |
| D11 | Shape inference accepts a lone surrogate that Swift cannot decode as a string        | internal/shape/infer.go:131 (parseDocument) |     8 |     1 | low      |
