# swift.code: saturation

Repeated blind reviews of the area `swift.code` (3 files, 309 lines) at the frozen commit
`130c31de85`, with no fixes between them, from `codex`.
Each occasion is one review, or one ingested report; its findings are matched against the ledger of distinct
defects so far. Reviews stop once fewer than 1 defect per thousand lines is estimated unseen, the chance that the next occasion
finds something new falls under 20%, the next defect would cost over $0.26, or 40 occasions have run.
Stopped: fewer than 1 defect per thousand lines estimated unseen (0.76). The next defect should cost about $0.34. `skulkr ledger report swift.code` rewrites this file from the ledger.

## Yield by occasion

The estimates on each row are Chao2 over every occasion up to it. "Unseen" is the estimated number of defects no
occasion has found; "next-new" is the chance the next occasion's finding is one of them. "$/defect" is what every
occasion up to the row has cost, divided by the distinct defects found so far.

|   # | source | findings | new | distinct |  Q1 |  Q2 | est. total | unseen | next-new |  cost | $/defect | minutes |
|----:|--------|---------:|----:|---------:|----:|----:|-----------:|-------:|---------:|------:|---------:|--------:|
|   1 | codex  |        4 |   4 |        4 |   4 |   0 |          – |      – |        – | $0.17 |    $0.04 |     1.3 |
|   2 | codex  |        3 |   1 |        5 |   3 |   2 |        6.1 |    1.1 |    18.4% | $0.20 |    $0.07 |     1.1 |
|   3 | codex  |        4 |   0 |        5 |   0 |   4 |        5.0 |    0.0 |     0.0% | $0.21 |    $0.12 |     2.4 |
|   4 | codex  |        1 |   1 |        6 |   1 |   4 |        6.1 |    0.1 |     2.3% | $0.23 |    $0.14 |     1.3 |
|   5 | codex  |        2 |   1 |        7 |   1 |   5 |        7.1 |    0.1 |     2.0% | $0.27 |    $0.15 |     1.7 |
|   6 | codex  |        1 |   0 |        7 |   0 |   6 |        7.0 |    0.0 |     0.0% | $0.23 |    $0.19 |     1.4 |
|   7 | codex  |        1 |   1 |        8 |   1 |   6 |        8.1 |    0.1 |     2.1% | $0.32 |    $0.20 |     2.0 |
|   8 | codex  |        2 |   1 |        9 |   1 |   7 |        9.1 |    0.1 |     1.9% | $0.28 |    $0.21 |     1.9 |
|   9 | codex  |        2 |   2 |       11 |   3 |   7 |       11.6 |    0.6 |     9.5% | $0.29 |    $0.20 |     1.8 |
|  10 | codex  |        1 |   0 |       11 |   3 |   6 |       11.7 |    0.7 |     9.9% | $0.29 |    $0.23 |     1.6 |
|  11 | codex  |        1 |   0 |       11 |   3 |   6 |       11.7 |    0.7 |     9.7% | $0.30 |    $0.25 |     1.9 |
|  12 | codex  |        2 |   0 |       11 |   2 |   7 |       11.3 |    0.3 |     5.1% | $0.30 |    $0.28 |     1.6 |
|  13 | codex  |        2 |   2 |       13 |   4 |   7 |       14.1 |    1.1 |    11.9% | $0.34 |    $0.26 |     2.3 |
|  14 | codex  |        2 |   0 |       13 |   2 |   9 |       13.2 |    0.2 |     4.2% | $0.26 |    $0.28 |     1.8 |
|  15 | codex  |        1 |   0 |       13 |   2 |   8 |       13.2 |    0.2 |     4.4% | $0.31 |    $0.31 |     1.8 |

## Estimates

Chao2 over one source is a floor for what that reviewer can find: its reviews resemble each other, so it misses
the same things every time. Chapman between two sources is better while they find different kinds of defect.

| over        | estimator | occasions | distinct | est. total | unseen | next-new | overlap |
|-------------|-----------|----------:|---------:|-----------:|-------:|---------:|--------:|
| codex       | Chao2     |         3 |        2 |        2.0 |    0.0 |     0.0% |       – |
| all sources | Chao2     |        15 |       13 |       15.0 |    0.2 |     4.4% |       – |

## Defects

Each source's column counts the occasions that found the defect.

| id  | defect                                                                                                                                 | where                                                              | first | codex | severity |
|-----|----------------------------------------------------------------------------------------------------------------------------------------|--------------------------------------------------------------------|------:|------:|----------|
| D1  | Watch names beginning with an underscore and digit emit invalid Swift type names                                                       | internal/backend/swiftappkit/swift/shapes.go:28 (NameStructs)      |     1 |     2 | medium   |
| D2  | An underscore-only watch can shadow Foundation.Data throughout the app                                                                 | internal/backend/swiftappkit/swift/shapes.go:31 (NameStructs)      |     1 |     2 | medium   |
| D3  | Shape properties can shadow the metatypes used by their decoder                                                                        | internal/backend/swiftappkit/swift/shapes.go:168 (emitObjects)     |     1 |     2 | medium   |
| D4  | Localized app names lose their first character in the window autosave key                                                              | internal/backend/swiftappkit/swift/code.go:65 (Exported)           |     1 |     3 | medium   |
| D5  | An empty object shape decodes scalars and arrays as valid objects                                                                      | internal/backend/swiftappkit/swift/shapes.go:146 (emitObjects)     |     2 |     2 | low      |
| D6  | Adding a watch can generate a Swift type name that redeclares a hand-written Swift action type                                         | internal/backend/swiftappkit/swift/shapes.go:42 (NameStructs)      |     4 |     2 | medium   |
| D7  | A declared JSON key named rawValue generates an invalid Swift enum case                                                                | internal/backend/swiftappkit/swift/shapes.go:235 (emitObjects)     |     5 |     2 | medium   |
| D8  | A failed watch with a declared shape exposes zero values where the schema promises null                                                | internal/backend/swiftappkit/swift/shapes.go:329 (DataTypeAndZero) |     7 |     5 | medium   |
| D9  | A watch can generate a Swift type name already declared in hand-written Swift, causing a redeclaration                                 | internal/backend/swiftappkit/swift/shapes.go:32 (NameStructs)      |     8 |     1 | medium   |
| D10 | A Swift action type named Decoder shadows the standard Decoder protocol that generated shapes refer to, breaking every generated shape | internal/backend/swiftappkit/swift/shapes.go:284 (emitObjects)     |     9 |     2 | low      |
| D11 | A watch can generate a shape whose name shadows an imported Swift type used by an action                                               | internal/backend/swiftappkit/swift/shapes.go:51 (NameStructs)      |     9 |     1 | low      |
| D12 | A Swift action type named CodingKey shadows the standard CodingKey protocol that generated shapes refer to, breaking shaped watches    | internal/backend/swiftappkit/swift/shapes.go:280 (emitObjects)     |    13 |     3 | medium   |
| D13 | A Swift action type named Swift hides the Swift module that generated decoders use to qualify standard types                           | internal/backend/swiftappkit/swift/shapes.go:290 (emitObjects)     |    13 |     2 | low      |
