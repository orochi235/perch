# spec.template: saturation

Repeated blind reviews of the area `spec.template` (6 files, 798 lines) at the frozen commit
`e7b6679220`, with no fixes between them, from `codex`.
Each occasion is one review, or one ingested report; its findings are matched against the ledger of distinct
defects so far. Reviews stop once fewer than 1 defect per thousand lines is estimated unseen, the chance that the next occasion
finds something new falls under 20%, the next defect would cost over $0.22, or 40 occasions have run.
Stopped: D13 has been found 5 times, so it goes to a spot fix first. The next defect should cost about $0.24. `skulkr scour report spec.template` rewrites this file from the ledger.

## Yield by occasion

The estimates on each row are Chao2 over every occasion up to it. "Unseen" is the estimated number of defects no
occasion has found; "next-new" is the chance the next occasion's finding is one of them. "$/defect" is what every
occasion up to the row has cost, divided by the distinct defects found so far.

|   # | source | findings | new | distinct |  Q1 |  Q2 | est. total | unseen | next-new |  cost | $/defect | minutes |
|----:|--------|---------:|----:|---------:|----:|----:|-----------:|-------:|---------:|------:|---------:|--------:|
|   1 | codex  |        5 |   5 |        5 |   5 |   0 |          – |      – |        – | $0.15 |    $0.03 |     1.6 |
|   2 | codex  |        6 |   3 |        7 |   4 |   3 |        8.3 |    1.3 |    16.0% | $0.20 |    $0.05 |     2.0 |
|   3 | codex  |        7 |   0 |        7 |   1 |   3 |        7.1 |    0.1 |     1.6% | $0.26 |    $0.09 |     2.4 |
|   4 | codex  |        6 |   5 |       12 |   6 |   3 |       16.5 |    4.5 |    21.4% | $0.26 |    $0.07 |     1.7 |
|   5 | codex  |        3 |   1 |       13 |   5 |   5 |       15.0 |    2.0 |    13.9% | $0.24 |    $0.09 |     1.1 |
|   6 | codex  |        4 |   1 |       14 |   5 |   5 |       16.1 |    2.1 |    13.2% | $0.27 |    $0.10 |     1.3 |
|   7 | codex  |        4 |   1 |       15 |   5 |   5 |       17.1 |    2.1 |    12.1% | $0.26 |    $0.11 |     1.3 |
|   8 | codex  |        3 |   1 |       16 |   6 |   5 |       19.1 |    3.1 |    14.3% | $0.32 |    $0.12 |     1.6 |

## Estimates

Chao2 over one source is a floor for what that reviewer can find: its reviews resemble each other, so it misses
the same things every time. Chapman between two sources is better while they find different kinds of defect.

| over        | estimator | occasions | distinct | est. total | unseen | next-new | overlap |
|-------------|-----------|----------:|---------:|-----------:|-------:|---------:|--------:|
| codex       | Chao2     |         5 |        9 |       14.0 |    5.0 |    23.1% |       – |
| all sources | Chao2     |         8 |       16 |        8.0 |    3.1 |    14.3% |       – |

## Defects

Each source's column counts the occasions that found the defect.

| id  | defect                                                                                    | where                                                                                                                  | first | codex | severity |
|-----|-------------------------------------------------------------------------------------------|------------------------------------------------------------------------------------------------------------------------|------:|------:|----------|
| D1  | An empty default outlet hides an invalid submenu condition                                | internal/spec/template/outlets.go:190 (expandMenuOutlets)                                                              |     1 |     3 | medium   |
| D2  | A quoted empty state condition silently becomes the fallback                              | internal/spec/template/state.go:37 (ParseStates)                                                                       |     1 |     3 | medium   |
| D3  | A directory named after a shipped template prevents using that template                   | internal/spec/template/source.go:43 (repoTemplates.Template)                                                           |     1 |     2 | low      |
| D4  | Template parsing silently ignores additional YAML documents                               | internal/spec/template/use.go:90 (expandUse)                                                                           |     1 |     3 | medium   |
| D5  | An empty outlet fragment is reported as both filled and unfilled                          | internal/spec/template/outlets.go:118 (group)                                                                          |     1 |     2 | low      |
| D6  | A repo template symlink can make builds depend on a file outside the repo                 | internal/spec/template/source.go:56 (repoTemplates.Template)                                                           |     2 |     2 | medium   |
| D7  | Template parameters accept YAML scalar types excluded by the schema                       | internal/spec/template/params.go:31 (bindParams)                                                                       |     2 |     4 | low      |
| D8  | A missing-template error can recommend a shipped template that the same source refuses    | internal/spec/template/source.go:84 (repoTemplates.Names)                                                              |     2 |     1 | low      |
| D9  | An empty default outlet after the status fallback rejects a valid rule list               | internal/spec/template/outlets.go:233 (PlaceStatus)                                                                    |     4 |     1 | low      |
| D10 | A repo template lookup stats linked files outside the project before checking containment | internal/spec/template/source.go:132 (repoTemplates.files)                                                             |     4 |     1 | medium   |
| D11 | A template directory is omitted from suggestions but still opened as a file               | internal/spec/template/source.go:49 (repoTemplates.Template)                                                           |     4 |     2 | low      |
| D12 | The shipped service rejects a valid quoted label that resembles a YAML boolean or number  | internal/spec/template/params.go:102 (substitute)                                                                      |     4 |     2 | low      |
| D13 | A nonregular template entry can block the build waiting for input                         | internal/spec/template/source.go:55 (repoTemplates.Template)                                                           |     4 |     5 | low      |
| D14 | State conditions accept unquoted YAML booleans that the schema rejects                    | internal/spec/template/state.go:41 (ParseStates)                                                                       |     5 |     4 | low      |
| D15 | Template fragment names accept bare YAML booleans that outlet declarations reject         | internal/spec/template/outlets.go:31 (parseMenuFragments), internal/spec/template/outlets.go:69 (parseStatusFragments) |     6 |     1 | low      |
| D16 | The submenu outlet documentation omits the restriction on repeated submenus               | internal/spec/template/outlets.go:167 (menuMarks)                                                                      |     7 |     1 | low      |
| D17 | Reusing a template can assign the same shortcut to two different actions                  | internal/spec/template/outlets.go:124 (group)                                                                          |     8 |     1 | medium   |
