# spec.menu: saturation

Repeated blind reviews of the area `spec.menu` (6 files, 799 lines) at the frozen commit
`8100e1b922`, with no fixes between them, from `codex`.
Each occasion is one review, or one ingested report; its findings are matched against the ledger of distinct
defects so far. Reviews stop once fewer than 1 defect per thousand lines is estimated unseen, the chance that the next occasion
finds something new falls under 20%, the next defect would cost over $0.22, or 40 occasions have run.
Stopped: D12 has been found 5 times, so it goes to a spot fix first. The next defect should cost about $0.15. `skulkr scour report spec.menu` rewrites this file from the ledger.

## Yield by occasion

The estimates on each row are Chao2 over every occasion up to it. "Unseen" is the estimated number of defects no
occasion has found; "next-new" is the chance the next occasion's finding is one of them. "$/defect" is what every
occasion up to the row has cost, divided by the distinct defects found so far.

|   # | source | findings | new | distinct |  Q1 |  Q2 | est. total | unseen | next-new |  cost | $/defect | minutes |
|----:|--------|---------:|----:|---------:|----:|----:|-----------:|-------:|---------:|------:|---------:|--------:|
|   1 | codex  |        7 |   7 |        7 |   7 |   0 |          – |      – |        – | $0.17 |    $0.02 |     1.4 |
|   2 | codex  |        6 |   2 |        9 |   5 |   4 |       10.6 |    1.6 |    14.8% | $0.22 |    $0.04 |     2.6 |
|   3 | codex  |        9 |   2 |       11 |   4 |   3 |       12.8 |    1.8 |    10.4% | $0.22 |    $0.06 |     2.2 |
|   4 | codex  |        8 |   8 |       19 |  12 |   3 |       37.0 |   18.0 |    34.3% | $0.34 |    $0.05 |     1.6 |
|   5 | codex  |        7 |   2 |       21 |   9 |   8 |       25.1 |    4.0 |    16.8% | $0.27 |    $0.06 |     1.4 |
|   6 | codex  |        8 |   3 |       24 |  10 |   7 |       30.0 |    6.0 |    17.4% | $0.27 |    $0.06 |     1.2 |
|   7 | codex  |        4 |   0 |       24 |  10 |   6 |       31.1 |    7.1 |    17.0% | $0.23 |    $0.07 |     1.0 |
|   8 | codex  |        8 |   2 |       26 |  10 |   8 |       31.5 |    5.5 |    14.3% | $0.28 |    $0.08 |     1.4 |

## Estimates

Chao2 over one source is a floor for what that reviewer can find: its reviews resemble each other, so it misses
the same things every time. Chapman between two sources is better while they find different kinds of defect.

| over        | estimator | occasions | distinct | est. total | unseen | next-new | overlap |
|-------------|-----------|----------:|---------:|-----------:|-------:|---------:|--------:|
| codex       | Chao2     |         5 |       15 |       17.9 |    2.9 |    12.1% |       – |
| all sources | Chao2     |         8 |       26 |        8.0 |    5.5 |    14.3% |       – |

## Defects

Each source's column counts the occasions that found the defect.

| id  | defect                                                                                         | where                                              | first | codex | severity |
|-----|------------------------------------------------------------------------------------------------|----------------------------------------------------|------:|------:|----------|
| D1  | Quit buttons accept menu presentation keys and silently discard them                           | internal/spec/menu/quit.go:66 (parseQuitButton)    |     1 |     3 | medium   |
| D2  | Field indentation bypasses expression validation and never reaches Swift                       | internal/spec/menu/menu.go:304 (checkField)        |     1 |     3 | medium   |
| D3  | An empty search placeholder changes the kind of row                                            | internal/spec/menu/menu.go:253 (parseItem)         |     1 |     3 | medium   |
| D4  | A constant CEL expression cannot select the default font size                                  | internal/spec/menu/look.go:29 (parseLook)          |     1 |     2 | low      |
| D5  | Login preference actions disappear when the watched plist is absent                            | internal/spec/menu/verbs.go:14 (verbGuard)         |     1 |     2 | medium   |
| D6  | A blank action value silently turns a menu item into a label                                   | internal/spec/menu/menu.go:326 (actionFrom)        |     1 |     3 | medium   |
| D7  | An argv with a blank executable builds and fails on every click                                | internal/spec/menu/menu.go:326 (actionFrom)        |     1 |     1 | low      |
| D8  | A literal header can bypass the action restriction with whitespace                             | internal/spec/menu/look.go:71 (checkLook)          |     2 |     2 | low      |
| D9  | An explicitly empty shortcut passes the build and disappears                                   | internal/spec/menu/hotkey.go:78 (ParseHotkey)      |     2 |     1 | low      |
| D10 | An action inside a repeated submenu can get a duplicated shortcut                              | internal/spec/menu/look.go:54 (checkLook)          |     3 |     1 | medium   |
| D11 | A guarded final quit rule is accepted despite the required fallback                            | internal/spec/menu/quit.go:38 (ParseQuit)          |     3 |     1 | medium   |
| D12 | A null or empty `each` is accepted and silently draws one row                                  | internal/spec/menu/menu.go:239 (parseItem)         |     4 |     5 | medium   |
| D13 | A search field accepts numbers, booleans and null as placeholders                              | internal/spec/menu/menu.go:271 (parseItem)         |     4 |     5 | low      |
| D14 | A gutter setting is accepted on an item that can never open a submenu                          | internal/spec/menu/look.go:45 (parseLook)          |     4 |     2 | low      |
| D15 | A parenthesized true header bypasses the action restriction and silently discards its action   | internal/spec/menu/look.go:71 (checkLook)          |     4 |     2 | medium   |
| D16 | A whitespace-only quit button is accepted and can run an action with no visible label          | internal/spec/menu/quit.go:104 (parseQuitButton)   |     4 |     2 | medium   |
| D17 | An empty action brought in through a YAML merge escapes the click-target check                 | internal/spec/menu/menu.go:354 (checkClickTargets) |     4 |     5 | medium   |
| D18 | Legacy YAML strings can turn a label into a Quit action                                        | internal/spec/menu/menu.go:391 (actionFrom)        |     4 |     1 | medium   |
| D19 | Standard YAML boolean spellings fail in menu conditions                                        | internal/spec/menu/menu.go:162 (itemFields)        |     4 |     1 | low      |
| D20 | Quit button labels have weaker type checks than prompt text, so non-string labels are accepted | internal/spec/menu/quit.go:89 (parseQuitButton)    |     5 |     4 | low      |
| D21 | A custom button labelled Cancel is accepted and quits the app beside the real Cancel button    | internal/spec/menu/quit.go:104 (parseQuitButton)   |     5 |     1 | medium   |
| D22 | A false Quit action is accepted and silently turns the item into a label                       | internal/spec/menu/menu.go:391 (actionFrom)        |     6 |     2 | medium   |
| D23 | A numeric open target is accepted as a path                                                    | internal/spec/menu/menu.go:379 (actionFrom)        |     6 |     1 | low      |
| D24 | A blank enabled condition is accepted and turns an action back on                              | internal/spec/menu/look.go:48 (parseLook)          |     6 |     2 | medium   |
| D25 | A menu item can supply a POST URL without a JSON body and is accepted                          | internal/spec/menu/menu.go:383 (actionFrom)        |     8 |     1 | medium   |
| D26 | An always-disabled Quit item suppresses the only working Quit for an accessory app             | internal/spec/menu/quit_item.go:17 (quits)         |     8 |     1 | medium   |
