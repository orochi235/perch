# celswift: saturation

Repeated blind reviews of the area `celswift` (5 files, 985 lines) at the frozen commit
`8100e1b922`, with no fixes between them, from `codex`.
Each occasion is one review, or one ingested report; its findings are matched against the ledger of distinct
defects so far. Reviews stop once fewer than 1 defect per thousand lines is estimated unseen, the chance that the next occasion
finds something new falls under 20%, the next defect would cost over $0.26, or 40 occasions have run.
Stopped: D19 has been found 5 times, so it goes to a spot fix first. The next defect should cost about $0.48. `skulkr ledger report celswift` rewrites this file from the ledger.

## Yield by occasion

The estimates on each row are Chao2 over every occasion up to it. "Unseen" is the estimated number of defects no
occasion has found; "next-new" is the chance the next occasion's finding is one of them. "$/defect" is what every
occasion up to the row has cost, divided by the distinct defects found so far.

|   # | source | findings | new | distinct |  Q1 |  Q2 | est. total | unseen | next-new |  cost | $/defect | minutes |
|----:|--------|---------:|----:|---------:|----:|----:|-----------:|-------:|---------:|------:|---------:|--------:|
|   1 | codex  |        6 |   6 |        6 |   6 |   0 |          – |      – |        – | $0.14 |    $0.02 |     2.8 |
|   2 | codex  |        7 |   2 |        8 |   3 |   5 |        8.4 |    0.5 |     5.3% | $0.25 |    $0.05 |     3.6 |
|   3 | codex  |        6 |   2 |       10 |   5 |   1 |       13.3 |    3.3 |    21.9% | $0.20 |    $0.06 |     5.3 |
|   4 | codex  |        6 |   0 |       10 |   4 |   1 |       12.3 |    2.3 |    13.7% | $0.21 |    $0.08 |     4.6 |
|   5 | codex  |        3 |   3 |       13 |   7 |   1 |       21.4 |    8.4 |    23.3% | $0.25 |    $0.08 |     1.3 |
|   6 | codex  |        6 |   3 |       16 |   8 |   3 |       24.9 |    8.9 |    21.1% | $0.26 |    $0.08 |     1.4 |
|   7 | codex  |        3 |   0 |       16 |   7 |   2 |       26.5 |   10.5 |    17.8% | $0.29 |    $0.10 |     1.5 |
|   8 | codex  |        5 |   2 |       18 |   8 |   2 |       32.0 |   14.0 |    18.2% | $0.30 |    $0.11 |     1.4 |
|   9 | codex  |        4 |   0 |       18 |   7 |   3 |       25.3 |    7.3 |    14.1% | $0.22 |    $0.12 |     1.0 |
|  10 | codex  |        2 |   2 |       20 |   9 |   3 |       32.1 |   12.1 |    17.8% | $0.29 |    $0.12 |     2.0 |
|  11 | codex  |        3 |   2 |       22 |  10 |   4 |       33.4 |   11.4 |    18.5% | $0.31 |    $0.12 |     1.8 |
|  12 | codex  |        3 |   1 |       23 |  10 |   4 |       34.5 |   11.5 |    17.6% | $0.31 |    $0.13 |     2.0 |
|  13 | codex  |        3 |   0 |       23 |   8 |   6 |       27.9 |    4.9 |    12.7% | $0.31 |    $0.14 |     1.9 |
|  14 | codex  |        3 |   0 |       23 |   8 |   4 |       30.4 |    7.4 |    12.6% | $0.32 |    $0.16 |     2.1 |

## Estimates

Chao2 over one source is a floor for what that reviewer can find: its reviews resemble each other, so it misses
the same things every time. Chapman between two sources is better while they find different kinds of defect.

| over        | estimator | occasions | distinct | est. total | unseen | next-new | overlap |
|-------------|-----------|----------:|---------:|-----------:|-------:|---------:|--------:|
| codex       | Chao2     |         5 |        6 |        6.8 |    0.8 |     9.5% |       – |
| all sources | Chao2     |        14 |       23 |       14.0 |    7.4 |    12.6% |       – |

## Defects

Each source's column counts the occasions that found the defect.

| id  | defect                                                                                      | where                                                  | first | codex | severity |
|-----|---------------------------------------------------------------------------------------------|--------------------------------------------------------|------:|------:|----------|
| D1  | Whole-number double literals are emitted as Swift integers                                  | internal/celswift/lower.go:162 (literal)               |     1 |     4 | medium   |
| D2  | An invalid dynamic index can select a real row from a declared list                         | internal/celswift/calls.go:29 (lowerIndex)             |     1 |     4 | medium   |
| D3  | String predicates accept statically non-string arguments                                    | internal/celswift/calls.go:118 (lowerStringMethod)     |     1 |     1 | medium   |
| D4  | Untyped membership can match an array or object despite the scalar-only rule                | internal/celswift/calls.go:66 (lowerIn)                |     1 |     3 | medium   |
| D5  | Presence checks on untyped JSON treat explicit null as an absent key                        | internal/celswift/lower.go:194 (lowerSelect)           |     1 |     4 | medium   |
| D6  | String size counts grapheme clusters instead of CEL code points                             | internal/celswift/calls.go:82 (lowerSize)              |     1 |     4 | medium   |
| D7  | A comment inside a multiline template hole can hide its closing delimiter                   | internal/celswift/template.go:131 (holeEnd)            |     2 |     2 | low      |
| D8  | Consecutive negations get erased before operand types are validated                         | internal/celswift/lower.go:103 (lowerString)           |     2 |     1 | low      |
| D9  | Mixed comparisons round fractional watch values to integer thresholds                       | internal/celswift/coerce.go:98 (coerceTo)              |     3 |     1 | medium   |
| D10 | Escaped control characters can become illegal Swift source                                  | internal/celswift/template.go:118 (escapeInterpolated) |     3 |     1 | low      |
| D11 | CEL string comparisons and predicates disagree on canonically equivalent spellings          | internal/celswift/coerce.go:27 (lowerComparison)       |     5 |     5 | medium   |
| D12 | A bare query hole mangles filenames in open actions                                         | internal/celswift/template.go:21 (LowerURL)            |     5 |     1 | medium   |
| D13 | A valid unsigned CEL literal can generate an out-of-range Swift Int                         | internal/celswift/lower.go:150 (literal)               |     5 |     4 | low      |
| D14 | Declared string-list membership uses canonical equality, so distinct CEL strings match      | internal/celswift/calls.go:61 (lowerIn)                |     6 |     1 | medium   |
| D15 | Parenthesizing query bypasses percent-encoding in field URLs                                | internal/celswift/template.go:23 (LowerURL)            |     6 |     4 | medium   |
| D16 | POST key interpolation can silently replace another property                                | internal/celswift/template.go:48 (LowerJSON)           |     6 |     2 | low      |
| D17 | Dynamic string predicates silently stringify non-string values                              | internal/celswift/calls.go:133 (textOperand)           |     8 |     2 | medium   |
| D18 | Mixed equality can disagree with membership for the same values                             | internal/celswift/coerce.go:21 (lowerComparison)       |     8 |     3 | medium   |
| D19 | A field's repeated query holes can grow the generated Swift source exponentially            | internal/celswift/template.go:40 (LowerURL)            |    10 |     5 | medium   |
| D20 | Declaring a double shape changes string conversion for the same JSON number                 | internal/celswift/coerce.go:139 (asString)             |    10 |     3 | medium   |
| D21 | Ordering comparisons treat untyped JSON booleans as numbers when the other operand is typed | internal/celswift/coerce.go:20 (lowerComparison)       |    11 |     1 | medium   |
| D22 | The expression reference promises literals that the lowerer rejects                         | internal/celswift/lower.go:138 (lower)                 |    11 |     2 | low      |
| D23 | Mixed numeric comparisons change thresholds when the literal gains a decimal point          | internal/celswift/coerce.go:21 (lowerComparison)       |    12 |     1 | medium   |
