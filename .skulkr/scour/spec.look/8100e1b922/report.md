# spec.look: saturation

Repeated blind reviews of the area `spec.look` (4 files, 508 lines) at the frozen commit
`8100e1b922`, with no fixes between them, from `codex`.
Each occasion is one review, or one ingested report; its findings are matched against the ledger of distinct
defects so far. Reviews stop once fewer than 1 defect per thousand lines is estimated unseen, the chance that the next occasion
finds something new falls under 20%, the next defect would cost over $0.26, or 40 occasions have run.
Stopped: the next defect would cost about $0.50, over the limit of $0.26 (4× the $0.07 going rate). The next defect should cost about $0.50. `skulkr ledger report spec.look` rewrites this file from the ledger.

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
|   5 | codex  |       14 |  14 |       26 |  18 |   4 |       58.4 |   32.4 |    40.5% | $0.28 |    $0.04 |     1.6 |
|   6 | codex  |       10 |   2 |       28 |  12 |  12 |       33.0 |    5.0 |    17.1% | $0.24 |    $0.05 |     1.1 |
|   7 | codex  |        8 |   1 |       29 |  10 |  11 |       32.9 |    3.9 |    12.6% | $0.27 |    $0.06 |     1.3 |
|   8 | codex  |       11 |   1 |       30 |   9 |   9 |       33.9 |    3.9 |    10.1% | $0.22 |    $0.06 |     1.3 |
|   9 | codex  |        8 |   0 |       30 |   9 |   7 |       35.1 |    5.1 |     9.8% | $0.24 |    $0.07 |     1.1 |
|  10 | codex  |        2 |   2 |       32 |  11 |   7 |       39.8 |    7.8 |    12.2% | $0.30 |    $0.07 |     1.4 |
|  11 | codex  |        2 |   2 |       33 |  12 |   7 |       42.4 |    9.4 |    13.4% | $0.35 |    $0.08 |     1.5 |
|  12 | codex  |        1 |   0 |       33 |  11 |   8 |       39.9 |    6.9 |    12.0% | $0.34 |    $0.09 |     1.5 |
|  13 | codex  |        1 |   1 |       33 |  11 |   8 |       40.0 |    7.0 |    12.1% | $0.32 |    $0.10 |     1.5 |
|  14 | codex  |        1 |   0 |       33 |  10 |   9 |       38.2 |    5.2 |    10.7% | $0.30 |    $0.11 |     1.4 |
|  15 | codex  |        1 |   0 |       33 |  10 |   9 |       38.2 |    5.2 |    10.8% | $0.35 |    $0.12 |     1.9 |
|  16 | codex  |        2 |   1 |       34 |  11 |   9 |       40.3 |    6.3 |    11.9% | $0.32 |    $0.13 |     1.8 |

## Estimates

Chao2 over one source is a floor for what that reviewer can find: its reviews resemble each other, so it misses
the same things every time. Chapman between two sources is better while they find different kinds of defect.

| over        | estimator | occasions | distinct | est. total | unseen | next-new | overlap |
|-------------|-----------|----------:|---------:|-----------:|-------:|---------:|--------:|
| codex       | Chao2     |         7 |        4 |        4.9 |    0.9 |    25.0% |       – |
| all sources | Chao2     |        16 |       34 |       16.0 |    6.3 |    11.9% |       – |

## Defects

Each source's column counts the occasions that found the defect.

| id  | defect                                                                               | where                                          | first | codex | severity |
|-----|--------------------------------------------------------------------------------------|------------------------------------------------|------:|------:|----------|
| D1  | Explicit badges reject interpolated placement and plain styling                      | internal/spec/look/badge.go:42 (rawBadge)      |     1 |     4 | medium   |
| D2  | A CEL string containing double braces is mistaken for a badge template               | internal/spec/look/badge.go:60 (ParseBadges)   |     1 |     2 | low      |
| D3  | Asset validation and template lowering disagree on where holes end                   | internal/spec/look/icon.go:106 (parseIconName) |     1 |     4 | medium   |
| D4  | A null status entry becomes a matching rule with no appearance changes               | internal/spec/look/status.go:58 (ParseStatus)  |     1 |     3 | low      |
| D5  | Quoted whitespace lets an out-of-range literal opacity build                         | internal/spec/look/tint.go:157 (ParseTint)     |     1 |     2 | low      |
| D6  | A multiline interpolation is rejected in menu icon and badge colors                  | internal/spec/look/icon.go:116 (checkColor)    |     2 |     2 | low      |
| D7  | An empty status condition becomes an unconditional match                             | internal/spec/look/status.go:70 (ParseStatus)  |     2 |     3 | medium   |
| D8  | An empty status badge expression bypasses build validation                           | internal/spec/look/status.go:70 (ParseStatus)  |     2 |     1 | low      |
| D9  | A blank scalar icon silently drops the requested override                            | internal/spec/look/icon.go:83 (parseIconName)  |     2 |     1 | low      |
| D10 | Hexadecimal opacity literals bypass the range check                                  | internal/spec/look/tint.go:158 (ParseTint)     |     2 |     2 | low      |
| D11 | A boolean icon value builds as an unknown symbol                                     | internal/spec/look/icon.go:78 (parseIconName)  |     3 |     1 | medium   |
| D12 | An icon mapping can specify both forms without being rejected if one value is empty  | internal/spec/look/icon.go:87 (parseIconName)  |     4 |     1 | low      |
| D13 | A merged symbol name can crash perch while parsing an icon                           | internal/spec/look/icon.go:92 (parseIconName)  |     5 |     3 | medium   |
| D14 | A condition hole containing true is rejected beside a badge background               | internal/spec/look/badge.go:107 (parseBadge)   |     5 |     4 | medium   |
| D15 | A null plain flag is silently accepted                                               | internal/spec/look/badge.go:130 (parsePlain)   |     5 |     5 | low      |
| D16 | An unquoted number is accepted as a static asset name                                | internal/spec/look/icon.go:104 (parseIconName) |     5 |     2 | low      |
| D17 | Status symbol mappings bypass the documented icon forms                              | internal/spec/look/icon.go:58 (ParseIcon)      |     5 |     2 | low      |
| D18 | Numeric badge labels bypass the required YAML string type                            | internal/spec/look/badge.go:87 (parseBadge)    |     5 |     3 | low      |
| D19 | Status badge expressions accept unquoted YAML numbers and booleans                   | internal/spec/look/status.go:63 (ParseStatus)  |     5 |     4 | low      |
| D20 | A null or YAML 1.1 word is accepted as status dim                                    | internal/spec/look/status.go:63 (ParseStatus)  |     5 |     5 | low      |
| D21 | A merged blank status badge is silently dropped                                      | internal/spec/look/status.go:69 (ParseStatus)  |     5 |     4 | low      |
| D22 | A null or YAML 1.1 word is accepted as tint menu                                     | internal/spec/look/tint.go:106 (ParseTint)     |     5 |     5 | low      |
| D23 | A merged blank tint style bypasses the explicit-value check                          | internal/spec/look/tint.go:109 (ParseTint)     |     5 |     2 | low      |
| D24 | A merged asset is silently discarded when the icon also specifies a symbol           | internal/spec/look/icon.go:86 (parseIconName)  |     5 |     4 | medium   |
| D25 | A merged blank badge position silently defaults to end                               | internal/spec/look/badge.go:110 (parseBadge)   |     5 |     1 | low      |
| D26 | Status when accepts a YAML boolean where the schema requires CEL source text         | internal/spec/look/status.go:71 (ParseStatus)  |     5 |     1 | low      |
| D27 | A valid icon inherited through a YAML merge is rejected                              | internal/spec/look/icon.go:84 (parseIconName)  |     6 |     1 | medium   |
| D28 | A merged non-string badge symbol bypasses validation                                 | internal/spec/look/badge.go:93 (parseBadge)    |     6 |     1 | low      |
| D29 | A YAML binary number is rejected as a tint opacity expression                        | internal/spec/look/tint.go:162 (ParseTint)     |     7 |     3 | low      |
| D30 | An explicit null icon color is silently ignored                                      | internal/spec/look/icon.go:120 (checkColor)    |     8 |     1 | low      |
| D31 | A literal plain badge accepts an explicitly empty background instead of rejecting it | internal/spec/look/badge.go:114 (parseBadge)   |    10 |     1 | low      |
| D32 | A binary-tagged whitespace icon name bypasses the required icon-name check           | internal/spec/look/icon.go:111 (parseIconName) |    10 |     2 | low      |
| D33 | Search fields silently accept and discard an explicit empty badge list               | internal/spec/look/badge.go:21 (Badges.IsZero) |    11 |     2 | low      |
| D34 | A literal newline can satisfy the badge content check and leave an empty menu row    | internal/spec/look/badge.go:102 (parseBadge)   |    11 |     2 | low      |
| D35 | Unquoted YAML dates bypass the look fields' string checks                            | internal/spec/look/icon.go:64 (text)           |    13 |     2 | low      |
| D36 | A literal badge position outside start and end fails instead of defaulting to end    | internal/spec/look/badge.go:124 (parseBadge)   |    16 |     1 | low      |
