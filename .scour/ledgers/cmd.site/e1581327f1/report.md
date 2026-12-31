# cmd.site: saturation

Repeated blind reviews of the area `cmd.site` (1 file, 73 lines) at the frozen commit
`e1581327f1`, with no fixes between them, from `codex`.
Each occasion is one review, or one ingested report; its findings are matched against the ledger of distinct
defects so far. Reviews stop once fewer than 1 defect per thousand lines is estimated unseen, the chance that the next occasion
finds something new falls under 20%, the next defect would cost over $0.26, or 40 occasions have run.
Stopped: the next pass is expected to find fewer than 1 new defect (0.90). The next defect should cost about $0.15. `skulkr ledger report cmd.site` rewrites this file from the ledger.

## Yield by occasion

The estimates on each row are Chao2 over every occasion up to it. "Unseen" is the estimated number of defects no
occasion has found; "next-new" is the chance the next occasion's finding is one of them. "$/defect" is what every
occasion up to the row has cost, divided by the distinct defects found so far.

|   # | source | findings | new | distinct |  Q1 |  Q2 | est. total | unseen | next-new |  cost | $/defect | minutes |
|----:|--------|---------:|----:|---------:|----:|----:|-----------:|-------:|---------:|------:|---------:|--------:|
|   1 | codex  |        2 |   2 |        2 |   2 |   0 |          – |      – |        – | $0.14 |    $0.07 |     0.8 |
|   2 | codex  |        1 |   0 |        2 |   1 |   1 |        2.0 |    0.0 |    11.1% | $0.13 |    $0.14 |     0.9 |
|   3 | codex  |        1 |   0 |        2 |   1 |   0 |        2.0 |    0.0 |     0.0% | $0.13 |    $0.20 |     0.7 |

## Estimates

Chao2 over one source is a floor for what that reviewer can find: its reviews resemble each other, so it misses
the same things every time. Chapman between two sources is better while they find different kinds of defect.

| over        | estimator | occasions | distinct | est. total | unseen | next-new | overlap |
|-------------|-----------|----------:|---------:|-----------:|-------:|---------:|--------:|
| codex       | Chao2     |        16 |        7 |        9.8 |    2.8 |    27.6% |       – |
| all sources | Chao2     |        16 |        7 |        3.0 |    2.8 |    27.6% |       – |

## Defects

Each source's column counts the occasions that found the defect.

| id  | defect                                                                                                     | where                          | first | codex | severity |
|-----|------------------------------------------------------------------------------------------------------------|--------------------------------|------:|------:|----------|
| D1  | The site CLI allows its output to erase the source docs                                                    | cmd/site/main.go:20 (main)     |     – |     0 | high     |
| D2  | Extra positional arguments to the site CLI can silently hide later flags                                   | cmd/site/main.go:17 (main)     |     – |     0 | medium   |
| D3  | Serving on a dynamic port prints an address that cannot reach the site                                     | cmd/site/main.go:49 (run)      |     – |     0 | low      |
| D4  | The site server prints an invalid URL for a scoped IPv6 listener                                           | cmd/site/main.go:66 (serveDir) |     – |     0 | low      |
| D5  | The site command can build into a different directory than its output path names                           | cmd/site/main.go:41 (run)      |     – |     0 | low      |
| D6  | An unusable serve address is only discovered after the build, so the existing built site is still replaced | cmd/site/main.go:42 (run)      |     1 |     1 | low      |
| D7  | Serving on the documented wildcard listener prints the wildcard address as the URL to open in a browser    | cmd/site/main.go:70 (serveDir) |     1 |     3 | medium   |
