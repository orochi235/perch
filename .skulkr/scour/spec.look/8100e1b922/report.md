# spec.look: saturation

Repeated blind reviews of the area `spec.look` (4 files, 508 lines) at the frozen commit
`8100e1b922`, with no fixes between them, from `codex`.
Each occasion is one review, or one ingested report; its findings are matched against the ledger of distinct
defects so far. Reviews stop once fewer than 1 defect per thousand lines is estimated unseen, the chance that the next occasion
finds something new falls under 20%, the next defect would cost over $1.28, or 40 occasions have run.
Stopped: the next occasion's chance of a new finding is under 20% (9.2%). The next defect should cost about $0.34. `skulkr scour report spec.look` rewrites this file from the ledger.

## Yield by occasion

The estimates on each row are Chao2 over every occasion up to it. "Unseen" is the estimated number of defects no
occasion has found; "next-new" is the chance the next occasion's finding is one of them. "$/defect" is what every
occasion up to the row has cost, divided by the distinct defects found so far.

|   # | source | findings | new | distinct |  Q1 |  Q2 | est. total | unseen | next-new |  cost | $/defect | minutes |
|----:|--------|---------:|----:|---------:|----:|----:|-----------:|-------:|---------:|------:|---------:|--------:|
|   1 | codex  |        5 |   5 |        5 |   5 |   0 |          – |      – |        – | $0.15 |    $0.03 |     1.3 |
|   2 | codex  |        8 |   5 |       10 |   8 |   2 |       18.0 |    8.0 |    44.4% | $0.23 |    $0.04 |     2.8 |
|   3 | codex  |        7 |   1 |       11 |   6 |   3 |       15.0 |    4.0 |    22.2% | $0.20 |    $0.05 |     1.4 |
|   4 | codex  |        9 |   1 |       12 |   4 |   4 |       13.5 |    1.5 |     9.2% | $0.22 |    $0.07 |     2.7 |

## Estimates

Chao2 over one source is a floor for what that reviewer can find: its reviews resemble each other, so it misses
the same things every time. Chapman between two sources is better while they find different kinds of defect.

| over        | estimator | occasions | distinct | est. total | unseen | next-new | overlap |
|-------------|-----------|----------:|---------:|-----------:|-------:|---------:|--------:|
| codex       | Chao2     |         4 |       12 |       13.5 |    1.5 |     9.2% |       – |
| all sources | Chao2     |         4 |       12 |        4.0 |    1.5 |     9.2% |       – |

## Defects

Each source's column counts the occasions that found the defect.

| id  | defect                                                                              | where                                          | first | codex | severity |
|-----|-------------------------------------------------------------------------------------|------------------------------------------------|------:|------:|----------|
| D1  | Explicit badges reject interpolated placement and plain styling                     | internal/spec/look/badge.go:42 (rawBadge)      |     1 |     4 | medium   |
| D2  | A CEL string containing double braces is mistaken for a badge template              | internal/spec/look/badge.go:60 (ParseBadges)   |     1 |     2 | low      |
| D3  | Asset validation and template lowering disagree on where holes end                  | internal/spec/look/icon.go:106 (parseIconName) |     1 |     4 | medium   |
| D4  | A null status entry becomes a matching rule with no appearance changes              | internal/spec/look/status.go:58 (ParseStatus)  |     1 |     3 | low      |
| D5  | Quoted whitespace lets an out-of-range literal opacity build                        | internal/spec/look/tint.go:157 (ParseTint)     |     1 |     2 | low      |
| D6  | A multiline interpolation is rejected in menu icon and badge colors                 | internal/spec/look/icon.go:116 (checkColor)    |     2 |     2 | low      |
| D7  | An empty status condition becomes an unconditional match                            | internal/spec/look/status.go:70 (ParseStatus)  |     2 |     3 | medium   |
| D8  | An empty status badge expression bypasses build validation                          | internal/spec/look/status.go:70 (ParseStatus)  |     2 |     1 | low      |
| D9  | A blank scalar icon silently drops the requested override                           | internal/spec/look/icon.go:83 (parseIconName)  |     2 |     1 | low      |
| D10 | Hexadecimal opacity literals bypass the range check                                 | internal/spec/look/tint.go:158 (ParseTint)     |     2 |     2 | low      |
| D11 | A boolean icon value builds as an unknown symbol                                    | internal/spec/look/icon.go:78 (parseIconName)  |     3 |     1 | medium   |
| D12 | An icon mapping can specify both forms without being rejected if one value is empty | internal/spec/look/icon.go:87 (parseIconName)  |     4 |     1 | low      |
