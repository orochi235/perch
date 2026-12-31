# shape: saturation

Repeated blind reviews of the area `shape` (1 file, 319 lines) at the frozen commit
`8100e1b922`, with no fixes between them, from `codex`.
Each occasion is one review, or one ingested report; its findings are matched against the ledger of distinct
defects so far. Reviews stop once fewer than 1 defect per thousand lines is estimated unseen, the chance that the next occasion
finds something new falls under 20%, the next defect would cost over $0.26, or 40 occasions have run.
Stopped: the next pass is expected to find fewer than 1 new defect (0.90). The next defect should cost about $0.23. `skulkr ledger report shape` rewrites this file from the ledger.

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
|  11 | codex  |        2 |   2 |       12 |   6 |   1 |       18.8 |    6.8 |    24.2% | $0.20 |    $0.15 |     1.2 |
|  12 | codex  |        2 |   1 |       13 |   6 |   2 |       21.3 |    8.3 |    21.8% | $0.24 |    $0.16 |     1.6 |
|  13 | codex  |        2 |   2 |       15 |   8 |   2 |       29.8 |   14.8 |    27.4% | $0.20 |    $0.15 |     1.0 |
|  14 | codex  |        2 |   0 |       15 |   7 |   2 |       26.4 |   11.4 |    22.4% | $0.20 |    $0.16 |     1.0 |
|  15 | codex  |        3 |   1 |       16 |   7 |   3 |       23.6 |    7.6 |    20.0% | $0.19 |    $0.17 |     1.0 |
|  16 | codex  |        2 |   0 |       16 |   7 |   2 |       27.5 |   11.5 |    19.3% | $0.18 |    $0.18 |     0.9 |
|  17 | codex  |        1 |   1 |       17 |   8 |   2 |       32.1 |   15.1 |    21.5% | $0.21 |    $0.18 |     1.4 |
|  18 | codex  |        1 |   1 |       18 |   9 |   2 |       37.1 |   19.1 |    23.7% | $0.20 |    $0.18 |     1.9 |
|  19 | codex  |        1 |   0 |       18 |   8 |   3 |       28.1 |   10.1 |    20.2% | $0.22 |    $0.19 |     1.7 |

## Estimates

Chao2 over one source is a floor for what that reviewer can find: its reviews resemble each other, so it misses
the same things every time. Chapman between two sources is better while they find different kinds of defect.

| over        | estimator | occasions | distinct | est. total | unseen | next-new | overlap |
|-------------|-----------|----------:|---------:|-----------:|-------:|---------:|--------:|
| codex       | Chao2     |         3 |        2 |        2.0 |    0.0 |    16.7% |       – |
| all sources | Chao2     |        19 |       18 |       19.0 |   10.1 |    20.2% |       – |

## Defects

Each source's column counts the occasions that found the defect.

| id  | defect                                                                                                | where                                       | first | codex | severity |
|-----|-------------------------------------------------------------------------------------------------------|---------------------------------------------|------:|------:|----------|
| D1  | An empty sample list erases the element shape learned from populated samples                          | internal/shape/infer.go:184 (parseArray)    |     1 |     3 | medium   |
| D2  | Inference accepts trailing characters that are illegal JSON whitespace                                | internal/shape/infer.go:113 (parseDocument) |     1 |     3 | low      |
| D3  | Merging a list of sparse objects repeatedly copies the accumulated fields                             | internal/shape/infer.go:226 (unifyObjects)  |     1 |     4 | medium   |
| D4  | Mixed root types hide which sample has the wrong root                                                 | internal/shape/infer.go:87 (inferType)      |     4 |     4 | low      |
| D5  | The YAML simple-key limit is measured in bytes instead of characters                                  | internal/shape/infer.go:193 (parseObject)   |     4 |     3 | low      |
| D6  | A UTF-8 BOM prevents inference from an otherwise valid sample                                         | internal/shape/infer.go:132 (parseDocument) |     5 |     1 | low      |
| D7  | Non-UTF-8 input can produce a successful shape for JSON the HTTP watcher cannot read                  | internal/shape/infer.go:131 (parseDocument) |     6 |     2 | low      |
| D8  | Numeric widening can change nanosecond timestamps from an integer sample                              | internal/shape/infer.go:247 (unify)         |     7 |     1 | low      |
| D9  | An oversized key aborts inference even when the merged shape would omit it                            | internal/shape/infer.go:192 (parseObject)   |     7 |     1 | low      |
| D10 | Shape inference rejects top-level lists and scalars that declared shapes support                      | internal/shape/infer.go:92 (inferType)      |     8 |     3 | medium   |
| D11 | Shape inference accepts a lone surrogate that Swift cannot decode as a string                         | internal/shape/infer.go:131 (parseDocument) |     8 |     1 | low      |
| D12 | Inference silently rounds unsigned 64-bit IDs                                                         | internal/shape/infer.go:287 (parse)         |    11 |     5 | medium   |
| D13 | Deep array samples can produce YAML that perch cannot read                                            | internal/shape/infer.go:338 (parseArray)    |    11 |     1 | low      |
| D14 | Exact integer values written in decimal notation bypass the precision guard                           | internal/shape/infer.go:289 (parse)         |    12 |     1 | medium   |
| D15 | Duplicate JSON members infer fields the app can never read                                            | internal/shape/infer.go:325 (parseObject)   |    13 |     2 | low      |
| D16 | Malformed input in a multi-sample inference loses its sample number                                   | internal/shape/infer.go:106 (inferType)     |    13 |     3 | low      |
| D17 | Shape inference succeeds with declarations that perch build rejects                                   | internal/shape/infer.go:160 (settle)        |    15 |     1 | medium   |
| D18 | An overlong key loses its sample location during shape inference                                      | internal/shape/infer.go:176 (settle)        |    17 |     2 | low      |
| D19 | Shape inference rejects a saved UTF-16 HTTP response, so it cannot be used to infer its watch's shape | internal/shape/infer.go:220 (readable)      |    18 |     1 | low      |
