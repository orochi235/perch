# swift.runtime.part2: saturation

Repeated blind reviews of the area `swift.runtime.part2` (1 file, 817 lines) at the frozen commit
`f7d1917469`, with no fixes between them, from `codex`.
Each occasion is one review, or one ingested report; its findings are matched against the ledger of distinct
defects so far. Reviews stop once fewer than 1 defect per thousand lines is estimated unseen, the chance that the next occasion
finds something new falls under 20%, the next defect would cost over $0.26, or 40 occasions have run.
Stopped: D27 has been found 5 times, so it goes to a spot fix first. The next defect should cost about $0.27. `skulkr ledger report swift.runtime.part2` rewrites this file from the ledger.

## Yield by occasion

The estimates on each row are Chao2 over every occasion up to it. "Unseen" is the estimated number of defects no
occasion has found; "next-new" is the chance the next occasion's finding is one of them. "$/defect" is what every
occasion up to the row has cost, divided by the distinct defects found so far.

|   # | source | findings | new | distinct |  Q1 |  Q2 | est. total | unseen | next-new |  cost | $/defect | minutes |
|----:|--------|---------:|----:|---------:|----:|----:|-----------:|-------:|---------:|------:|---------:|--------:|
|   1 | codex  |        5 |   4 |        4 |   4 |   0 |          – |      – |        – | $0.26 |    $0.07 |     1.5 |
|   2 | codex  |        6 |   2 |        6 |   2 |   4 |        6.3 |    0.3 |     4.0% | $0.25 |    $0.08 |     1.5 |
|   3 | codex  |        7 |   1 |        7 |   2 |   1 |        7.3 |    0.3 |     8.3% | $0.29 |    $0.11 |     1.7 |
|   4 | codex  |        6 |   0 |        7 |   1 |   1 |        7.0 |    0.0 |     2.7% | $0.26 |    $0.15 |     1.5 |
|   5 | codex  |        7 |   1 |        8 |   2 |   0 |        8.8 |    0.8 |     4.6% | $0.23 |    $0.16 |     1.3 |
|   6 | codex  |        6 |   5 |       13 |   7 |   0 |       30.5 |   17.5 |    19.3% | $0.34 |    $0.13 |     2.3 |
|   7 | codex  |        4 |   3 |       16 |   9 |   1 |       31.4 |   15.4 |    22.8% | $0.34 |    $0.12 |     2.6 |
|   8 | codex  |        4 |   2 |       18 |  10 |   1 |       37.7 |   19.7 |    23.1% | $0.38 |    $0.13 |     2.6 |
|   9 | codex  |        4 |   1 |       19 |   9 |   3 |       31.0 |   12.0 |    18.1% | $0.30 |    $0.14 |     2.1 |
|  10 | codex  |        4 |   0 |       19 |   8 |   2 |       33.4 |   14.4 |    15.2% | $0.25 |    $0.15 |     2.2 |

## Estimates

Chao2 over one source is a floor for what that reviewer can find: its reviews resemble each other, so it misses
the same things every time. Chapman between two sources is better while they find different kinds of defect.

| over        | estimator | occasions | distinct | est. total | unseen | next-new | overlap |
|-------------|-----------|----------:|---------:|-----------:|-------:|---------:|--------:|
| codex       | Chao2     |         5 |       11 |       18.2 |    7.2 |    24.5% |       – |
| all sources | Chao2     |        18 |       35 |       10.0 |   11.6 |    16.0% |       – |

## Defects

Each source's column counts the occasions that found the defect.

| id  | defect                                                                                                  | where                                                                                | first | codex | severity |
|-----|---------------------------------------------------------------------------------------------------------|--------------------------------------------------------------------------------------|------:|------:|----------|
| D1  | A busy stdout pipe can keep a watch from enforcing its timeout                                          | internal/backend/swiftappkit/runtime/Runtime.swift:394 (Watcher.Capture.drain)       |     – |     0 | medium   |
| D2  | A timed-out HTTP poll leaves its request running into later polls                                       | internal/backend/swiftappkit/runtime/Runtime.swift:427 (Watcher.http)                |     – |     0 | medium   |
| D3  | A failed launchd query is reported as enabled at login                                                  | internal/backend/swiftappkit/runtime/Runtime.swift:249 (Launchd.disabled)            |     – |     0 | medium   |
| D4  | Command timeouts move when the system clock changes                                                     | internal/backend/swiftappkit/runtime/Runtime.swift:324 (Watcher.run)                 |     – |     0 | medium   |
| D5  | Malformed HTTP watch URLs build into permanently failing widgets                                        | internal/backend/swiftappkit/runtime/Runtime.swift:410 (Watcher.http)                |     – |     0 | medium   |
| D6  | Run silently truncates YAML arguments containing an embedded NUL                                        | internal/backend/swiftappkit/runtime/Runtime.swift:305 (Watcher.run)                 |     – |     0 | low      |
| D7  | HTTP watches can report success for a broken response body                                              | internal/backend/swiftappkit/runtime/Runtime.swift:417 (Watcher.http)                |     – |     0 | medium   |
| D8  | An argv command containing an equals sign is consumed by env                                            | internal/backend/swiftappkit/runtime/Runtime.swift:373 (Watcher.run)                 |     – |     0 | medium   |
| D9  | Untyped JSON field lookup confuses distinct Unicode keys                                                | internal/backend/swiftappkit/runtime/Runtime.swift:93 (JSONValue.subscript(key:))    |     – |     0 | low      |
| D10 | A timed-out watch can leave a subprocess running in a new session                                       | internal/backend/swiftappkit/runtime/Runtime.swift:417 (Watcher.run)                 |     – |     0 | medium   |
| D11 | A valid command beginning with a dash is parsed as an env option                                        | internal/backend/swiftappkit/runtime/Runtime.swift:373 (Watcher.run)                 |     – |     0 | low      |
| D12 | An oversized timed-out watch puts the timeout notice before truncation notices                          | internal/backend/swiftappkit/runtime/Runtime.swift:427 (Watcher.run)                 |     – |     0 | low      |
| D13 | A successful HTTP watch can discard an entire declared non-UTF-8 response                               | internal/backend/swiftappkit/runtime/Runtime.swift:494 (Watcher.http)                |     – |     0 | medium   |
| D14 | A command can finish after its timeout and still report success                                         | internal/backend/swiftappkit/runtime/Runtime.swift:401 (Watcher.run)                 |     – |     0 | medium   |
| D15 | An HTTP watch can consume unbounded memory buffering a response                                         | internal/backend/swiftappkit/runtime/Runtime.swift:489 (Watcher.http)                |     1 |     5 | medium   |
| D16 | Dynamically decoded string spellings compare equal while literal string predicates distinguish them     | internal/backend/swiftappkit/runtime/Runtime.swift:152 (JSONValue.==)                |     – |     0 | low      |
| D17 | A scheduled HTTP poll can return a cached snapshot during its freshness window                          | internal/backend/swiftappkit/runtime/Runtime.swift:486 (http)                        |     – |     0 | medium   |
| D18 | A combining mark at the start of an environment value can crash a run watch                             | internal/backend/swiftappkit/runtime/Runtime.swift:487 (Watcher.run)                 |     1 |     5 | high     |
| D19 | A run watch can accept success after its timeout                                                        | internal/backend/swiftappkit/runtime/Runtime.swift:555 (Watcher.run)                 |     1 |     5 | medium   |
| D20 | An unanswered LaunchAgent poll can overwrite a newer successful lookup                                  | internal/backend/swiftappkit/runtime/Runtime.swift:744 (Watcher.launchAgent)         |     1 |     5 | medium   |
| D21 | An HTTP watch can return success after its wait has timed out                                           | internal/backend/swiftappkit/runtime/Runtime.swift:713 (Watcher.http)                |     1 |     3 | low      |
| D22 | A descendant that changes process group during timeout cleanup can survive the timed-out watch          | internal/backend/swiftappkit/runtime/Runtime.swift:559 (Watcher.run)                 |     2 |     4 | medium   |
| D23 | A shebangless command can fail when its relative path starts with a dash                                | internal/backend/swiftappkit/runtime/Runtime.swift:504 (Watcher.run)                 |     2 |     3 | low      |
| D24 | Quitting the app leaves its in-flight run watch commands alive                                          | internal/backend/swiftappkit/runtime/Runtime.swift:497 (Watcher.run)                 |     3 |     1 | medium   |
| D25 | An environment PATH entry starting with a combining mark is lost                                        | internal/backend/swiftappkit/runtime/Runtime.swift:603 (Watcher.files)               |     5 |     1 | low      |
| D26 | A timed-out watch drops its shutdown registration while its descendants are still running               | internal/backend/swiftappkit/runtime/Runtime.swift:605 (Watcher.run)                 |     6 |     3 | medium   |
| D27 | A watch can exceed its timeout before the runtime starts measuring it                                   | internal/backend/swiftappkit/runtime/Runtime.swift:573 (Watcher.run)                 |     6 |     5 | medium   |
| D28 | Interpolation can turn the command argument into an environment assignment                              | internal/backend/swiftappkit/runtime/Runtime.swift:474 (Watcher.run)                 |     6 |     2 | medium   |
| D29 | Quitting can interrupt a LaunchAgent action by canceling its lookup as if it were a watch               | internal/backend/swiftappkit/runtime/Runtime.swift:365 (Launchd.lookUp)              |     6 |     1 | medium   |
| D30 | An explicit executable path loses its real launch error                                                 | internal/backend/swiftappkit/runtime/Runtime.swift:540 (Watcher.run)                 |     6 |     1 | low      |
| D31 | Quitting can kill a run action that is still writing output                                             | internal/backend/swiftappkit/runtime/Runtime.swift:501 (Watcher.run)                 |     7 |     3 | medium   |
| D32 | Timeout cleanup can lose a reparented worker that changes process group                                 | internal/backend/swiftappkit/runtime/Runtime.swift:781 (Family.look)                 |     7 |     1 | low      |
| D33 | An oversized HTTP response can lose its status at the polling deadline                                  | internal/backend/swiftappkit/runtime/Runtime.swift:838 (Watcher.Receiver.urlSession) |     7 |     2 | low      |
| D34 | A run watch can build even though its literal argv contains only assignments, leaving no command to run | internal/backend/swiftappkit/runtime/Runtime.swift:474 (Watcher.run)                 |     8 |     1 | medium   |
| D35 | A late launchd poll can replace a newer cached job state                                                | internal/backend/swiftappkit/runtime/Runtime.swift:905 (Watcher.launchAgent)         |     8 |     1 | low      |
| D36 | An orphan still in the watched process group can hide a live descendant from timeout cleanup            | internal/backend/swiftappkit/runtime/Runtime.swift:781 (Watcher.Family.look)         |     9 |     1 | low      |
