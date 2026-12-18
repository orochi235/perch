# spec: saturation

Repeated blind reviews of the area `spec` (5 files, 640 lines) at the frozen commit
`8100e1b922`, with no fixes between them, from `codex`.
Each occasion is one review, or one ingested report; its findings are matched against the ledger of distinct
defects so far. Reviews stop once fewer than 1 defect per thousand lines is estimated unseen, the chance that the next occasion
finds something new falls under 20%, the next defect would cost over $1.28, or 40 occasions have run.
Stopped: the next occasion's chance of a new finding is under 20% (8.3%). The next defect should cost about $0.34. `skulkr scour report spec` rewrites this file from the ledger.

## Yield by occasion

The estimates on each row are Chao2 over every occasion up to it. "Unseen" is the estimated number of defects no
occasion has found; "next-new" is the chance the next occasion's finding is one of them. "$/defect" is what every
occasion up to the row has cost, divided by the distinct defects found so far.

|   # | source | findings | new | distinct |  Q1 |  Q2 | est. total | unseen | next-new |  cost | $/defect | minutes |
|----:|--------|---------:|----:|---------:|----:|----:|-----------:|-------:|---------:|------:|---------:|--------:|
|   1 | codex  |       11 |  11 |       11 |  11 |   0 |          – |      – |        – | $0.26 |    $0.02 |     3.5 |
|   2 | codex  |        7 |   1 |       12 |   6 |   6 |       13.5 |    1.5 |    11.1% | $0.19 |    $0.04 |     3.3 |
|   3 | codex  |        6 |   0 |       12 |   4 |   4 |       13.3 |    1.3 |     8.3% | $0.23 |    $0.06 |     3.8 |

## Estimates

Chao2 over one source is a floor for what that reviewer can find: its reviews resemble each other, so it misses
the same things every time. Chapman between two sources is better while they find different kinds of defect.

| over        | estimator | occasions | distinct | est. total | unseen | next-new | overlap |
|-------------|-----------|----------:|---------:|-----------:|-------:|---------:|--------:|
| codex       | Chao2     |         3 |       12 |       13.3 |    1.3 |     8.3% |       – |
| all sources | Chao2     |         3 |       12 |        3.0 |    1.3 |     8.3% |       – |

## Defects

Each source's column counts the occasions that found the defect.

| id  | defect                                                                    | where                                          | first | codex | severity |
|-----|---------------------------------------------------------------------------|------------------------------------------------|------:|------:|----------|
| D1  | A second YAML document is silently ignored                                | internal/spec/spec.go:97 (ParseWith)           |     1 |     3 | medium   |
| D2  | Missing status artwork is reported against the expanded rule index        | internal/spec/icons.go:19 (Icons)              |     1 |     2 | low      |
| D3  | An explicit empty window size silently selects the default                | internal/spec/window.go:69 (parseWindow)       |     1 |     3 | low      |
| D4  | Fractional window dimensions are silently truncated                       | internal/spec/window.go:40 (parseWindow)       |     1 |     2 | low      |
| D5  | Zoom bounds can make Actual Size display a scaled page                    | internal/spec/window.go:105 (Window.validate)  |     1 |     3 | medium   |
| D6  | An unsupported window URL scheme builds a window that cannot load         | internal/spec/window.go:86 (Window.validate)   |     1 |     3 | medium   |
| D7  | A run action accepts an empty executable name                             | internal/spec/validate.go:121 (validateAction) |     1 |     2 | low      |
| D8  | A POST action accepts a literal target that cannot make an HTTP request   | internal/spec/validate.go:125 (validateAction) |     1 |     2 | medium   |
| D9  | An explicit empty quit condition becomes an unconditional prompt          | internal/spec/validate.go:208 (validateQuit)   |     1 |     1 | low      |
| D10 | An explicit empty status condition becomes a catch-all                    | internal/spec/validate.go:84 (validate)        |     1 |     1 | low      |
| D11 | Outlet expansion can discard a submenu before its expressions are checked | internal/spec/spec.go:173 (ParseWith)          |     1 |     1 | low      |
| D12 | App string fields accept unquoted numbers and booleans                    | internal/spec/spec.go:110 (ParseWith)          |     2 |     1 | low      |
