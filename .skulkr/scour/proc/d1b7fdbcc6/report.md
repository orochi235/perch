# proc: saturation

Repeated blind reviews of the area `proc` (1 file, 69 lines) at the frozen commit
`d1b7fdbcc6`, with no fixes between them, from `codex`.
Each occasion is one review, or one ingested report; its findings are matched against the ledger of distinct
defects so far. Reviews stop once fewer than 1 defect per thousand lines is estimated unseen, the chance that the next occasion
finds something new falls under 20%, the next defect would cost over $0.26, or 40 occasions have run.
Stopped: fewer than 1 defect per thousand lines estimated unseen (0.00). The next defect should cost about $0.11. `skulkr ledger report proc` rewrites this file from the ledger.

## Yield by occasion

The estimates on each row are Chao2 over every occasion up to it. "Unseen" is the estimated number of defects no
occasion has found; "next-new" is the chance the next occasion's finding is one of them. "$/defect" is what every
occasion up to the row has cost, divided by the distinct defects found so far.

|   # | source | findings | new | distinct |  Q1 |  Q2 | est. total | unseen | next-new |  cost | $/defect | minutes |
|----:|--------|---------:|----:|---------:|----:|----:|-----------:|-------:|---------:|------:|---------:|--------:|
|   1 | codex  |        2 |   2 |        2 |   2 |   0 |          – |      – |        – | $0.10 |    $0.05 |     0.8 |
|   2 | codex  |        2 |   0 |        2 |   0 |   2 |        2.0 |    0.0 |     0.0% | $0.13 |    $0.12 |     0.9 |
|   3 | codex  |        3 |   1 |        3 |   1 |   0 |        3.0 |    0.0 |     0.0% | $0.16 |    $0.13 |     1.0 |

## Estimates

Chao2 over one source is a floor for what that reviewer can find: its reviews resemble each other, so it misses
the same things every time. Chapman between two sources is better while they find different kinds of defect.

| over        | estimator | occasions | distinct | est. total | unseen | next-new | overlap |
|-------------|-----------|----------:|---------:|-----------:|-------:|---------:|--------:|
| codex       | Chao2     |         3 |        3 |        3.0 |    0.0 |     0.0% |       – |
| all sources | Chao2     |         3 |        3 |        3.0 |    0.0 |     0.0% |       – |

## Defects

Each source's column counts the occasions that found the defect.

| id  | defect                                                                    | where                           | first | codex | severity |
|-----|---------------------------------------------------------------------------|---------------------------------|------:|------:|----------|
| D1  | Canceling a shape sample leaves children in other process groups running  | internal/proc/proc.go:47 (Wait) |     1 |     3 | medium   |
| D2  | A shape sample can succeed after its timeout                              | internal/proc/proc.go:41 (Wait) |     1 |     3 | low      |
| D3  | Cancellation can hang waiting for captured output after the tool has died | internal/proc/proc.go:64 (Wait) |     3 |     1 | medium   |
