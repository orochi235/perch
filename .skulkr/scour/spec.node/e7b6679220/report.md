# spec.node: saturation

Repeated blind reviews of the area `spec.node` (5 files, 417 lines) at the frozen commit
`e7b6679220`, with no fixes between them, from `codex`.
Each occasion is one review, or one ingested report; its findings are matched against the ledger of distinct
defects so far. Reviews stop once fewer than 1 defect per thousand lines is estimated unseen, the chance that the next occasion
finds something new falls under 20%, the next defect would cost over $0.30, or 40 occasions have run.
Not stopped yet. The next defect should cost about $0.12. `skulkr scour report spec.node` rewrites this file from the ledger.

## Yield by occasion

The estimates on each row are Chao2 over every occasion up to it. "Unseen" is the estimated number of defects no
occasion has found; "next-new" is the chance the next occasion's finding is one of them. "$/defect" is what every
occasion up to the row has cost, divided by the distinct defects found so far.

|   # | source | findings | new | distinct |  Q1 |  Q2 | est. total | unseen | next-new |  cost | $/defect | minutes |
|----:|--------|---------:|----:|---------:|----:|----:|-----------:|-------:|---------:|------:|---------:|--------:|
|   1 | codex  |        8 |   8 |        8 |   8 |   0 |          – |      – |        – | $0.14 |    $0.02 |     2.1 |
|   2 | codex  |        8 |   3 |       11 |   6 |   5 |       12.8 |    1.8 |    14.1% | $0.23 |    $0.03 |     2.6 |
|   3 | codex  |        7 |   2 |       13 |   7 |   2 |       21.2 |    8.2 |    23.7% | $0.21 |    $0.05 |     1.8 |
|   4 | codex  |        7 |   1 |       14 |   7 |   2 |       23.2 |    9.2 |    19.6% | $0.23 |    $0.06 |     1.5 |

## Estimates

Chao2 over one source is a floor for what that reviewer can find: its reviews resemble each other, so it misses
the same things every time. Chapman between two sources is better while they find different kinds of defect.

| over        | estimator | occasions | distinct | est. total | unseen | next-new | overlap |
|-------------|-----------|----------:|---------:|-----------:|-------:|---------:|--------:|
| codex       | Chao2     |         4 |       14 |       23.2 |    9.2 |    19.6% |       – |
| all sources | Chao2     |         4 |       14 |        4.0 |    9.2 |    19.6% |       – |

## Defects

Each source's column counts the occasions that found the defect.

| id  | defect                                                                   | where                                                  | first | codex | severity |
|-----|--------------------------------------------------------------------------|--------------------------------------------------------|------:|------:|----------|
| D1  | Whitespace lets an out-of-range numeric literal bypass validation        | internal/spec/node/number.go:21 (Number)               |     1 |     1 | low      |
| D2  | A boolean can select an outlet whose name happens to spell true or false | internal/spec/node/outlet.go:49 (OutletMark)           |     1 |     4 | low      |
| D3  | POST bodies with numeric mapping keys fail to build                      | internal/spec/node/strict.go:21 (JSON)                 |     1 |     4 | medium   |
| D4  | Plain dates change value when sent in a POST body                        | internal/spec/node/strict.go:21 (JSON)                 |     1 |     1 | medium   |
| D5  | Strict decoding silently removes null arguments from command arrays      | internal/spec/node/strict.go:45 (Strict)               |     1 |     4 | medium   |
| D6  | A documented app filename containing a backslash is rejected             | internal/spec/node/name.go:92 (CheckAppName)           |     1 |     2 | low      |
| D7  | A literal zero font size cannot select the documented menu default       | internal/spec/node/number.go:25 (Number)               |     1 |     4 | medium   |
| D8  | Duplicate keys written through aliases point to the anchor twice         | internal/spec/node/alias.go:63 (aliasResolver.resolve) |     1 |     2 | low      |
| D9  | Hexadecimal literals bypass the menu number range check                  | internal/spec/node/number.go:21 (Number)               |     2 |     3 | low      |
| D10 | A scalar window size is diagnosed as needing a mapping                   | internal/spec/node/strict.go:99 (want)                 |     2 |     1 | low      |
| D11 | Duplicate detection conflates a merge directive with a literal POST key  | internal/spec/node/alias.go:62 (resolve)               |     2 |     1 | low      |
| D12 | A NUL in app.name passes validation but cannot name an executable        | internal/spec/node/name.go:90 (CheckAppName)           |     3 |     1 | low      |
| D13 | The alias budget rejects large documents that contain no aliases         | internal/spec/node/alias.go:36 (aliasResolver.resolve) |     3 |     1 | low      |
| D14 | Window sizes with fractional dimensions are silently truncated           | internal/spec/node/strict.go:45 (Strict)               |     4 |     1 | low      |
