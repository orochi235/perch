# cmd.perch.part2: saturation

Repeated blind reviews of the area `cmd.perch.part2` (3 files, 321 lines) at the frozen commit
`e1581327f1`, with no fixes between them, from `codex`.
Each occasion is one review, or one ingested report; its findings are matched against the ledger of distinct
defects so far. Reviews stop once fewer than 1 defect per thousand lines is estimated unseen, the chance that the next occasion
finds something new falls under 20%, the next defect would cost over $0.26, or 40 occasions have run.
Stopped: D6 has been found 5 times, so it goes to a spot fix first. The next defect should cost about $0.19. `skulkr ledger report cmd.perch.part2` rewrites this file from the ledger.

## Yield by occasion

The estimates on each row are Chao2 over every occasion up to it. "Unseen" is the estimated number of defects no
occasion has found; "next-new" is the chance the next occasion's finding is one of them. "$/defect" is what every
occasion up to the row has cost, divided by the distinct defects found so far.

|   # | source | findings | new | distinct |  Q1 |  Q2 | est. total | unseen | next-new |  cost | $/defect | minutes |
|----:|--------|---------:|----:|---------:|----:|----:|-----------:|-------:|---------:|------:|---------:|--------:|
|   1 | codex  |        5 |   5 |        5 |   5 |   0 |          – |      – |        – | $0.23 |    $0.05 |     1.7 |
|   2 | codex  |        3 |   0 |        5 |   2 |   3 |        5.3 |    0.3 |     6.3% | $0.23 |    $0.09 |     1.7 |
|   3 | codex  |        4 |   1 |        6 |   3 |   0 |        8.0 |    2.0 |    16.7% | $0.21 |    $0.11 |     1.5 |
|   4 | codex  |        4 |   2 |        8 |   5 |   0 |       15.5 |    7.5 |    26.8% | $0.23 |    $0.11 |     1.4 |
|   5 | codex  |        3 |   0 |        8 |   5 |   0 |       16.0 |    8.0 |    23.4% | $0.21 |    $0.14 |     1.3 |

## Estimates

Chao2 over one source is a floor for what that reviewer can find: its reviews resemble each other, so it misses
the same things every time. Chapman between two sources is better while they find different kinds of defect.

| over        | estimator | occasions | distinct | est. total | unseen | next-new | overlap |
|-------------|-----------|----------:|---------:|-----------:|-------:|---------:|--------:|
| codex       | Chao2     |        18 |       12 |       21.9 |    9.9 |    26.5% |       – |
| all sources | Chao2     |        18 |       12 |        5.0 |    9.9 |    26.5% |       – |

## Defects

Each source's column counts the occasions that found the defect.

| id  | defect                                                                                                                         | where                              | first | codex | severity |
|-----|--------------------------------------------------------------------------------------------------------------------------------|------------------------------------|------:|------:|----------|
| D1  | A terminal signal can be reported as an ordinary foreground failure                                                            | cmd/perch/stop.go:62 (runChild)    |     – |     0 | low      |
| D2  | Run can start the app after perch has already received a stop signal                                                           | cmd/perch/stop.go:53 (runChild)    |     – |     0 | low      |
| D3  | Foreground run leaves watch subprocesses behind on Ctrl-C                                                                      | cmd/perch/stop.go:61 (runChild)    |     – |     0 | medium   |
| D4  | The install note incorrectly predicts failures for public and loopback HTTP watches                                            | cmd/perch/note.go:21 (networkNote) |     – |     0 | low      |
| D5  | The network note treats a loopback HTTP watch as not needing Local Network access, but a redirect can make it need that access | cmd/perch/note.go:20 (networkNote) |     1 |     5 | low      |
| D6  | Shape timeout and cancellation leave descendants in separate process groups running                                            | cmd/perch/sample.go:57 (sample)    |     1 |     5 | medium   |
| D7  | Shape and run watches repair malformed UTF-8 differently                                                                       | cmd/perch/sample.go:77 (sample)    |     1 |     1 | low      |
| D8  | One terminal Ctrl-C can invoke the foreground app's handler twice                                                              | cmd/perch/stop.go:77 (runChild)    |     1 |     1 | low      |
| D9  | A second stop signal can be discarded before it reaches the foreground app                                                     | cmd/perch/stop.go:43 (catchStops)  |     1 |     4 | medium   |
| D10 | Ctrl-C while sample is draining output leaves background commands running                                                      | cmd/perch/sample.go:61 (sample)    |     3 |     1 | low      |
| D11 | Shape sampling parses literal braces as action interpolation when finding the executable                                       | cmd/perch/sample.go:82 (start)     |     4 |     1 | low      |
| D12 | A stop received during foreground app startup can still launch the app                                                         | cmd/perch/stop.go:69 (runChild)    |     4 |     1 | low      |
