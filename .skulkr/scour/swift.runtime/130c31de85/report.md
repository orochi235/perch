# swift.runtime: saturation

Repeated blind reviews of the area `swift.runtime` (3 files, 932 lines) at the frozen commit
`130c31de85`, with no fixes between them, from `codex`.
Each occasion is one review, or one ingested report; its findings are matched against the ledger of distinct
defects so far. Reviews stop once fewer than 1 defect per thousand lines is estimated unseen, the chance that the next occasion
finds something new falls under 20%, the next defect would cost over $0.37, or 40 occasions have run.
Not stopped yet. The next defect should cost about $0.05. `skulkr scour report swift.runtime` rewrites this file from the ledger.

## Yield by occasion

The estimates on each row are Chao2 over every occasion up to it. "Unseen" is the estimated number of defects no
occasion has found; "next-new" is the chance the next occasion's finding is one of them. "$/defect" is what every
occasion up to the row has cost, divided by the distinct defects found so far.

|   # | source | findings | new | distinct |  Q1 |  Q2 | est. total | unseen | next-new |  cost | $/defect | minutes |
|----:|--------|---------:|----:|---------:|----:|----:|-----------:|-------:|---------:|------:|---------:|--------:|
|   1 | codex  |       11 |  11 |       11 |  11 |   0 |          – |      – |        – | $0.17 |    $0.02 |     1.9 |
|   2 | codex  |       12 |   4 |       15 |   7 |   8 |       16.5 |    1.5 |     9.3% | $0.26 |    $0.03 |     2.4 |
|   3 | codex  |        9 |   0 |       15 |   5 |   3 |       17.8 |    2.8 |     9.8% | $0.21 |    $0.04 |     1.5 |

## Estimates

Chao2 over one source is a floor for what that reviewer can find: its reviews resemble each other, so it misses
the same things every time. Chapman between two sources is better while they find different kinds of defect.

| over        | estimator | occasions | distinct | est. total | unseen | next-new | overlap |
|-------------|-----------|----------:|---------:|-----------:|-------:|---------:|--------:|
| codex       | Chao2     |         3 |       15 |       17.8 |    2.8 |     9.8% |       – |
| all sources | Chao2     |         3 |       15 |        3.0 |    2.8 |     9.8% |       – |

## Defects

Each source's column counts the occasions that found the defect.

| id  | defect                                                                       | where                                                                          | first | codex | severity |
|-----|------------------------------------------------------------------------------|--------------------------------------------------------------------------------|------:|------:|----------|
| D1  | Synchronous quit choices reply before AppKit has received terminateLater     | internal/backend/swiftappkit/runtime/Actions.swift:237 (Quit.should)           |     1 |     3 | medium   |
| D2  | Starting a disabled agent can silently leave it enabled at login             | internal/backend/swiftappkit/runtime/Actions.swift:144 (Act.bootstrap)         |     1 |     3 | medium   |
| D3  | Restart can wait far longer than its two-second release deadline             | internal/backend/swiftappkit/runtime/Actions.swift:123 (Act.restart)           |     1 |     3 | medium   |
| D4  | Overlapping agent actions can overwrite a newer login preference             | internal/backend/swiftappkit/runtime/Actions.swift:97 (Act.agent)              |     1 |     2 | medium   |
| D5  | A busy stdout pipe can keep a watch from enforcing its timeout               | internal/backend/swiftappkit/runtime/Runtime.swift:394 (Watcher.Capture.drain) |     1 |     3 | medium   |
| D6  | A timed-out HTTP poll leaves its request running into later polls            | internal/backend/swiftappkit/runtime/Runtime.swift:427 (Watcher.http)          |     1 |     3 | medium   |
| D7  | A failed launchd query is reported as enabled at login                       | internal/backend/swiftappkit/runtime/Runtime.swift:249 (Launchd.disabled)      |     1 |     1 | medium   |
| D8  | Command timeouts move when the system clock changes                          | internal/backend/swiftappkit/runtime/Runtime.swift:324 (Watcher.run)           |     1 |     3 | medium   |
| D9  | Malformed HTTP watch URLs build into permanently failing widgets             | internal/backend/swiftappkit/runtime/Runtime.swift:410 (Watcher.http)          |     1 |     1 | medium   |
| D10 | Preview shortcuts replace arrow and function keys with the same bullet       | internal/backend/swiftappkit/runtime/Preview.swift:152 (shortcut)              |     1 |     3 | low      |
| D11 | A search field with an empty placeholder becomes an ordinary row in previews | internal/backend/swiftappkit/runtime/Preview.swift:123 (encoded)               |     1 |     1 | low      |
| D12 | Run silently truncates YAML arguments containing an embedded NUL             | internal/backend/swiftappkit/runtime/Runtime.swift:305 (Watcher.run)           |     2 |     2 | low      |
| D13 | HTTP watches can report success for a broken response body                   | internal/backend/swiftappkit/runtime/Runtime.swift:417 (Watcher.http)          |     2 |     2 | medium   |
| D14 | Preview frames drop the submenu gutter setting                               | internal/backend/swiftappkit/runtime/Preview.swift:118 (encoded MenuNode)      |     2 |     1 | low      |
| D15 | A failed bootout is misreported as a two-second release delay                | internal/backend/swiftappkit/runtime/Actions.swift:122 (Act.restart)           |     2 |     1 | medium   |
