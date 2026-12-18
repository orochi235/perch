# spec.menu: saturation

Repeated blind reviews of the area `spec.menu` (6 files, 799 lines) at the frozen commit
`8100e1b922`, with no fixes between them, from `codex`.
Each occasion is one review, or one ingested report; its findings are matched against the ledger of distinct
defects so far. Reviews stop once fewer than 1 defect per thousand lines is estimated unseen, the chance that the next occasion
finds something new falls under 20%, the next defect would cost over $1.21, or 40 occasions have run.
Stopped: the next occasion's chance of a new finding is under 20% (10.4%). The next defect should cost about $0.27. `skulkr scour report spec.menu` rewrites this file from the ledger.

## Yield by occasion

The estimates on each row are Chao2 over every occasion up to it. "Unseen" is the estimated number of defects no
occasion has found; "next-new" is the chance the next occasion's finding is one of them. "$/defect" is what every
occasion up to the row has cost, divided by the distinct defects found so far.

|   # | source | findings | new | distinct |  Q1 |  Q2 | est. total | unseen | next-new |  cost | $/defect | minutes |
|----:|--------|---------:|----:|---------:|----:|----:|-----------:|-------:|---------:|------:|---------:|--------:|
|   1 | codex  |        7 |   7 |        7 |   7 |   0 |          – |      – |        – | $0.17 |    $0.02 |     1.4 |
|   2 | codex  |        6 |   2 |        9 |   5 |   4 |       10.6 |    1.6 |    14.8% | $0.22 |    $0.04 |     2.6 |
|   3 | codex  |        9 |   2 |       11 |   4 |   3 |       12.8 |    1.8 |    10.4% | $0.22 |    $0.06 |     2.2 |

## Estimates

Chao2 over one source is a floor for what that reviewer can find: its reviews resemble each other, so it misses
the same things every time. Chapman between two sources is better while they find different kinds of defect.

| over        | estimator | occasions | distinct | est. total | unseen | next-new | overlap |
|-------------|-----------|----------:|---------:|-----------:|-------:|---------:|--------:|
| codex       | Chao2     |         3 |       11 |       12.8 |    1.8 |    10.4% |       – |
| all sources | Chao2     |         3 |       11 |        3.0 |    1.8 |    10.4% |       – |

## Defects

Each source's column counts the occasions that found the defect.

| id  | defect                                                                   | where                                           | first | codex | severity |
|-----|--------------------------------------------------------------------------|-------------------------------------------------|------:|------:|----------|
| D1  | Quit buttons accept menu presentation keys and silently discard them     | internal/spec/menu/quit.go:66 (parseQuitButton) |     1 |     3 | medium   |
| D2  | Field indentation bypasses expression validation and never reaches Swift | internal/spec/menu/menu.go:304 (checkField)     |     1 |     3 | medium   |
| D3  | An empty search placeholder changes the kind of row                      | internal/spec/menu/menu.go:253 (parseItem)      |     1 |     3 | medium   |
| D4  | A constant CEL expression cannot select the default font size            | internal/spec/menu/look.go:29 (parseLook)       |     1 |     2 | low      |
| D5  | Login preference actions disappear when the watched plist is absent      | internal/spec/menu/verbs.go:14 (verbGuard)      |     1 |     2 | medium   |
| D6  | A blank action value silently turns a menu item into a label             | internal/spec/menu/menu.go:326 (actionFrom)     |     1 |     3 | medium   |
| D7  | An argv with a blank executable builds and fails on every click          | internal/spec/menu/menu.go:326 (actionFrom)     |     1 |     1 | low      |
| D8  | A literal header can bypass the action restriction with whitespace       | internal/spec/menu/look.go:71 (checkLook)       |     2 |     2 | low      |
| D9  | An explicitly empty shortcut passes the build and disappears             | internal/spec/menu/hotkey.go:78 (ParseHotkey)   |     2 |     1 | low      |
| D10 | An action inside a repeated submenu can get a duplicated shortcut        | internal/spec/menu/look.go:54 (checkLook)       |     3 |     1 | medium   |
| D11 | A guarded final quit rule is accepted despite the required fallback      | internal/spec/menu/quit.go:38 (ParseQuit)       |     3 |     1 | medium   |
