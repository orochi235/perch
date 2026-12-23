# spec.template: saturation

Repeated blind reviews of the area `spec.template` (6 files, 798 lines) at the frozen commit
`e7b6679220`, with no fixes between them, from `codex`.
Each occasion is one review, or one ingested report; its findings are matched against the ledger of distinct
defects so far. Reviews stop once fewer than 1 defect per thousand lines is estimated unseen, the chance that the next occasion
finds something new falls under 20%, the next defect would cost over $0.30, or 40 occasions have run.
Stopped: fewer than 1 defect per thousand lines estimated unseen (0.10). The next defect should cost about $0.08. `skulkr scour report spec.template` rewrites this file from the ledger.

## Yield by occasion

The estimates on each row are Chao2 over every occasion up to it. "Unseen" is the estimated number of defects no
occasion has found; "next-new" is the chance the next occasion's finding is one of them. "$/defect" is what every
occasion up to the row has cost, divided by the distinct defects found so far.

|   # | source | findings | new | distinct |  Q1 |  Q2 | est. total | unseen | next-new |  cost | $/defect | minutes |
|----:|--------|---------:|----:|---------:|----:|----:|-----------:|-------:|---------:|------:|---------:|--------:|
|   1 | codex  |        5 |   5 |        5 |   5 |   0 |          – |      – |        – | $0.15 |    $0.03 |     1.6 |
|   2 | codex  |        6 |   3 |        8 |   5 |   3 |       10.1 |    2.1 |    20.7% | $0.20 |    $0.04 |     2.0 |
|   3 | codex  |        7 |   0 |        8 |   1 |   4 |        8.1 |    0.1 |     1.1% | $0.26 |    $0.08 |     2.4 |

## Estimates

Chao2 over one source is a floor for what that reviewer can find: its reviews resemble each other, so it misses
the same things every time. Chapman between two sources is better while they find different kinds of defect.

| over        | estimator | occasions | distinct | est. total | unseen | next-new | overlap |
|-------------|-----------|----------:|---------:|-----------:|-------:|---------:|--------:|
| codex       | Chao2     |         3 |        8 |        8.1 |    0.1 |     1.1% |       – |
| all sources | Chao2     |         3 |        8 |        3.0 |    0.1 |     1.1% |       – |

## Defects

Each source's column counts the occasions that found the defect.

| id  | defect                                                                                 | where                                                        | first | codex | severity |
|-----|----------------------------------------------------------------------------------------|--------------------------------------------------------------|------:|------:|----------|
| D1  | An empty default outlet hides an invalid submenu condition                             | internal/spec/template/outlets.go:190 (expandMenuOutlets)    |     1 |     3 | medium   |
| D2  | A quoted empty state condition silently becomes the fallback                           | internal/spec/template/state.go:37 (ParseStates)             |     1 |     3 | medium   |
| D3  | A directory named after a shipped template prevents using that template                | internal/spec/template/source.go:43 (repoTemplates.Template) |     1 |     2 | low      |
| D4  | Template parsing silently ignores additional YAML documents                            | internal/spec/template/use.go:90 (expandUse)                 |     1 |     3 | medium   |
| D5  | An empty outlet fragment is reported as both filled and unfilled                       | internal/spec/template/outlets.go:118 (group)                |     1 |     2 | low      |
| D6  | A repo template symlink can make builds depend on a file outside the repo              | internal/spec/template/source.go:56 (repoTemplates.Template) |     2 |     2 | medium   |
| D7  | Template parameters accept YAML scalar types excluded by the schema                    | internal/spec/template/params.go:31 (bindParams)             |     2 |     2 | low      |
| D8  | A missing-template error can recommend a shipped template that the same source refuses | internal/spec/template/source.go:84 (repoTemplates.Names)    |     2 |     1 | low      |
