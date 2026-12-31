# swift.runtime.part2: saturation

Repeated blind reviews of the area `swift.runtime.part2` (1 file, 817 lines) at the frozen commit
`f7d1917469`, with no fixes between them, from `codex`.
Each occasion is one review, or one ingested report; its findings are matched against the ledger of distinct
defects so far. Reviews stop once fewer than 1 defect per thousand lines is estimated unseen, the chance that the next occasion
finds something new falls under 20%, the next defect would cost over $0.25, or 40 occasions have run.
Stopped: D15 has been found 5 times, so it goes to a spot fix first. The next defect should cost about $0.28. `skulkr ledger report swift.runtime.part2` rewrites this file from the ledger.

## Yield by occasion

The estimates on each row are Chao2 over every occasion up to it. "Unseen" is the estimated number of defects no
occasion has found; "next-new" is the chance the next occasion's finding is one of them. "$/defect" is what every
occasion up to the row has cost, divided by the distinct defects found so far.

|   # | source | findings | new | distinct |  Q1 |  Q2 | est. total | unseen | next-new |  cost | $/defect | minutes |
|----:|--------|---------:|----:|---------:|----:|----:|-----------:|-------:|---------:|------:|---------:|--------:|
|   1 | codex  |        5 |   4 |        5 |   5 |   0 |          – |      – |        – | $0.26 |    $0.05 |     1.5 |
|   2 | codex  |        6 |   2 |        7 |   3 |   4 |        7.6 |    0.6 |     7.4% | $0.25 |    $0.07 |     1.5 |
|   3 | codex  |        7 |   1 |        8 |   2 |   2 |        8.7 |    0.7 |     5.6% | $0.29 |    $0.10 |     1.7 |
|   4 | codex  |        6 |   0 |        8 |   1 |   2 |        8.2 |    0.2 |     1.8% | $0.26 |    $0.13 |     1.5 |
|   5 | codex  |        7 |   1 |        9 |   2 |   1 |        9.4 |    0.4 |     5.2% | $0.23 |    $0.14 |     1.3 |

## Estimates

Chao2 over one source is a floor for what that reviewer can find: its reviews resemble each other, so it misses
the same things every time. Chapman between two sources is better while they find different kinds of defect.

| over        | estimator | occasions | distinct | est. total | unseen | next-new | overlap |
|-------------|-----------|----------:|---------:|-----------:|-------:|---------:|--------:|
| codex       | Chao2     |        13 |       25 |       29.2 |    4.2 |    11.1% |       – |
| all sources | Chao2     |        13 |       25 |        5.0 |    4.2 |    11.1% |       – |

## Defects

Each source's column counts the occasions that found the defect.

| id  | defect                                                                                              | where                                                                             | first | codex | severity |
|-----|-----------------------------------------------------------------------------------------------------|-----------------------------------------------------------------------------------|------:|------:|----------|
| D1  | A busy stdout pipe can keep a watch from enforcing its timeout                                      | internal/backend/swiftappkit/runtime/Runtime.swift:394 (Watcher.Capture.drain)    |     – |     0 | medium   |
| D2  | A timed-out HTTP poll leaves its request running into later polls                                   | internal/backend/swiftappkit/runtime/Runtime.swift:427 (Watcher.http)             |     – |     0 | medium   |
| D3  | A failed launchd query is reported as enabled at login                                              | internal/backend/swiftappkit/runtime/Runtime.swift:249 (Launchd.disabled)         |     – |     0 | medium   |
| D4  | Command timeouts move when the system clock changes                                                 | internal/backend/swiftappkit/runtime/Runtime.swift:324 (Watcher.run)              |     – |     0 | medium   |
| D5  | Malformed HTTP watch URLs build into permanently failing widgets                                    | internal/backend/swiftappkit/runtime/Runtime.swift:410 (Watcher.http)             |     – |     0 | medium   |
| D6  | Run silently truncates YAML arguments containing an embedded NUL                                    | internal/backend/swiftappkit/runtime/Runtime.swift:305 (Watcher.run)              |     – |     0 | low      |
| D7  | HTTP watches can report success for a broken response body                                          | internal/backend/swiftappkit/runtime/Runtime.swift:417 (Watcher.http)             |     – |     0 | medium   |
| D8  | An argv command containing an equals sign is consumed by env                                        | internal/backend/swiftappkit/runtime/Runtime.swift:373 (Watcher.run)              |     – |     0 | medium   |
| D9  | Untyped JSON field lookup confuses distinct Unicode keys                                            | internal/backend/swiftappkit/runtime/Runtime.swift:93 (JSONValue.subscript(key:)) |     – |     0 | low      |
| D10 | A timed-out watch can leave a subprocess running in a new session                                   | internal/backend/swiftappkit/runtime/Runtime.swift:417 (Watcher.run)              |     – |     0 | medium   |
| D11 | A valid command beginning with a dash is parsed as an env option                                    | internal/backend/swiftappkit/runtime/Runtime.swift:373 (Watcher.run)              |     – |     0 | low      |
| D12 | An oversized timed-out watch puts the timeout notice before truncation notices                      | internal/backend/swiftappkit/runtime/Runtime.swift:427 (Watcher.run)              |     – |     0 | low      |
| D13 | A successful HTTP watch can discard an entire declared non-UTF-8 response                           | internal/backend/swiftappkit/runtime/Runtime.swift:494 (Watcher.http)             |     – |     0 | medium   |
| D14 | A command can finish after its timeout and still report success                                     | internal/backend/swiftappkit/runtime/Runtime.swift:401 (Watcher.run)              |     – |     0 | medium   |
| D15 | An HTTP watch can consume unbounded memory buffering a response                                     | internal/backend/swiftappkit/runtime/Runtime.swift:489 (Watcher.http)             |     1 |     5 | medium   |
| D16 | Dynamically decoded string spellings compare equal while literal string predicates distinguish them | internal/backend/swiftappkit/runtime/Runtime.swift:152 (JSONValue.==)             |     – |     0 | low      |
| D17 | A scheduled HTTP poll can return a cached snapshot during its freshness window                      | internal/backend/swiftappkit/runtime/Runtime.swift:486 (http)                     |     – |     0 | medium   |
| D18 | A combining mark at the start of an environment value can crash a run watch                         | internal/backend/swiftappkit/runtime/Runtime.swift:487 (Watcher.run)              |     1 |     5 | high     |
| D19 | A run watch can accept success after its timeout                                                    | internal/backend/swiftappkit/runtime/Runtime.swift:555 (Watcher.run)              |     1 |     5 | medium   |
| D20 | An unanswered LaunchAgent poll can overwrite a newer successful lookup                              | internal/backend/swiftappkit/runtime/Runtime.swift:744 (Watcher.launchAgent)      |     1 |     5 | medium   |
| D21 | An HTTP watch can return success after its wait has timed out                                       | internal/backend/swiftappkit/runtime/Runtime.swift:713 (Watcher.http)             |     1 |     2 | low      |
| D22 | A descendant that changes process group during timeout cleanup can survive the timed-out watch      | internal/backend/swiftappkit/runtime/Runtime.swift:559 (Watcher.run)              |     2 |     4 | medium   |
| D23 | A shebangless command can fail when its relative path starts with a dash                            | internal/backend/swiftappkit/runtime/Runtime.swift:504 (Watcher.run)              |     2 |     3 | low      |
| D24 | Quitting the app leaves its in-flight run watch commands alive                                      | internal/backend/swiftappkit/runtime/Runtime.swift:497 (Watcher.run)              |     3 |     1 | medium   |
| D25 | An environment PATH entry starting with a combining mark is lost                                    | internal/backend/swiftappkit/runtime/Runtime.swift:603 (Watcher.files)            |     5 |     1 | low      |
