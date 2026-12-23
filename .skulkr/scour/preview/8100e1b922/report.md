# preview: saturation

Repeated blind reviews of the area `preview` (2 files, 529 lines) at the frozen commit
`8100e1b922`, with no fixes between them, from `codex`.
Each occasion is one review, or one ingested report; its findings are matched against the ledger of distinct
defects so far. Reviews stop once fewer than 1 defect per thousand lines is estimated unseen, the chance that the next occasion
finds something new falls under 20%, the next defect would cost over $0.22, or 40 occasions have run.
Stopped: D11 has been found 5 times, so it goes to a spot fix first. The next defect should cost about $0.14. `skulkr scour report preview` rewrites this file from the ledger.

## Yield by occasion

The estimates on each row are Chao2 over every occasion up to it. "Unseen" is the estimated number of defects no
occasion has found; "next-new" is the chance the next occasion's finding is one of them. "$/defect" is what every
occasion up to the row has cost, divided by the distinct defects found so far.

|   # | source | findings | new | distinct |  Q1 |  Q2 | est. total | unseen | next-new |  cost | $/defect | minutes |
|----:|--------|---------:|----:|---------:|----:|----:|-----------:|-------:|---------:|------:|---------:|--------:|
|   1 | codex  |        7 |   7 |        7 |   7 |   0 |          – |      – |        – | $0.16 |    $0.02 |     2.0 |
|   2 | codex  |        8 |   2 |        9 |   3 |   6 |        9.4 |    0.4 |     4.0% | $0.19 |    $0.04 |     2.8 |
|   3 | codex  |        6 |   1 |       10 |   4 |   1 |       12.0 |    2.0 |    15.2% | $0.18 |    $0.05 |     4.0 |
|   4 | codex  |        3 |   3 |       13 |   7 |   1 |       20.9 |    7.9 |    26.6% | $0.23 |    $0.06 |     1.1 |
|   5 | codex  |        5 |   3 |       16 |   8 |   3 |       24.5 |    8.5 |    23.2% | $0.18 |    $0.06 |     0.8 |
|   6 | codex  |        4 |   1 |       17 |   8 |   2 |       30.3 |   13.3 |    22.0% | $0.21 |    $0.07 |     1.0 |
|   7 | codex  |        5 |   1 |       18 |   8 |   2 |       31.7 |   13.7 |    19.4% | $0.20 |    $0.07 |     0.9 |
|   8 | codex  |        5 |   2 |       20 |  10 |   1 |       39.7 |   19.7 |    22.6% | $0.20 |    $0.08 |     1.1 |

## Estimates

Chao2 over one source is a floor for what that reviewer can find: its reviews resemble each other, so it misses
the same things every time. Chapman between two sources is better while they find different kinds of defect.

| over        | estimator | occasions | distinct | est. total | unseen | next-new | overlap |
|-------------|-----------|----------:|---------:|-----------:|-------:|---------:|--------:|
| codex       | Chao2     |         5 |       10 |       22.0 |   12.0 |    24.8% |       – |
| all sources | Chao2     |         8 |       20 |        8.0 |   19.7 |    22.6% |       – |

## Defects

Each source's column counts the occasions that found the defect.

| id  | defect                                                                                                                     | where                                                                           | first | codex | severity |
|-----|----------------------------------------------------------------------------------------------------------------------------|---------------------------------------------------------------------------------|------:|------:|----------|
| D1  | LaunchAgent samples silently accept and discard output                                                                     | internal/preview/preview.go:262 (parseSample)                                   |     1 |     3 | medium   |
| D2  | Repeated sample fields silently overwrite earlier values                                                                   | internal/preview/preview.go:260 (parseSample)                                   |     1 |     3 | medium   |
| D3  | Swift and window actions lose their identity in preview frames                                                             | internal/preview/preview.go:69 (Action)                                         |     1 |     3 | medium   |
| D4  | A search field disappears when its placeholder resolves to empty                                                           | internal/preview/preview.go:88 (Node)                                           |     1 |     2 | medium   |
| D5  | A second YAML document in a state fence is silently discarded                                                              | internal/preview/yaml.go:30 (unmarshal)                                         |     1 |     3 | low      |
| D6  | Preview executables accumulate after ordinary example edits                                                                | internal/preview/preview.go:414 (Renderer.binary)                               |     1 |     3 | low      |
| D7  | Preview frames discard menu gutter settings                                                                                | internal/preview/preview.go:100 (Node), internal/preview/preview.go:107 (Frame) |     1 |     1 | low      |
| D8  | Preview compilation cannot resolve hand-written Swift actions                                                              | internal/preview/preview.go:404 (Renderer.binary)                               |     2 |     1 | medium   |
| D9  | YAML aliases change literal output into JSON strings                                                                       | internal/preview/yaml.go:87 (value.text)                                        |     2 |     1 | low      |
| D10 | Standard YAML boolean spellings fail in state fences                                                                       | internal/preview/yaml.go:61 (value.bool)                                        |     3 |     1 | low      |
| D11 | Cache pruning can delete a preview executable that another job is about to run                                             | internal/preview/preview.go:433 (Renderer.prune)                                |     4 |     5 | medium   |
| D12 | An open action loses its kind in the preview frame when its target resolves to empty                                       | internal/preview/preview.go:72 (Action)                                         |     4 |     1 | low      |
| D13 | A YAML merge key works inside sample output but fails inside a sample mapping                                              | internal/preview/yaml.go:42 (value.fields)                                      |     4 |     5 | low      |
| D14 | HTTP previews cannot represent a failed response with a 2xx status                                                         | internal/preview/preview.go:328 (sampleKeys)                                    |     5 |     1 | medium   |
| D15 | Preview cache never fills when temporary files and the cache are on different volumes                                      | internal/preview/preview.go:423 (Renderer.binary)                               |     5 |     3 | medium   |
| D16 | An unusable cached preview can block every rebuild of the same page                                                        | internal/preview/preview.go:386 (Renderer.binary)                               |     5 |     3 | medium   |
| D17 | Cache-only rebuilds never evict abandoned preview executables, so they stay in the cache when every preview is a cache hit | internal/preview/preview.go:387 (Renderer.binary)                               |     6 |     1 | low      |
| D18 | Rendering zero states fails when the slice is nil                                                                          | internal/preview/preview.go:360 (Renderer.Render)                               |     7 |     1 | low      |
| D19 | Pruning deletes old regular files in the cache directory regardless of whether perch cached them                           | internal/preview/preview.go:441 (Renderer.prune)                                |     8 |     1 | low      |
| D20 | A state fence accepts structured (non-string) stderr and silently substitutes JSON text                                    | internal/preview/preview.go:273 (parseSample)                                   |     8 |     1 | low      |
