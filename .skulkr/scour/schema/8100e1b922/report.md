# schema: saturation

Repeated blind reviews of the area `schema` (1 file, 450 lines) at the frozen commit
`8100e1b922`, with no fixes between them, from `codex`.
Each occasion is one review, or one ingested report; its findings are matched against the ledger of distinct
defects so far. Reviews stop once fewer than 1 defect per thousand lines is estimated unseen, the chance that the next occasion
finds something new falls under 20%, the next defect would cost over $0.22, or 40 occasions have run.
Stopped: D23 has been found 5 times, so it goes to a spot fix first. The next defect should cost about $0.20. `skulkr scour report schema` rewrites this file from the ledger.

## Yield by occasion

The estimates on each row are Chao2 over every occasion up to it. "Unseen" is the estimated number of defects no
occasion has found; "next-new" is the chance the next occasion's finding is one of them. "$/defect" is what every
occasion up to the row has cost, divided by the distinct defects found so far.

|   # | source | findings | new | distinct |  Q1 |  Q2 | est. total | unseen | next-new |  cost | $/defect | minutes |
|----:|--------|---------:|----:|---------:|----:|----:|-----------:|-------:|---------:|------:|---------:|--------:|
|   1 | codex  |       16 |  16 |       16 |  16 |   0 |          – |      – |        – | $0.21 |    $0.01 |     2.3 |
|   2 | codex  |       18 |   5 |       20 |   8 |  12 |       21.3 |    1.3 |     6.3% | $0.28 |    $0.02 |     2.9 |
|   3 | codex  |       13 |   1 |       21 |   5 |   6 |       22.4 |    1.4 |     4.8% | $0.23 |    $0.03 |     2.4 |
|   4 | codex  |       16 |  14 |       35 |  18 |   7 |       52.4 |   17.4 |    23.1% | $0.41 |    $0.03 |     2.6 |
|   5 | codex  |       14 |   3 |       38 |  13 |  14 |       42.8 |    4.8 |    11.4% | $0.32 |    $0.04 |     2.0 |
|   6 | codex  |       11 |   1 |       39 |  12 |   9 |       45.7 |    6.7 |    10.9% | $0.36 |    $0.05 |     1.7 |
|   7 | codex  |       11 |   1 |       40 |  12 |   7 |       48.8 |    8.8 |    10.5% | $0.33 |    $0.05 |     2.0 |
|   8 | codex  |       13 |   3 |       43 |  14 |   8 |       53.7 |   10.7 |    11.1% | $0.31 |    $0.06 |     1.7 |

## Estimates

Chao2 over one source is a floor for what that reviewer can find: its reviews resemble each other, so it misses
the same things every time. Chapman between two sources is better while they find different kinds of defect.

| over        | estimator | occasions | distinct | est. total | unseen | next-new | overlap |
|-------------|-----------|----------:|---------:|-----------:|-------:|---------:|--------:|
| codex       | Chao2     |         5 |       23 |       43.0 |   20.0 |    14.9% |       – |
| all sources | Chao2     |         8 |       43 |        8.0 |   10.7 |    11.1% |       – |

## Defects

Each source's column counts the occasions that found the defect.

| id  | defect                                                                                                                | where                                                                                                          | first | codex | severity |
|-----|-----------------------------------------------------------------------------------------------------------------------|----------------------------------------------------------------------------------------------------------------|------:|------:|----------|
| D1  | Template JSON Schema emits null descriptions                                                                          | internal/schema/schema.go:351 (acceptParams)                                                                   |     1 |     3 | medium   |
| D2  | Template color schema references a path removed by parameter widening                                                 | internal/schema/schema.go:331 (TemplateJSON)                                                                   |     1 |     3 | medium   |
| D3  | Template font weights cannot use parameter defaults in the editor                                                     | internal/schema/schema.go:380 (refusesHole)                                                                    |     1 |     2 | medium   |
| D4  | Editor accepts rule sequences that perch refuses                                                                      | internal/schema/schema.go:93 (JSON), internal/schema/schema.go:115 (JSON), internal/schema/schema.go:35 (JSON) |     1 |     2 | medium   |
| D5  | Editor rejects fractional durations that perch builds and accepts zero durations that it rejects                      | internal/schema/schema.go:31 (JSON), internal/schema/schema.go:87 (JSON)                                       |     1 |     3 | medium   |
| D6  | Editor accepts watch qualifiers that the build rejects                                                                | internal/schema/schema.go:73 (JSON)                                                                            |     1 |     3 | medium   |
| D7  | Editor accepts incompatible menu item actions and layouts                                                             | internal/schema/schema.go:208 (JSON)                                                                           |     1 |     3 | medium   |
| D8  | Editor accepts search fields that cannot submit or draw as specified                                                  | internal/schema/schema.go:215 (JSON)                                                                           |     1 |     3 | medium   |
| D9  | Editor accepts badge entries that the parser rejects                                                                  | internal/schema/schema.go:217 (JSON)                                                                           |     1 |     3 | medium   |
| D10 | Editor accepts tint controls that the build rejects and describes conflicting opacity as valid                        | internal/schema/schema.go:184 (JSON)                                                                           |     1 |     3 | medium   |
| D11 | Editor accepts repeated shortcut modifiers that perch refuses                                                         | internal/schema/schema.go:34 (JSON), internal/schema/schema.go:223 (JSON)                                      |     1 |     3 | low      |
| D12 | Editor accepts menu shortcuts with no runnable target                                                                 | internal/schema/schema.go:223 (JSON)                                                                           |     1 |     3 | medium   |
| D13 | Editor accepts empty and interpolated status icon names that the build rejects                                        | internal/schema/schema.go:29 (JSON), internal/schema/schema.go:125 (JSON)                                      |     1 |     2 | medium   |
| D14 | Editor rejects empty optional colors accepted by the build                                                            | internal/schema/schema.go:161 (JSON)                                                                           |     1 |     2 | low      |
| D15 | Editor rejects spaces accepted around toggle negation                                                                 | internal/schema/schema.go:214 (JSON)                                                                           |     1 |     1 | low      |
| D16 | Editor accepts window zoom bounds in reverse order                                                                    | internal/schema/schema.go:145 (JSON)                                                                           |     1 |     4 | low      |
| D17 | The quit button schema permits multiple actions                                                                       | internal/schema/schema.go:51 (JSON)                                                                            |     2 |     2 | medium   |
| D18 | Editor name rules allow a bare underscore that the parser reserves                                                    | internal/schema/schema.go:70 (JSON)                                                                            |     2 |     1 | low      |
| D19 | Editor accepts a literal header that carries an action or submenu                                                     | internal/schema/schema.go:224 (JSON)                                                                           |     2 |     1 | low      |
| D20 | Editor accepts a submenu gutter setting on a leaf item                                                                | internal/schema/schema.go:225 (JSON)                                                                           |     2 |     2 | medium   |
| D21 | Editor accepts window actions when no window is defined                                                               | internal/schema/schema.go:241 (JSON)                                                                           |     2 |     2 | medium   |
| D22 | Editor accepts a plain string in a window URL field that needs a scheme and host                                      | internal/schema/schema.go:142 (JSON)                                                                           |     3 |     1 | low      |
| D23 | Editor accepts blank quit prompts and button labels that the build rejects                                            | internal/schema/schema.go:46 (JSON, app.quit)                                                                  |     4 |     5 | medium   |
| D24 | Editor accepts top-level toggles after their checkmark column is disabled                                             | internal/schema/schema.go:34 (JSON, app.gutter)                                                                |     4 |     5 | medium   |
| D25 | Editor accepts shortcuts in submenus repeated by each                                                                 | internal/schema/schema.go:251 (JSON, menu shortcut exclusion)                                                  |     4 |     5 | medium   |
| D26 | Editor rejects command arguments perch passes through as text                                                         | internal/schema/schema.go:179 (JSON, argv)                                                                     |     4 |     1 | medium   |
| D27 | Editor accepts status artwork with an incompatible inherited tint                                                     | internal/schema/schema.go:139 (JSON, status icon and tint exclusion)                                           |     4 |     3 | medium   |
| D28 | Shared HTTP URL check accepts invalid ports and incomplete IPv6 hosts                                                 | internal/schema/schema.go:180 (JSON, httpURL)                                                                  |     4 |     5 | medium   |
| D29 | Editor rejects CEL holes containing escaped quotes in asset names and plain badges                                    | internal/schema/schema.go:260 (JSON, menu asset and badge plain patterns)                                      |     4 |     4 | medium   |
| D30 | Editor rejects a multiline CEL hole that supplies a POST URL                                                          | internal/schema/schema.go:181 (JSON, postURL)                                                                  |     4 |     2 | low      |
| D31 | Editor accepts empty size and indent expressions that the parser rejects                                              | internal/schema/schema.go:262 (JSON, menu size and indent)                                                     |     4 |     1 | low      |
| D32 | Badge completion says symbol-only badges disappear when their text is empty                                           | internal/schema/schema.go:261 (JSON, badges description)                                                       |     4 |     4 | low      |
| D33 | Editor accepts template names that perch refuses before looking for the file                                          | internal/schema/schema.go:124 (JSON, use entries)                                                              |     4 |     5 | medium   |
| D34 | Editor accepts a literal plain badge condition with a background that the build refuses                               | internal/schema/schema.go:261 (JSON, plain badge background exclusion)                                         |     4 |     1 | low      |
| D35 | Template schema treats an escaped parameter marker as an unresolved value                                             | internal/schema/schema.go:306 (paramHole)                                                                      |     4 |     3 | low      |
| D36 | Editor misses quoted out-of-range numeric literals                                                                    | internal/schema/schema.go:262 (JSON, positional numbers and tint opacity)                                      |     4 |     5 | low      |
| D37 | Editor accepts rule lists (quit prompts, state lists, status rules) with an unconditional fallback before later rules | internal/schema/schema.go:39 (JSON)                                                                            |     5 |     2 | medium   |
| D38 | Template editor rejects a separator whose value comes from a parameter                                                | internal/schema/schema.go:335 (TemplateJSON)                                                                   |     5 |     1 | low      |
| D39 | Editor accepts a gutter setting on an item whose submenu is empty                                                     | internal/schema/schema.go:254 (JSON)                                                                           |     5 |     1 | low      |
| D40 | Editor offers outlets in submenus repeated by each, which the build cannot place                                      | internal/schema/schema.go:273 (JSON)                                                                           |     6 |     1 | low      |
| D41 | Editor accepts whitespace-only conditions on menus, states, and quit prompts                                          | internal/schema/schema.go:43 (JSON)                                                                            |     7 |     1 | low      |
| D42 | Editor accepts a boolean header that carries a shortcut or toggle                                                     | internal/schema/schema.go:241 (JSON)                                                                           |     8 |     1 | medium   |
| D43 | Editor accepts a search field that carries a badge expression                                                         | internal/schema/schema.go:250 (JSON)                                                                           |     8 |     1 | medium   |
| D44 | Editor accepts command arguments containing NUL                                                                       | internal/schema/schema.go:179 (JSON)                                                                           |     8 |     1 | low      |
