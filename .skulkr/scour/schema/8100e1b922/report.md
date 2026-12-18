# schema: saturation

Repeated blind reviews of the area `schema` (1 file, 450 lines) at the frozen commit
`8100e1b922`, with no fixes between them, from `codex`.
Each occasion is one review, or one ingested report; its findings are matched against the ledger of distinct
defects so far. Reviews stop once fewer than 1 defect per thousand lines is estimated unseen, the chance that the next occasion
finds something new falls under 20%, the next defect would cost over $1.07, or 40 occasions have run.
Stopped: the next occasion's chance of a new finding is under 20% (6.3%). The next defect should cost about $0.24. `skulkr scour report schema` rewrites this file from the ledger.

## Yield by occasion

The estimates on each row are Chao2 over every occasion up to it. "Unseen" is the estimated number of defects no
occasion has found; "next-new" is the chance the next occasion's finding is one of them. "$/defect" is what every
occasion up to the row has cost, divided by the distinct defects found so far.

|   # | source | findings | new | distinct |  Q1 |  Q2 | est. total | unseen | next-new |  cost | $/defect | minutes |
|----:|--------|---------:|----:|---------:|----:|----:|-----------:|-------:|---------:|------:|---------:|--------:|
|   1 | codex  |       16 |  16 |       16 |  16 |   0 |          – |      – |        – | $0.21 |    $0.01 |     2.3 |
|   2 | codex  |       18 |   5 |       21 |   9 |  12 |       22.7 |    1.7 |     7.4% | $0.28 |    $0.02 |     2.9 |
|   3 | codex  |       13 |   1 |       22 |   6 |   6 |       24.0 |    2.0 |     6.3% | $0.23 |    $0.03 |     2.4 |

## Estimates

Chao2 over one source is a floor for what that reviewer can find: its reviews resemble each other, so it misses
the same things every time. Chapman between two sources is better while they find different kinds of defect.

| over        | estimator | occasions | distinct | est. total | unseen | next-new | overlap |
|-------------|-----------|----------:|---------:|-----------:|-------:|---------:|--------:|
| codex       | Chao2     |         3 |       22 |       24.0 |    2.0 |     6.3% |       – |
| all sources | Chao2     |         3 |       22 |        3.0 |    2.0 |     6.3% |       – |

## Defects

Each source's column counts the occasions that found the defect.

| id  | defect                                                                                           | where                                                                                                          | first | codex | severity |
|-----|--------------------------------------------------------------------------------------------------|----------------------------------------------------------------------------------------------------------------|------:|------:|----------|
| D1  | Template JSON Schema emits null descriptions                                                     | internal/schema/schema.go:351 (acceptParams)                                                                   |     1 |     3 | medium   |
| D2  | Template color schema references a path removed by parameter widening                            | internal/schema/schema.go:331 (TemplateJSON)                                                                   |     1 |     3 | medium   |
| D3  | Template font weights cannot use parameter defaults in the editor                                | internal/schema/schema.go:380 (refusesHole)                                                                    |     1 |     2 | medium   |
| D4  | Editor accepts rule sequences that perch refuses                                                 | internal/schema/schema.go:93 (JSON), internal/schema/schema.go:115 (JSON), internal/schema/schema.go:35 (JSON) |     1 |     2 | medium   |
| D5  | Editor rejects fractional durations that perch builds and accepts zero durations that it rejects | internal/schema/schema.go:31 (JSON), internal/schema/schema.go:87 (JSON)                                       |     1 |     3 | medium   |
| D6  | Editor accepts watch qualifiers that the build rejects                                           | internal/schema/schema.go:73 (JSON)                                                                            |     1 |     3 | medium   |
| D7  | Editor accepts incompatible menu item actions and layouts                                        | internal/schema/schema.go:208 (JSON)                                                                           |     1 |     3 | medium   |
| D8  | Editor accepts search fields that cannot submit or draw as specified                             | internal/schema/schema.go:215 (JSON)                                                                           |     1 |     3 | medium   |
| D9  | Editor accepts badge entries that the parser rejects                                             | internal/schema/schema.go:217 (JSON)                                                                           |     1 |     3 | medium   |
| D10 | Editor accepts tint controls that the build rejects and describes conflicting opacity as valid   | internal/schema/schema.go:184 (JSON)                                                                           |     1 |     3 | medium   |
| D11 | Editor accepts repeated shortcut modifiers that perch refuses                                    | internal/schema/schema.go:34 (JSON), internal/schema/schema.go:223 (JSON)                                      |     1 |     3 | low      |
| D12 | Editor accepts menu shortcuts with no runnable target                                            | internal/schema/schema.go:223 (JSON)                                                                           |     1 |     3 | medium   |
| D13 | Editor accepts empty and interpolated status icon names that the build rejects                   | internal/schema/schema.go:29 (JSON), internal/schema/schema.go:125 (JSON)                                      |     1 |     2 | medium   |
| D14 | Editor rejects empty optional colors accepted by the build                                       | internal/schema/schema.go:161 (JSON)                                                                           |     1 |     2 | low      |
| D15 | Editor rejects spaces accepted around toggle negation                                            | internal/schema/schema.go:214 (JSON)                                                                           |     1 |     1 | low      |
| D16 | Editor accepts window zoom bounds in reverse order                                               | internal/schema/schema.go:145 (JSON)                                                                           |     1 |     1 | low      |
| D17 | The quit button schema permits multiple actions                                                  | internal/schema/schema.go:51 (JSON)                                                                            |     2 |     2 | medium   |
| D18 | Editor name rules allow a bare underscore that the parser reserves                               | internal/schema/schema.go:70 (JSON)                                                                            |     2 |     1 | low      |
| D19 | Editor accepts a literal header that carries an action or submenu                                | internal/schema/schema.go:224 (JSON)                                                                           |     2 |     1 | low      |
| D20 | Editor accepts a submenu gutter setting on a leaf item                                           | internal/schema/schema.go:225 (JSON)                                                                           |     2 |     2 | medium   |
| D21 | Editor accepts window actions when no window is defined                                          | internal/schema/schema.go:241 (JSON)                                                                           |     2 |     1 | low      |
| D22 | Editor accepts a plain string in a window URL field that needs a scheme and host                 | internal/schema/schema.go:142 (JSON)                                                                           |     3 |     1 | low      |
