# spec.watch: saturation

Repeated blind reviews of the area `spec.watch` (3 files, 350 lines) at the frozen commit
`130c31de85`, with no fixes between them, from `codex`.
Each occasion is one review, or one ingested report; its findings are matched against the ledger of distinct
defects so far. Reviews stop once fewer than 1 defect per thousand lines is estimated unseen, the chance that the next occasion
finds something new falls under 20%, the next defect would cost over $0.26, or 40 occasions have run.
Stopped: D18 has been found 5 times, so it goes to a spot fix first. The next defect should cost about $0.33. `skulkr ledger report spec.watch` rewrites this file from the ledger.

## Yield by occasion

The estimates on each row are Chao2 over every occasion up to it. "Unseen" is the estimated number of defects no
occasion has found; "next-new" is the chance the next occasion's finding is one of them. "$/defect" is what every
occasion up to the row has cost, divided by the distinct defects found so far.

|   # | source | findings | new | distinct |  Q1 |  Q2 | est. total | unseen | next-new |  cost | $/defect | minutes |
|----:|--------|---------:|----:|---------:|----:|----:|-----------:|-------:|---------:|------:|---------:|--------:|
|   1 | codex  |        7 |   7 |        7 |   7 |   0 |          – |      – |        – | $0.16 |    $0.02 |     1.1 |
|   2 | codex  |        8 |   4 |       11 |   6 |   5 |       12.8 |    1.8 |    14.1% | $0.19 |    $0.03 |     2.5 |
|   3 | codex  |        7 |   0 |       11 |   3 |   3 |       12.0 |    1.0 |     6.3% | $0.21 |    $0.05 |     2.1 |
|   4 | codex  |        4 |   4 |       15 |   7 |   3 |       21.1 |    6.1 |    19.4% | $0.21 |    $0.05 |     1.1 |
|   5 | codex  |        5 |   1 |       16 |   4 |   7 |       16.9 |    0.9 |     6.5% | $0.21 |    $0.06 |     1.0 |
|   6 | codex  |        4 |   1 |       17 |   5 |   4 |       19.6 |    2.6 |    10.2% | $0.23 |    $0.07 |     1.1 |
|   7 | codex  |        3 |   0 |       17 |   4 |   5 |       18.4 |    1.4 |     7.1% | $0.21 |    $0.08 |     0.9 |
|   8 | codex  |        2 |   2 |       18 |   5 |   5 |       20.2 |    2.2 |     9.5% | $0.24 |    $0.09 |     1.2 |
|   9 | codex  |        2 |   0 |       18 |   4 |   6 |       19.2 |    1.2 |     6.9% | $0.24 |    $0.10 |     1.1 |
|  10 | codex  |        2 |   0 |       18 |   4 |   5 |       19.4 |    1.4 |     7.3% | $0.29 |    $0.12 |     1.4 |
|  11 | codex  |        3 |   1 |       19 |   5 |   5 |       21.3 |    2.3 |     9.3% | $0.29 |    $0.13 |     1.6 |
|  12 | codex  |        2 |   1 |       20 |   6 |   5 |       23.3 |    3.3 |    11.1% | $0.31 |    $0.14 |     1.9 |

## Estimates

Chao2 over one source is a floor for what that reviewer can find: its reviews resemble each other, so it misses
the same things every time. Chapman between two sources is better while they find different kinds of defect.

| over        | estimator | occasions | distinct | est. total | unseen | next-new | overlap |
|-------------|-----------|----------:|---------:|-----------:|-------:|---------:|--------:|
| codex       | Chao2     |         5 |        3 |        3.8 |    0.8 |    19.0% |       – |
| all sources | Chao2     |        12 |       20 |       12.0 |    3.3 |    11.1% |       – |

## Defects

Each source's column counts the occasions that found the defect.

| id  | defect                                                                                                                                  | where                                               | first | codex | severity |
|-----|-----------------------------------------------------------------------------------------------------------------------------------------|-----------------------------------------------------|------:|------:|----------|
| D1  | Empty kind values bypass the exactly-one-kind check                                                                                     | internal/spec/watch/watch.go:105 (watchFromRaw)     |     1 |     3 | medium   |
| D2  | Empty qualifier values bypass kind restrictions and timeout validation                                                                  | internal/spec/watch/watch.go:121 (watchFromRaw)     |     1 |     3 | medium   |
| D3  | Unsupported json qualifiers are accepted when set to false                                                                              | internal/spec/watch/validate.go:52 (Watch.Validate) |     1 |     3 | medium   |
| D4  | HTTP watches accept endpoints without a scheme                                                                                          | internal/spec/watch/validate.go:41 (Watch.Validate) |     1 |     3 | medium   |
| D5  | Run watches accept an empty executable name                                                                                             | internal/spec/watch/validate.go:49 (Watch.Validate) |     1 |     3 | medium   |
| D6  | Null argv elements disappear before validation                                                                                          | internal/spec/watch/watch.go:79 (Parse)             |     1 |     2 | medium   |
| D7  | Shape field names can shadow the types used by their Swift decoder                                                                      | internal/spec/watch/validate.go:82 (validateType)   |     1 |     1 | medium   |
| D8  | Duplicate watch names are accepted and reach Swift as duplicate properties                                                              | internal/spec/watch/watch.go:76 (Parse)             |     2 |     1 | medium   |
| D9  | Duplicate shape fields are accepted and reach Swift as duplicate properties and coding keys                                             | internal/spec/watch/shape.go:85 (parseType)         |     2 |     1 | medium   |
| D10 | Watch names beginning with an underscore and digit pass validation but generate invalid Swift                                           | internal/spec/watch/validate.go:43 (Validate)       |     2 |     2 | medium   |
| D11 | YAML scalar coercion turns invalid watch inputs into argv and paths instead of rejecting them                                           | internal/spec/watch/watch.go:57 (rawWatch)          |     2 |     2 | medium   |
| D12 | Run watches accept command names that the runtime consumes as env syntax                                                                | internal/spec/watch/validate.go:49 (Watch.Validate) |     4 |     3 | medium   |
| D13 | Watch argv holes are passed literally to the command                                                                                    | internal/spec/watch/watch.go:134 (watchFromRaw)     |     4 |     2 | medium   |
| D14 | A watch can build with a path containing a NUL                                                                                          | internal/spec/watch/watch.go:141 (watchFromRaw)     |     4 |     4 | low      |
| D15 | An HTTP watch accepts a port outside the TCP port range                                                                                 | internal/spec/watch/validate.go:54 (Watch.Validate) |     4 |     4 | medium   |
| D16 | YAML merge keys work in watch options but fail in shapes                                                                                | internal/spec/watch/shape.go:85 (parseType)         |     5 |     1 | low      |
| D17 | A shape field named rawValue passes validation but generates an invalid Swift raw-value enum                                            | internal/spec/watch/validate.go:83 (validateType)   |     6 |     2 | medium   |
| D18 | Run watch validation strips literal braces before identifying the command, so it checks a different command name than the one that runs | internal/spec/watch/validate.go:50 (Watch.Validate) |     8 |     5 | medium   |
| D19 | An HTTP watch accepts an unbracketed host with two ports                                                                                | internal/spec/watch/validate.go:55 (Watch.Validate) |     8 |     4 | medium   |
| D20 | A shape scalar tagged as null is accepted as a declared type                                                                            | internal/spec/watch/shape.go:66 (parseType)         |    11 |     1 | low      |
| D21 | An encoded blank path bypasses the required watch value check                                                                           | internal/spec/watch/watch.go:159 (text)             |    12 |     1 | low      |
