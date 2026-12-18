# preview: saturation

Repeated blind reviews of the area `preview` (2 files, 529 lines) at the frozen commit
`8100e1b922`, with no fixes between them, from `codex`.
Each occasion is one review, or one ingested report; its findings are matched against the ledger of distinct
defects so far. Reviews stop once fewer than 1 defect per thousand lines is estimated unseen, the chance that the next occasion
finds something new falls under 20%, the next defect would cost over $1.21, or 40 occasions have run.
Stopped: the next occasion's chance of a new finding is under 20% (15.2%). The next defect should cost about $0.16. `skulkr scour report preview` rewrites this file from the ledger.

## Yield by occasion

The estimates on each row are Chao2 over every occasion up to it. "Unseen" is the estimated number of defects no
occasion has found; "next-new" is the chance the next occasion's finding is one of them. "$/defect" is what every
occasion up to the row has cost, divided by the distinct defects found so far.

|   # | source | findings | new | distinct |  Q1 |  Q2 | est. total | unseen | next-new |  cost | $/defect | minutes |
|----:|--------|---------:|----:|---------:|----:|----:|-----------:|-------:|---------:|------:|---------:|--------:|
|   1 | codex  |        7 |   7 |        7 |   7 |   0 |          – |      – |        – | $0.16 |    $0.02 |     2.0 |
|   2 | codex  |        8 |   2 |        9 |   3 |   6 |        9.4 |    0.4 |     4.0% | $0.19 |    $0.04 |     2.8 |
|   3 | codex  |        6 |   1 |       10 |   4 |   1 |       12.0 |    2.0 |    15.2% | $0.18 |    $0.05 |     4.0 |

## Estimates

Chao2 over one source is a floor for what that reviewer can find: its reviews resemble each other, so it misses
the same things every time. Chapman between two sources is better while they find different kinds of defect.

| over        | estimator | occasions | distinct | est. total | unseen | next-new | overlap |
|-------------|-----------|----------:|---------:|-----------:|-------:|---------:|--------:|
| codex       | Chao2     |         3 |       10 |       12.0 |    2.0 |    15.2% |       – |
| all sources | Chao2     |         3 |       10 |        3.0 |    2.0 |    15.2% |       – |

## Defects

Each source's column counts the occasions that found the defect.

| id  | defect                                                           | where                                                                           | first | codex | severity |
|-----|------------------------------------------------------------------|---------------------------------------------------------------------------------|------:|------:|----------|
| D1  | LaunchAgent samples silently accept and discard output           | internal/preview/preview.go:262 (parseSample)                                   |     1 |     3 | medium   |
| D2  | Repeated sample fields silently overwrite earlier values         | internal/preview/preview.go:260 (parseSample)                                   |     1 |     3 | medium   |
| D3  | Swift and window actions lose their identity in preview frames   | internal/preview/preview.go:69 (Action)                                         |     1 |     3 | medium   |
| D4  | A search field disappears when its placeholder resolves to empty | internal/preview/preview.go:88 (Node)                                           |     1 |     2 | medium   |
| D5  | A second YAML document in a state fence is silently discarded    | internal/preview/yaml.go:30 (unmarshal)                                         |     1 |     3 | low      |
| D6  | Preview executables accumulate after ordinary example edits      | internal/preview/preview.go:414 (Renderer.binary)                               |     1 |     3 | low      |
| D7  | Preview frames discard menu gutter settings                      | internal/preview/preview.go:100 (Node), internal/preview/preview.go:107 (Frame) |     1 |     1 | low      |
| D8  | Preview compilation cannot resolve hand-written Swift actions    | internal/preview/preview.go:404 (Renderer.binary)                               |     2 |     1 | medium   |
| D9  | YAML aliases change literal output into JSON strings             | internal/preview/yaml.go:87 (value.text)                                        |     2 |     1 | low      |
| D10 | Standard YAML boolean spellings fail in state fences             | internal/preview/yaml.go:61 (value.bool)                                        |     3 |     1 | low      |
