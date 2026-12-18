# celswift: saturation

Repeated blind reviews of the area `celswift` (5 files, 985 lines) at the frozen commit
`8100e1b922`, with no fixes between them, from `codex`.
Each occasion is one review, or one ingested report; its findings are matched against the ledger of distinct
defects so far. Reviews stop once fewer than 1 defect per thousand lines is estimated unseen, the chance that the next occasion
finds something new falls under 20%, the next defect would cost over $1.21, or 40 occasions have run.
Stopped: the next occasion's chance of a new finding is under 20% (13.7%). The next defect should cost about $0.23. `skulkr scour report celswift` rewrites this file from the ledger.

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

## Estimates

Chao2 over one source is a floor for what that reviewer can find: its reviews resemble each other, so it misses
the same things every time. Chapman between two sources is better while they find different kinds of defect.

| over        | estimator | occasions | distinct | est. total | unseen | next-new | overlap |
|-------------|-----------|----------:|---------:|-----------:|-------:|---------:|--------:|
| codex       | Chao2     |         4 |       10 |       12.3 |    2.3 |    13.7% |       – |
| all sources | Chao2     |         4 |       10 |        4.0 |    2.3 |    13.7% |       – |

## Defects

Each source's column counts the occasions that found the defect.

| id  | defect                                                                       | where                                                  | first | codex | severity |
|-----|------------------------------------------------------------------------------|--------------------------------------------------------|------:|------:|----------|
| D1  | Whole-number double literals are emitted as Swift integers                   | internal/celswift/lower.go:162 (literal)               |     1 |     4 | medium   |
| D2  | An invalid dynamic index can select a real row from a declared list          | internal/celswift/calls.go:29 (lowerIndex)             |     1 |     4 | medium   |
| D3  | String predicates accept statically non-string arguments                     | internal/celswift/calls.go:118 (lowerStringMethod)     |     1 |     1 | medium   |
| D4  | Untyped membership can match an array or object despite the scalar-only rule | internal/celswift/calls.go:66 (lowerIn)                |     1 |     3 | medium   |
| D5  | Presence checks on untyped JSON treat explicit null as an absent key         | internal/celswift/lower.go:194 (lowerSelect)           |     1 |     4 | medium   |
| D6  | String size counts grapheme clusters instead of CEL code points              | internal/celswift/calls.go:82 (lowerSize)              |     1 |     4 | medium   |
| D7  | A comment inside a multiline template hole can hide its closing delimiter    | internal/celswift/template.go:131 (holeEnd)            |     2 |     2 | low      |
| D8  | Consecutive negations get erased before operand types are validated          | internal/celswift/lower.go:103 (lowerString)           |     2 |     1 | low      |
| D9  | Mixed comparisons round fractional watch values to integer thresholds        | internal/celswift/coerce.go:98 (coerceTo)              |     3 |     1 | medium   |
| D10 | Escaped control characters can become illegal Swift source                   | internal/celswift/template.go:118 (escapeInterpolated) |     3 |     1 | low      |
