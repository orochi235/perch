# spec.template: saturation

Repeated blind reviews of the area `spec.template` (6 files, 798 lines) at the frozen commit
`e7b6679220`, with no fixes between them, from `codex`.
Each occasion is one review, or one ingested report; its findings are matched against the ledger of distinct
defects so far. Reviews stop once fewer than 1 defect per thousand lines is estimated unseen, the chance that the next occasion
finds something new falls under 20%, the next defect would cost over $0.26, or 40 occasions have run.
Stopped: D18 has been found 5 times, so it goes to a spot fix first. The next defect should cost about $0.38. `skulkr ledger report spec.template` rewrites this file from the ledger.

## Yield by occasion

The estimates on each row are Chao2 over every occasion up to it. "Unseen" is the estimated number of defects no
occasion has found; "next-new" is the chance the next occasion's finding is one of them. "$/defect" is what every
occasion up to the row has cost, divided by the distinct defects found so far.

|   # | source | findings | new | distinct |  Q1 |  Q2 | est. total | unseen | next-new |  cost | $/defect | minutes |
|----:|--------|---------:|----:|---------:|----:|----:|-----------:|-------:|---------:|------:|---------:|--------:|
|   1 | codex  |        5 |   5 |        5 |   5 |   0 |          – |      – |        – | $0.15 |    $0.03 |     1.6 |
|   2 | codex  |        6 |   3 |        7 |   4 |   3 |        8.3 |    1.3 |    16.0% | $0.20 |    $0.05 |     2.0 |
|   3 | codex  |        7 |   0 |        7 |   1 |   3 |        7.1 |    0.1 |     1.6% | $0.26 |    $0.09 |     2.4 |
|   4 | codex  |        6 |   5 |       11 |   5 |   3 |       14.1 |    3.1 |    17.9% | $0.26 |    $0.08 |     1.7 |
|   5 | codex  |        3 |   1 |       12 |   5 |   4 |       14.5 |    2.5 |    16.2% | $0.24 |    $0.09 |     1.1 |
|   6 | codex  |        4 |   1 |       13 |   5 |   4 |       15.6 |    2.6 |    15.2% | $0.27 |    $0.11 |     1.3 |
|   7 | codex  |        4 |   1 |       14 |   5 |   4 |       16.7 |    2.7 |    13.6% | $0.26 |    $0.12 |     1.3 |
|   8 | codex  |        3 |   1 |       15 |   6 |   4 |       18.9 |    3.9 |    15.7% | $0.32 |    $0.13 |     1.6 |
|   9 | codex  |        1 |   1 |       16 |   7 |   4 |       21.4 |    5.4 |    18.6% | $0.35 |    $0.14 |     2.0 |
|  10 | codex  |        2 |   1 |       17 |   8 |   4 |       24.2 |    7.2 |    21.2% | $0.31 |    $0.15 |     1.8 |
|  11 | codex  |        3 |   1 |       18 |   7 |   6 |       21.7 |    3.7 |    16.2% | $0.33 |    $0.16 |     1.8 |
|  12 | codex  |        3 |   2 |       20 |   9 |   5 |       27.4 |    7.4 |    20.4% | $0.34 |    $0.17 |     1.9 |
|  13 | codex  |        2 |   0 |       20 |   8 |   6 |       24.9 |    4.9 |    16.9% | $0.34 |    $0.18 |     2.1 |
|  14 | codex  |        4 |   2 |       22 |   9 |   6 |       28.3 |    6.3 |    17.7% | $0.37 |    $0.18 |     2.4 |
|  15 | codex  |        3 |   0 |       22 |   7 |   8 |       24.9 |    2.9 |    12.3% | $0.31 |    $0.20 |     1.9 |

## Estimates

Chao2 over one source is a floor for what that reviewer can find: its reviews resemble each other, so it misses
the same things every time. Chapman between two sources is better while they find different kinds of defect.

| over        | estimator | occasions | distinct | est. total | unseen | next-new | overlap |
|-------------|-----------|----------:|---------:|-----------:|-------:|---------:|--------:|
| codex       | Chao2     |         7 |        7 |        7.1 |    0.1 |     2.5% |       – |
| all sources | Chao2     |        15 |       22 |       15.0 |    2.9 |    12.3% |       – |

## Defects

Each source's column counts the occasions that found the defect.

| id  | defect                                                                                            | where                                                                                                                  | first | codex | severity |
|-----|---------------------------------------------------------------------------------------------------|------------------------------------------------------------------------------------------------------------------------|------:|------:|----------|
| D1  | An empty default outlet hides an invalid submenu condition                                        | internal/spec/template/outlets.go:190 (expandMenuOutlets)                                                              |     1 |     3 | medium   |
| D2  | A quoted empty state condition silently becomes the fallback                                      | internal/spec/template/state.go:37 (ParseStates)                                                                       |     1 |     3 | medium   |
| D3  | A directory named after a shipped template prevents using that template                           | internal/spec/template/source.go:43 (repoTemplates.Template)                                                           |     1 |     2 | low      |
| D4  | Template parsing silently ignores additional YAML documents                                       | internal/spec/template/use.go:90 (expandUse)                                                                           |     1 |     3 | medium   |
| D5  | An empty outlet fragment is reported as both filled and unfilled                                  | internal/spec/template/outlets.go:118 (group)                                                                          |     1 |     2 | low      |
| D6  | A repo template symlink can make builds depend on a file outside the repo                         | internal/spec/template/source.go:56 (repoTemplates.Template)                                                           |     2 |     2 | medium   |
| D7  | Template parameters accept YAML scalar types excluded by the schema                               | internal/spec/template/params.go:31 (bindParams)                                                                       |     2 |     4 | low      |
| D8  | A missing-template error can recommend a shipped template that the same source refuses            | internal/spec/template/source.go:84 (repoTemplates.Names)                                                              |     2 |     1 | low      |
| D9  | An empty default outlet after the status fallback rejects a valid rule list                       | internal/spec/template/outlets.go:233 (PlaceStatus)                                                                    |     4 |     1 | low      |
| D10 | A repo template lookup stats linked files outside the project before checking containment         | internal/spec/template/source.go:132 (repoTemplates.files)                                                             |     4 |     1 | medium   |
| D11 | A template directory is omitted from suggestions but still opened as a file                       | internal/spec/template/source.go:49 (repoTemplates.Template)                                                           |     4 |     3 | low      |
| D12 | The shipped service rejects a valid quoted label that resembles a YAML boolean or number          | internal/spec/template/params.go:102 (substitute)                                                                      |     4 |     2 | low      |
| D13 | A nonregular template entry can block the build waiting for input                                 | internal/spec/template/source.go:55 (repoTemplates.Template)                                                           |     4 |     5 | low      |
| D14 | State conditions accept unquoted YAML booleans that the schema rejects                            | internal/spec/template/state.go:41 (ParseStates)                                                                       |     5 |     4 | low      |
| D15 | Template fragment names accept bare YAML booleans that outlet declarations reject                 | internal/spec/template/outlets.go:31 (parseMenuFragments), internal/spec/template/outlets.go:69 (parseStatusFragments) |     6 |     1 | low      |
| D16 | The submenu outlet documentation omits the restriction on repeated submenus                       | internal/spec/template/outlets.go:167 (menuMarks)                                                                      |     7 |     1 | low      |
| D17 | Reusing a template can assign the same shortcut to two different actions                          | internal/spec/template/outlets.go:124 (group)                                                                          |     8 |     1 | medium   |
| D18 | Template discovery advertises shipped names that lookup cannot load                               | internal/spec/template/source.go:76 (repoTemplates.Names)                                                              |     9 |     5 | low      |
| D19 | A parameter in a POST body key is sent as a literal placeholder                                   | internal/spec/template/params.go:105 (substitute)                                                                      |    10 |     3 | medium   |
| D20 | Unknown-template errors leave a blank list of suggestions when every template name is unavailable | internal/spec/template/use.go:84 (expandUse)                                                                           |    11 |     2 | low      |
| D21 | An unfilled default outlet removes a conditional section header                                   | internal/spec/template/outlets.go:194 (expandMenuOutlets)                                                              |    12 |     2 | medium   |
| D22 | Two uses of one template can expand different revisions in a single build                         | internal/spec/template/use.go:65 (ParseUses)                                                                           |    12 |     1 | low      |
| D23 | A separator keeps an otherwise unfilled outlet submenu visible                                    | internal/spec/template/outlets.go:192 (expandMenuOutlets)                                                              |    14 |     2 | low      |
| D24 | Missing-template suggestions include template files the build cannot read                         | internal/spec/template/source.go:82 (repoTemplates.Names)                                                              |    14 |     2 | low      |
