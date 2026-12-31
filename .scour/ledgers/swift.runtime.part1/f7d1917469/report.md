# swift.runtime.part1: saturation

Repeated blind reviews of the area `swift.runtime.part1` (2 files, 522 lines) at the frozen commit
`f7d1917469`, with no fixes between them, from `codex`.
Each occasion is one review, or one ingested report; its findings are matched against the ledger of distinct
defects so far. Reviews stop once fewer than 1 defect per thousand lines is estimated unseen, the chance that the next occasion
finds something new falls under 20%, the next defect would cost over $0.26, or 40 occasions have run.
Stopped: D29 has been found 5 times, so it goes to a spot fix first. The next defect should cost about $0.26. `skulkr ledger report swift.runtime.part1` rewrites this file from the ledger.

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
|   6 | codex  |        4 |   4 |       12 |   6 |   2 |       19.5 |    7.5 |    22.1% | $0.35 |    $0.14 |     2.1 |
|   7 | codex  |        4 |   2 |       14 |   6 |   4 |       17.9 |    3.9 |    17.5% | $0.35 |    $0.15 |     2.4 |
|   8 | codex  |        5 |   2 |       16 |   7 |   3 |       23.1 |    7.1 |    18.9% | $0.43 |    $0.15 |     3.3 |
|   9 | codex  |        3 |   1 |       17 |   8 |   3 |       26.5 |    9.5 |    20.9% | $0.30 |    $0.16 |     2.3 |
|  10 | codex  |        3 |   1 |       18 |   9 |   3 |       30.1 |   12.1 |    22.1% | $0.34 |    $0.17 |     2.5 |

## Estimates

Chao2 over one source is a floor for what that reviewer can find: its reviews resemble each other, so it misses
the same things every time. Chapman between two sources is better while they find different kinds of defect.

| over        | estimator | occasions | distinct | est. total | unseen | next-new | overlap |
|-------------|-----------|----------:|---------:|-----------:|-------:|---------:|--------:|
| codex       | Chao2     |         5 |       10 |       18.4 |    8.4 |    36.3% |       – |
| all sources | Chao2     |        18 |       35 |       10.0 |   17.7 |    18.6% |       – |

## Defects

Each source's column counts the occasions that found the defect.

| id  | defect                                                                                                             | where                                                                              | first | codex | severity |
|-----|--------------------------------------------------------------------------------------------------------------------|------------------------------------------------------------------------------------|------:|------:|----------|
| D1  | Synchronous quit choices reply before AppKit has received terminateLater                                           | internal/backend/swiftappkit/runtime/Actions.swift:237 (Quit.should)               |     – |     0 | medium   |
| D2  | Starting a disabled agent can silently leave it enabled at login                                                   | internal/backend/swiftappkit/runtime/Actions.swift:144 (Act.bootstrap)             |     – |     0 | medium   |
| D3  | Restart can wait far longer than its two-second release deadline                                                   | internal/backend/swiftappkit/runtime/Actions.swift:123 (Act.restart)               |     – |     0 | medium   |
| D4  | Overlapping agent actions can overwrite a newer login preference                                                   | internal/backend/swiftappkit/runtime/Actions.swift:97 (Act.agent)                  |     – |     0 | medium   |
| D5  | Preview shortcuts replace arrow and function keys with the same bullet                                             | internal/backend/swiftappkit/runtime/Preview.swift:152 (shortcut)                  |     – |     0 | low      |
| D6  | A search field with an empty placeholder becomes an ordinary row in previews                                       | internal/backend/swiftappkit/runtime/Preview.swift:123 (encoded)                   |     – |     0 | low      |
| D7  | Preview frames drop the submenu gutter setting                                                                     | internal/backend/swiftappkit/runtime/Preview.swift:118 (encoded MenuNode)          |     – |     0 | low      |
| D8  | A failed bootout is misreported as a two-second release delay                                                      | internal/backend/swiftappkit/runtime/Actions.swift:122 (Act.restart)               |     – |     0 | medium   |
| D9  | A timed-out launchd state change can be followed by a conflicting change                                           | internal/backend/swiftappkit/runtime/Actions.swift:157 (Act.bootstrap)             |     – |     0 | low      |
| D10 | Restart treats a failed lookup as proof the job is gone                                                            | internal/backend/swiftappkit/runtime/Actions.swift:140 (Act.restart)               |     – |     0 | medium   |
| D11 | Action failure dialogs can open behind the frontmost app                                                           | internal/backend/swiftappkit/runtime/Actions.swift:185 (Act.modal)                 |     – |     0 | medium   |
| D12 | An HTTP preview cannot show a failed response with a 2xx status                                                    | internal/backend/swiftappkit/runtime/Preview.swift:54 (HTTPOutcome.init(sample:))  |     1 |     1 | low      |
| D13 | An asynchronous quit action can leave termination waiting on the main queue                                        | internal/backend/swiftappkit/runtime/Actions.swift:257 (Quit.should)               |     – |     0 | medium   |
| D14 | A poll can publish a LaunchAgent's temporary login setting during Start                                            | internal/backend/swiftappkit/runtime/Actions.swift:155 (bootstrap)                 |     – |     0 | medium   |
| D15 | POST can report success after a redirect turns it into a GET                                                       | internal/backend/swiftappkit/runtime/Actions.swift:73 (post)                       |     – |     0 | medium   |
| D16 | A PID-only preview depicts a stopped job with a live PID                                                           | internal/backend/swiftappkit/runtime/Preview.swift:38 (LaunchAgentOutcome.init)    |     – |     0 | low      |
| D17 | A relative file path with a colon is opened as a URL scheme                                                        | internal/backend/swiftappkit/runtime/Actions.swift:28 (Act.open)                   |     9 |     1 | low      |
| D18 | An untyped infinity string makes a tint preview fail to emit any frames                                            | internal/backend/swiftappkit/runtime/Preview.swift:84 (encoded(_: Face))           |     – |     0 | low      |
| D19 | POST validates the template but accepts a resolved URL outside HTTP and HTTPS                                      | internal/backend/swiftappkit/runtime/Actions.swift:74 (Act.post)                   |     – |     0 | low      |
| D20 | An empty interpolated open target opens a directory                                                                | internal/backend/swiftappkit/runtime/Actions.swift:37 (Act.open)                   |     1 |     3 | medium   |
| D21 | POST actions buffer response bodies they never use                                                                 | internal/backend/swiftappkit/runtime/Actions.swift:124 (Act.post)                  |     1 |     4 | medium   |
| D22 | Preview keeps a status badge the app removes                                                                       | internal/backend/swiftappkit/runtime/Preview.swift:83 (encoded(_:), Face overload) |     1 |     2 | low      |
| D23 | A POST action stops following ordinary redirects after a 303                                                       | internal/backend/swiftappkit/runtime/Actions.swift:96 (PostRedirects.urlSession)   |     2 |     4 | medium   |
| D24 | Quitting during Start can leave a disabled LaunchAgent enabled at login                                            | internal/backend/swiftappkit/runtime/Actions.swift:222 (Act.bootstrap)             |     2 |     1 | medium   |
| D25 | Restart can report that launchd still holds a label after getting no answer                                        | internal/backend/swiftappkit/runtime/Actions.swift:190 (Act.restart)               |     2 |     2 | low      |
| D26 | An interpolated Cancel button can terminate the app                                                                | internal/backend/swiftappkit/runtime/Actions.swift:318 (Quit.should)               |     3 |     3 | medium   |
| D27 | Preview says a POST will send a body that the runtime refuses                                                      | internal/backend/swiftappkit/runtime/Preview.swift:95 (encoded(_:), MenuAction)    |     4 |     1 | low      |
| D28 | An interpolated open path can pass a NUL to the file URL initializer                                               | internal/backend/swiftappkit/runtime/Actions.swift:42 (Act.refusal)                |     6 |     1 | low      |
| D29 | A preview can mark a working POST field as refused                                                                 | internal/backend/swiftappkit/runtime/Preview.swift:132 (encoded(_:))               |     6 |     5 | low      |
| D30 | Restart reports that launchd still holds a label after its final lookup timed out                                  | internal/backend/swiftappkit/runtime/Actions.swift:230 (Act.restart)               |     6 |     1 | low      |
| D31 | Preview omits the refusal for a run action that resolves to environment assignments only                           | internal/backend/swiftappkit/runtime/Actions.swift:39 (Act.refusal)                |     6 |     4 | low      |
| D32 | Two quick clicks on Start at Login apply the same change twice                                                     | internal/backend/swiftappkit/runtime/Actions.swift:194 (Act.agent)                 |     7 |     1 | medium   |
| D33 | A POST failure can claim a redirect would drop a POST the server already received                                  | internal/backend/swiftappkit/runtime/Actions.swift:156 (Act.post)                  |     7 |     2 | low      |
| D34 | An unknown dynamic menu symbol can block the documentation build                                                   | internal/backend/swiftappkit/runtime/Preview.swift:138 (encoded(_: MenuNode))      |     8 |     1 | medium   |
| D35 | Quitting during Restart can leave the LaunchAgent stopped                                                          | internal/backend/swiftappkit/runtime/Actions.swift:221 (Act.restart)               |     8 |     1 | medium   |
| D36 | A POST URL with an out-of-range interpolated port passes the runtime preflight                                     | internal/backend/swiftappkit/runtime/Actions.swift:44 (Act.refusal(_:))            |     9 |     1 | low      |
| D37 | When every configured quit button is filtered out, the quit prompt offers a way to quit without running any action | internal/backend/swiftappkit/runtime/Actions.swift:370 (Quit.should)               |    10 |     1 | medium   |
