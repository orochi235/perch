# swift.runtime.part1: saturation

Repeated blind reviews of the area `swift.runtime.part1` (2 files, 522 lines) at the frozen commit
`f7d1917469`, with no fixes between them, from `codex`.
Each occasion is one review, or one ingested report; its findings are matched against the ledger of distinct
defects so far. Reviews stop once fewer than 1 defect per thousand lines is estimated unseen, the chance that the next occasion
finds something new falls under 20%, the next defect would cost over $0.25, or 40 occasions have run.
Stopped: the next defect would cost about $0.29, over the limit of $0.25 (4× the $0.06 going rate). The next defect should cost about $0.29. `skulkr ledger report swift.runtime.part1` rewrites this file from the ledger.

## Yield by occasion

The estimates on each row are Chao2 over every occasion up to it. "Unseen" is the estimated number of defects no
occasion has found; "next-new" is the chance the next occasion's finding is one of them. "$/defect" is what every
occasion up to the row has cost, divided by the distinct defects found so far.

|   # | source | findings | new | distinct |  Q1 |  Q2 | est. total | unseen | next-new |  cost | $/defect | minutes |
|----:|--------|---------:|----:|---------:|----:|----:|-----------:|-------:|---------:|------:|---------:|--------:|
|   1 | codex  |        4 |   3 |        3 |   3 |   0 |          – |      – |        – | $0.25 |    $0.08 |     1.2 |
|   2 | codex  |        5 |   3 |        6 |   4 |   2 |        8.0 |    2.0 |    25.0% | $0.29 |    $0.09 |     1.5 |
|   3 | codex  |        4 |   1 |        7 |   3 |   3 |        8.0 |    1.0 |    12.5% | $0.27 |    $0.12 |     1.5 |
|   4 | codex  |        4 |   1 |        8 |   3 |   2 |        9.7 |    1.7 |    13.0% | $0.27 |    $0.14 |     1.5 |
|   5 | codex  |        4 |   0 |        8 |   2 |   2 |        8.8 |    0.8 |     6.7% | $0.26 |    $0.17 |     1.4 |

## Estimates

Chao2 over one source is a floor for what that reviewer can find: its reviews resemble each other, so it misses
the same things every time. Chapman between two sources is better while they find different kinds of defect.

| over        | estimator | occasions | distinct | est. total | unseen | next-new | overlap |
|-------------|-----------|----------:|---------:|-----------:|-------:|---------:|--------:|
| codex       | Chao2     |        13 |       26 |       33.5 |    7.5 |    13.7% |       – |
| all sources | Chao2     |        13 |       26 |        5.0 |    7.5 |    13.7% |       – |

## Defects

Each source's column counts the occasions that found the defect.

| id  | defect                                                                        | where                                                                              | first | codex | severity |
|-----|-------------------------------------------------------------------------------|------------------------------------------------------------------------------------|------:|------:|----------|
| D1  | Synchronous quit choices reply before AppKit has received terminateLater      | internal/backend/swiftappkit/runtime/Actions.swift:237 (Quit.should)               |     – |     0 | medium   |
| D2  | Starting a disabled agent can silently leave it enabled at login              | internal/backend/swiftappkit/runtime/Actions.swift:144 (Act.bootstrap)             |     – |     0 | medium   |
| D3  | Restart can wait far longer than its two-second release deadline              | internal/backend/swiftappkit/runtime/Actions.swift:123 (Act.restart)               |     – |     0 | medium   |
| D4  | Overlapping agent actions can overwrite a newer login preference              | internal/backend/swiftappkit/runtime/Actions.swift:97 (Act.agent)                  |     – |     0 | medium   |
| D5  | Preview shortcuts replace arrow and function keys with the same bullet        | internal/backend/swiftappkit/runtime/Preview.swift:152 (shortcut)                  |     – |     0 | low      |
| D6  | A search field with an empty placeholder becomes an ordinary row in previews  | internal/backend/swiftappkit/runtime/Preview.swift:123 (encoded)                   |     – |     0 | low      |
| D7  | Preview frames drop the submenu gutter setting                                | internal/backend/swiftappkit/runtime/Preview.swift:118 (encoded MenuNode)          |     – |     0 | low      |
| D8  | A failed bootout is misreported as a two-second release delay                 | internal/backend/swiftappkit/runtime/Actions.swift:122 (Act.restart)               |     – |     0 | medium   |
| D9  | A timed-out launchd state change can be followed by a conflicting change      | internal/backend/swiftappkit/runtime/Actions.swift:157 (Act.bootstrap)             |     – |     0 | low      |
| D10 | Restart treats a failed lookup as proof the job is gone                       | internal/backend/swiftappkit/runtime/Actions.swift:140 (Act.restart)               |     – |     0 | medium   |
| D11 | Action failure dialogs can open behind the frontmost app                      | internal/backend/swiftappkit/runtime/Actions.swift:185 (Act.modal)                 |     – |     0 | medium   |
| D12 | An HTTP preview cannot show a failed response with a 2xx status               | internal/backend/swiftappkit/runtime/Preview.swift:54 (HTTPOutcome.init(sample:))  |     1 |     1 | low      |
| D13 | An asynchronous quit action can leave termination waiting on the main queue   | internal/backend/swiftappkit/runtime/Actions.swift:257 (Quit.should)               |     – |     0 | medium   |
| D14 | A poll can publish a LaunchAgent's temporary login setting during Start       | internal/backend/swiftappkit/runtime/Actions.swift:155 (bootstrap)                 |     – |     0 | medium   |
| D15 | POST can report success after a redirect turns it into a GET                  | internal/backend/swiftappkit/runtime/Actions.swift:73 (post)                       |     – |     0 | medium   |
| D16 | A PID-only preview depicts a stopped job with a live PID                      | internal/backend/swiftappkit/runtime/Preview.swift:38 (LaunchAgentOutcome.init)    |     – |     0 | low      |
| D17 | A relative file path with a colon is opened as a URL scheme                   | internal/backend/swiftappkit/runtime/Actions.swift:28 (Act.open)                   |     – |     0 | low      |
| D18 | An untyped infinity string makes a tint preview fail to emit any frames       | internal/backend/swiftappkit/runtime/Preview.swift:84 (encoded(_: Face))           |     – |     0 | low      |
| D19 | POST validates the template but accepts a resolved URL outside HTTP and HTTPS | internal/backend/swiftappkit/runtime/Actions.swift:74 (Act.post)                   |     – |     0 | low      |
| D20 | An empty interpolated open target opens a directory                           | internal/backend/swiftappkit/runtime/Actions.swift:37 (Act.open)                   |     1 |     3 | medium   |
| D21 | POST actions buffer response bodies they never use                            | internal/backend/swiftappkit/runtime/Actions.swift:124 (Act.post)                  |     1 |     4 | medium   |
| D22 | Preview keeps a status badge the app removes                                  | internal/backend/swiftappkit/runtime/Preview.swift:83 (encoded(_:), Face overload) |     1 |     2 | low      |
| D23 | A POST action stops following ordinary redirects after a 303                  | internal/backend/swiftappkit/runtime/Actions.swift:96 (PostRedirects.urlSession)   |     2 |     4 | medium   |
| D24 | Quitting during Start can leave a disabled LaunchAgent enabled at login       | internal/backend/swiftappkit/runtime/Actions.swift:222 (Act.bootstrap)             |     2 |     1 | medium   |
| D25 | Restart can report that launchd still holds a label after getting no answer   | internal/backend/swiftappkit/runtime/Actions.swift:190 (Act.restart)               |     2 |     2 | low      |
| D26 | An interpolated Cancel button can terminate the app                           | internal/backend/swiftappkit/runtime/Actions.swift:318 (Quit.should)               |     3 |     3 | medium   |
| D27 | Preview says a POST will send a body that the runtime refuses                 | internal/backend/swiftappkit/runtime/Preview.swift:95 (encoded(_:), MenuAction)    |     4 |     1 | low      |
