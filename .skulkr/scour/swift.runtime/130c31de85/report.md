# swift.runtime: saturation

Repeated blind reviews of the area `swift.runtime` (3 files, 932 lines) at the frozen commit
`130c31de85`, with no fixes between them, from `codex`.
Each occasion is one review, or one ingested report; its findings are matched against the ledger of distinct
defects so far. Reviews stop once fewer than 1 defect per thousand lines is estimated unseen, the chance that the next occasion
finds something new falls under 20%, the next defect would cost over $0.22, or 40 occasions have run.
Stopped: D17 has been found 5 times, so it goes to a spot fix first. The next defect should cost about $0.13. `skulkr scour report swift.runtime` rewrites this file from the ledger.

## Yield by occasion

The estimates on each row are Chao2 over every occasion up to it. "Unseen" is the estimated number of defects no
occasion has found; "next-new" is the chance the next occasion's finding is one of them. "$/defect" is what every
occasion up to the row has cost, divided by the distinct defects found so far.

|   # | source | findings | new | distinct |  Q1 |  Q2 | est. total | unseen | next-new |  cost | $/defect | minutes |
|----:|--------|---------:|----:|---------:|----:|----:|-----------:|-------:|---------:|------:|---------:|--------:|
|   1 | codex  |       11 |  11 |       11 |  11 |   0 |          – |      – |        – | $0.17 |    $0.02 |     1.9 |
|   2 | codex  |       12 |   4 |       15 |   7 |   8 |       16.5 |    1.5 |     9.3% | $0.26 |    $0.03 |     2.4 |
|   3 | codex  |        9 |   0 |       15 |   5 |   3 |       17.8 |    2.8 |     9.8% | $0.21 |    $0.04 |     1.5 |
|   4 | codex  |        7 |   7 |       22 |  12 |   3 |       40.0 |   18.0 |    26.4% | $0.30 |    $0.04 |     1.6 |
|   5 | codex  |       10 |   7 |       29 |  16 |   6 |       46.1 |   17.1 |    27.5% | $0.33 |    $0.04 |     2.1 |
|   6 | codex  |        7 |   3 |       32 |  16 |   8 |       45.3 |   13.3 |    23.8% | $0.26 |    $0.05 |     1.5 |
|   7 | codex  |        7 |   3 |       35 |  18 |   7 |       54.8 |   19.8 |    25.3% | $0.29 |    $0.05 |     1.5 |
|   8 | codex  |       10 |   1 |       36 |  15 |   9 |       46.9 |   10.9 |    17.5% | $0.31 |    $0.06 |     1.9 |

## Estimates

Chao2 over one source is a floor for what that reviewer can find: its reviews resemble each other, so it misses
the same things every time. Chapman between two sources is better while they find different kinds of defect.

| over        | estimator | occasions | distinct | est. total | unseen | next-new | overlap |
|-------------|-----------|----------:|---------:|-----------:|-------:|---------:|--------:|
| codex       | Chao2     |         5 |       21 |       27.7 |    6.7 |    18.8% |       – |
| all sources | Chao2     |         8 |       36 |        8.0 |   10.9 |    17.5% |       – |

## Defects

Each source's column counts the occasions that found the defect.

| id  | defect                                                                                              | where                                                                             | first | codex | severity |
|-----|-----------------------------------------------------------------------------------------------------|-----------------------------------------------------------------------------------|------:|------:|----------|
| D1  | Synchronous quit choices reply before AppKit has received terminateLater                            | internal/backend/swiftappkit/runtime/Actions.swift:237 (Quit.should)              |     1 |     3 | medium   |
| D2  | Starting a disabled agent can silently leave it enabled at login                                    | internal/backend/swiftappkit/runtime/Actions.swift:144 (Act.bootstrap)            |     1 |     3 | medium   |
| D3  | Restart can wait far longer than its two-second release deadline                                    | internal/backend/swiftappkit/runtime/Actions.swift:123 (Act.restart)              |     1 |     3 | medium   |
| D4  | Overlapping agent actions can overwrite a newer login preference                                    | internal/backend/swiftappkit/runtime/Actions.swift:97 (Act.agent)                 |     1 |     2 | medium   |
| D5  | A busy stdout pipe can keep a watch from enforcing its timeout                                      | internal/backend/swiftappkit/runtime/Runtime.swift:394 (Watcher.Capture.drain)    |     1 |     3 | medium   |
| D6  | A timed-out HTTP poll leaves its request running into later polls                                   | internal/backend/swiftappkit/runtime/Runtime.swift:427 (Watcher.http)             |     1 |     3 | medium   |
| D7  | A failed launchd query is reported as enabled at login                                              | internal/backend/swiftappkit/runtime/Runtime.swift:249 (Launchd.disabled)         |     1 |     1 | medium   |
| D8  | Command timeouts move when the system clock changes                                                 | internal/backend/swiftappkit/runtime/Runtime.swift:324 (Watcher.run)              |     1 |     3 | medium   |
| D9  | Malformed HTTP watch URLs build into permanently failing widgets                                    | internal/backend/swiftappkit/runtime/Runtime.swift:410 (Watcher.http)             |     1 |     1 | medium   |
| D10 | Preview shortcuts replace arrow and function keys with the same bullet                              | internal/backend/swiftappkit/runtime/Preview.swift:152 (shortcut)                 |     1 |     3 | low      |
| D11 | A search field with an empty placeholder becomes an ordinary row in previews                        | internal/backend/swiftappkit/runtime/Preview.swift:123 (encoded)                  |     1 |     1 | low      |
| D12 | Run silently truncates YAML arguments containing an embedded NUL                                    | internal/backend/swiftappkit/runtime/Runtime.swift:305 (Watcher.run)              |     2 |     2 | low      |
| D13 | HTTP watches can report success for a broken response body                                          | internal/backend/swiftappkit/runtime/Runtime.swift:417 (Watcher.http)             |     2 |     2 | medium   |
| D14 | Preview frames drop the submenu gutter setting                                                      | internal/backend/swiftappkit/runtime/Preview.swift:118 (encoded MenuNode)         |     2 |     1 | low      |
| D15 | A failed bootout is misreported as a two-second release delay                                       | internal/backend/swiftappkit/runtime/Actions.swift:122 (Act.restart)              |     2 |     1 | medium   |
| D16 | A timed-out launchd state change can be followed by a conflicting change                            | internal/backend/swiftappkit/runtime/Actions.swift:157 (Act.bootstrap)            |     4 |     1 | low      |
| D17 | Restart treats a failed lookup as proof the job is gone                                             | internal/backend/swiftappkit/runtime/Actions.swift:140 (Act.restart)              |     4 |     5 | medium   |
| D18 | Action failure dialogs can open behind the frontmost app                                            | internal/backend/swiftappkit/runtime/Actions.swift:185 (Act.modal)                |     4 |     2 | medium   |
| D19 | An HTTP preview cannot show a failed response with a 2xx status                                     | internal/backend/swiftappkit/runtime/Preview.swift:54 (HTTPOutcome.init(sample:)) |     4 |     1 | low      |
| D20 | An argv command containing an equals sign is consumed by env                                        | internal/backend/swiftappkit/runtime/Runtime.swift:373 (Watcher.run)              |     4 |     4 | medium   |
| D21 | Untyped JSON field lookup confuses distinct Unicode keys                                            | internal/backend/swiftappkit/runtime/Runtime.swift:93 (JSONValue.subscript(key:)) |     4 |     2 | low      |
| D22 | A timed-out watch can leave a subprocess running in a new session                                   | internal/backend/swiftappkit/runtime/Runtime.swift:417 (Watcher.run)              |     4 |     1 | medium   |
| D23 | An asynchronous quit action can leave termination waiting on the main queue                         | internal/backend/swiftappkit/runtime/Actions.swift:257 (Quit.should)              |     5 |     3 | medium   |
| D24 | A poll can publish a LaunchAgent's temporary login setting during Start                             | internal/backend/swiftappkit/runtime/Actions.swift:155 (bootstrap)                |     5 |     4 | medium   |
| D25 | POST can report success after a redirect turns it into a GET                                        | internal/backend/swiftappkit/runtime/Actions.swift:73 (post)                      |     5 |     2 | medium   |
| D26 | A valid command beginning with a dash is parsed as an env option                                    | internal/backend/swiftappkit/runtime/Runtime.swift:373 (Watcher.run)              |     5 |     1 | low      |
| D27 | An oversized timed-out watch puts the timeout notice before truncation notices                      | internal/backend/swiftappkit/runtime/Runtime.swift:427 (Watcher.run)              |     5 |     1 | low      |
| D28 | A successful HTTP watch can discard an entire declared non-UTF-8 response                           | internal/backend/swiftappkit/runtime/Runtime.swift:494 (Watcher.http)             |     5 |     2 | medium   |
| D29 | A PID-only preview depicts a stopped job with a live PID                                            | internal/backend/swiftappkit/runtime/Preview.swift:38 (LaunchAgentOutcome.init)   |     5 |     3 | low      |
| D30 | A relative file path with a colon is opened as a URL scheme                                         | internal/backend/swiftappkit/runtime/Actions.swift:28 (Act.open)                  |     6 |     1 | low      |
| D31 | An untyped infinity string makes a tint preview fail to emit any frames                             | internal/backend/swiftappkit/runtime/Preview.swift:84 (encoded(_: Face))          |     6 |     1 | low      |
| D32 | A command can finish after its timeout and still report success                                     | internal/backend/swiftappkit/runtime/Runtime.swift:401 (Watcher.run)              |     6 |     2 | medium   |
| D33 | POST validates the template but accepts a resolved URL outside HTTP and HTTPS                       | internal/backend/swiftappkit/runtime/Actions.swift:74 (Act.post)                  |     7 |     1 | low      |
| D34 | An HTTP watch can consume unbounded memory buffering a response                                     | internal/backend/swiftappkit/runtime/Runtime.swift:489 (Watcher.http)             |     7 |     1 | medium   |
| D35 | Dynamically decoded string spellings compare equal while literal string predicates distinguish them | internal/backend/swiftappkit/runtime/Runtime.swift:152 (JSONValue.==)             |     7 |     2 | low      |
| D36 | A scheduled HTTP poll can return a cached snapshot during its freshness window                      | internal/backend/swiftappkit/runtime/Runtime.swift:486 (http)                     |     8 |     1 | medium   |
