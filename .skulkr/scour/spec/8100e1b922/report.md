# spec: saturation

Repeated blind reviews of the area `spec` (5 files, 640 lines) at the frozen commit
`8100e1b922`, with no fixes between them, from `codex`.
Each occasion is one review, or one ingested report; its findings are matched against the ledger of distinct
defects so far. Reviews stop once fewer than 1 defect per thousand lines is estimated unseen, the chance that the next occasion
finds something new falls under 20%, the next defect would cost over $0.25, or 40 occasions have run.
Stopped: D25 has been found 5 times, so it goes to a spot fix first. The next defect should cost about $0.54. `skulkr ledger report spec` rewrites this file from the ledger.

## Yield by occasion

The estimates on each row are Chao2 over every occasion up to it. "Unseen" is the estimated number of defects no
occasion has found; "next-new" is the chance the next occasion's finding is one of them. "$/defect" is what every
occasion up to the row has cost, divided by the distinct defects found so far.

|   # | source | findings | new | distinct |  Q1 |  Q2 | est. total | unseen | next-new |  cost | $/defect | minutes |
|----:|--------|---------:|----:|---------:|----:|----:|-----------:|-------:|---------:|------:|---------:|--------:|
|   1 | codex  |       11 |  11 |       11 |  11 |   0 |          – |      – |        – | $0.26 |    $0.02 |     3.5 |
|   2 | codex  |        7 |   1 |       12 |   6 |   6 |       13.5 |    1.5 |    11.1% | $0.19 |    $0.04 |     3.3 |
|   3 | codex  |        6 |   0 |       12 |   4 |   4 |       13.3 |    1.3 |     8.3% | $0.23 |    $0.06 |     3.8 |
|   4 | codex  |        6 |   6 |       18 |  10 |   4 |       27.4 |    9.4 |    26.3% | $0.27 |    $0.05 |     1.4 |
|   5 | codex  |        5 |   1 |       19 |   6 |   9 |       20.6 |    1.6 |     9.5% | $0.28 |    $0.06 |     1.4 |
|   6 | codex  |        4 |   2 |       21 |   8 |   7 |       24.8 |    3.8 |    14.8% | $0.28 |    $0.07 |     1.3 |
|   7 | codex  |        5 |   1 |       22 |   8 |   6 |       26.6 |    4.6 |    14.2% | $0.24 |    $0.08 |     1.3 |
|   8 | codex  |        4 |   1 |       23 |   9 |   6 |       28.9 |    5.9 |    15.4% | $0.26 |    $0.09 |     1.3 |
|   9 | codex  |        6 |   0 |       23 |   6 |   9 |       24.8 |    1.8 |     7.9% | $0.24 |    $0.10 |     1.2 |
|  10 | codex  |        4 |   4 |       27 |  10 |   9 |       32.0 |    5.0 |    14.1% | $0.39 |    $0.10 |     2.4 |
|  11 | codex  |        5 |   3 |       29 |  10 |  11 |       33.1 |    4.1 |    13.0% | $0.48 |    $0.11 |     2.7 |
|  12 | codex  |        3 |   0 |       29 |   8 |  12 |       31.4 |    2.4 |     9.5% | $0.39 |    $0.12 |     2.2 |
|  13 | codex  |        4 |   1 |       30 |   9 |  11 |       33.4 |    3.4 |    10.8% | $0.33 |    $0.13 |     1.9 |
|  14 | codex  |        3 |   0 |       30 |   9 |  11 |       33.4 |    3.4 |    10.7% | $0.37 |    $0.14 |     2.0 |

## Estimates

Chao2 over one source is a floor for what that reviewer can find: its reviews resemble each other, so it misses
the same things every time. Chapman between two sources is better while they find different kinds of defect.

| over        | estimator | occasions | distinct | est. total | unseen | next-new | overlap |
|-------------|-----------|----------:|---------:|-----------:|-------:|---------:|--------:|
| codex       | Chao2     |         5 |        7 |        8.8 |    1.8 |    14.1% |       – |
| all sources | Chao2     |        14 |       30 |       14.0 |    3.4 |    10.7% |       – |

## Defects

Each source's column counts the occasions that found the defect.

| id  | defect                                                                                               | where                                          | first | codex | severity |
|-----|------------------------------------------------------------------------------------------------------|------------------------------------------------|------:|------:|----------|
| D1  | A second YAML document is silently ignored                                                           | internal/spec/spec.go:97 (ParseWith)           |     1 |     3 | medium   |
| D2  | Missing status artwork is reported against the expanded rule index                                   | internal/spec/icons.go:19 (Icons)              |     1 |     2 | low      |
| D3  | An explicit empty window size silently selects the default                                           | internal/spec/window.go:69 (parseWindow)       |     1 |     3 | low      |
| D4  | Fractional window dimensions are silently truncated                                                  | internal/spec/window.go:40 (parseWindow)       |     1 |     2 | low      |
| D5  | Zoom bounds can make Actual Size display a scaled page                                               | internal/spec/window.go:105 (Window.validate)  |     1 |     3 | medium   |
| D6  | An unsupported window URL scheme builds a window that cannot load                                    | internal/spec/window.go:86 (Window.validate)   |     1 |     3 | medium   |
| D7  | A run action accepts an empty executable name                                                        | internal/spec/validate.go:121 (validateAction) |     1 |     2 | low      |
| D8  | A POST action accepts a literal target that cannot make an HTTP request                              | internal/spec/validate.go:125 (validateAction) |     1 |     2 | medium   |
| D9  | An explicit empty quit condition becomes an unconditional prompt                                     | internal/spec/validate.go:208 (validateQuit)   |     1 |     1 | low      |
| D10 | An explicit empty status condition becomes a catch-all                                               | internal/spec/validate.go:84 (validate)        |     1 |     1 | low      |
| D11 | Outlet expansion can discard a submenu before its expressions are checked                            | internal/spec/spec.go:173 (ParseWith)          |     1 |     1 | low      |
| D12 | App string fields accept unquoted numbers and booleans                                               | internal/spec/spec.go:110 (ParseWith)          |     2 |     1 | low      |
| D13 | YAML 1.1 boolean spellings silently change the app gutter                                            | internal/spec/spec.go:162 (ParseWith)          |     4 |     4 | low      |
| D14 | Uninstall accepts the first app identity in a multi-document file                                    | internal/spec/spec.go:87 (ParseIdentity)       |     4 |     1 | medium   |
| D15 | Window URL validation accepts an impossible TCP port                                                 | internal/spec/window.go:107 (Window.validate)  |     4 |     5 | medium   |
| D16 | A null zoom declaration silently disables zoom controls                                              | internal/spec/window.go:75 (parseWindow)       |     4 |     5 | low      |
| D17 | An explicitly blank window title is replaced by the app name                                         | internal/spec/window.go:72 (parseWindow)       |     4 |     5 | low      |
| D18 | POST URL validation rejects a hole that supplies a percent escape                                    | internal/spec/validate.go:149 (checkPostURL)   |     4 |     2 | low      |
| D19 | An out-of-range port in a POST action's target URL passes build validation                           | internal/spec/window.go:107 (Window.validate)  |     5 |     1 | medium   |
| D20 | A POST URL with a templated scheme bypasses the missing-host check and passes validation             | internal/spec/validate.go:143 (checkPostURL)   |     6 |     2 | medium   |
| D21 | An explicit null app gutter silently enables the gutter instead of being rejected                    | internal/spec/spec.go:162 (ParseWith)          |     6 |     2 | low      |
| D22 | POST URL validation rejects a hole that supplies the authority delimiter after a literal scheme      | internal/spec/validate.go:148 (checkPostURL)   |     7 |     2 | low      |
| D23 | A POST URL template whose scheme has a fixed invalid prefix before a hole bypasses scheme validation | internal/spec/validate.go:144 (checkPostURL)   |     8 |     2 | medium   |
| D24 | Duplicate non-identity app keys make identity parsing fail and block uninstall                       | internal/spec/spec.go:90 (ParseIdentity)       |    10 |     2 | medium   |
| D25 | Interpolated quit button labels can expand to impersonate Cancel or be blank, bypassing validation   | internal/spec/validate.go:242 (validateQuit)   |    10 |     5 | medium   |
| D26 | POST URL validation rejects an interpolated port suffix after an IPv6 host                           | internal/spec/validate.go:152 (validateAction) |    10 |     1 | low      |
| D27 | The global app hotkey can shadow a menu item's identical shortcut without being rejected             | internal/spec/validate.go:105 (validateItems)  |    10 |     2 | medium   |
| D28 | An interpolated program name in a run action is rejected as an empty command                         | internal/spec/validate.go:145 (validateAction) |    11 |     3 | medium   |
| D29 | A window accepts CEL holes and emits their source as literal text                                    | internal/spec/window.go:63 (parseWindow)       |    11 |     4 | medium   |
| D30 | POST URL validation rejects a hole that supplies an entire bracketed IPv6 address                    | internal/spec/validate.go:152 (validateAction) |    11 |     1 | low      |
| D31 | The window parser rejects a zoom range that the schemas accept                                       | internal/spec/window.go:175 (validate)         |    13 |     1 | low      |
