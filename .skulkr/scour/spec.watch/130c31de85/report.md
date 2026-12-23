# spec.watch: saturation

Repeated blind reviews of the area `spec.watch` (3 files, 350 lines) at the frozen commit
`130c31de85`, with no fixes between them, from `codex`.
Each occasion is one review, or one ingested report; its findings are matched against the ledger of distinct
defects so far. Reviews stop once fewer than 1 defect per thousand lines is estimated unseen, the chance that the next occasion
finds something new falls under 20%, the next defect would cost over $0.25, or 40 occasions have run.
Not stopped yet. The next defect should cost about $0.06. `skulkr scour report spec.watch` rewrites this file from the ledger.

## Yield by occasion

The estimates on each row are Chao2 over every occasion up to it. "Unseen" is the estimated number of defects no
occasion has found; "next-new" is the chance the next occasion's finding is one of them. "$/defect" is what every
occasion up to the row has cost, divided by the distinct defects found so far.

|   # | source | findings | new | distinct |  Q1 |  Q2 | est. total | unseen | next-new |  cost | $/defect | minutes |
|----:|--------|---------:|----:|---------:|----:|----:|-----------:|-------:|---------:|------:|---------:|--------:|
|   1 | codex  |        7 |   7 |        7 |   7 |   0 |          – |      – |        – | $0.16 |    $0.02 |     1.1 |
|   2 | codex  |        8 |   4 |       11 |   6 |   5 |       12.8 |    1.8 |    14.1% | $0.19 |    $0.03 |     2.5 |
|   3 | codex  |        7 |   0 |       11 |   3 |   3 |       12.0 |    1.0 |     6.3% | $0.21 |    $0.05 |     2.1 |

## Estimates

Chao2 over one source is a floor for what that reviewer can find: its reviews resemble each other, so it misses
the same things every time. Chapman between two sources is better while they find different kinds of defect.

| over        | estimator | occasions | distinct | est. total | unseen | next-new | overlap |
|-------------|-----------|----------:|---------:|-----------:|-------:|---------:|--------:|
| codex       | Chao2     |         3 |       11 |       12.0 |    1.0 |     6.3% |       – |
| all sources | Chao2     |         3 |       11 |        3.0 |    1.0 |     6.3% |       – |

## Defects

Each source's column counts the occasions that found the defect.

| id  | defect                                                                                        | where                                               | first | codex | severity |
|-----|-----------------------------------------------------------------------------------------------|-----------------------------------------------------|------:|------:|----------|
| D1  | Empty kind values bypass the exactly-one-kind check                                           | internal/spec/watch/watch.go:105 (watchFromRaw)     |     1 |     3 | medium   |
| D2  | Empty qualifier values bypass kind restrictions and timeout validation                        | internal/spec/watch/watch.go:121 (watchFromRaw)     |     1 |     3 | medium   |
| D3  | Unsupported json qualifiers are accepted when set to false                                    | internal/spec/watch/validate.go:52 (Watch.Validate) |     1 |     3 | medium   |
| D4  | HTTP watches accept endpoints without a scheme                                                | internal/spec/watch/validate.go:41 (Watch.Validate) |     1 |     3 | medium   |
| D5  | Run watches accept an empty executable name                                                   | internal/spec/watch/validate.go:49 (Watch.Validate) |     1 |     3 | medium   |
| D6  | Null argv elements disappear before validation                                                | internal/spec/watch/watch.go:79 (Parse)             |     1 |     2 | medium   |
| D7  | Shape field names can shadow the types used by their Swift decoder                            | internal/spec/watch/validate.go:82 (validateType)   |     1 |     1 | medium   |
| D8  | Duplicate watch names are accepted and reach Swift as duplicate properties                    | internal/spec/watch/watch.go:76 (Parse)             |     2 |     1 | medium   |
| D9  | Duplicate shape fields are accepted and reach Swift as duplicate properties and coding keys   | internal/spec/watch/shape.go:85 (parseType)         |     2 |     1 | medium   |
| D10 | Watch names beginning with an underscore and digit pass validation but generate invalid Swift | internal/spec/watch/validate.go:43 (Validate)       |     2 |     2 | medium   |
| D11 | YAML scalar coercion turns invalid watch inputs into argv and paths instead of rejecting them | internal/spec/watch/watch.go:57 (rawWatch)          |     2 |     2 | medium   |
