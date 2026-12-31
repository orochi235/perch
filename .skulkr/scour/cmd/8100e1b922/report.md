# cmd: saturation

Repeated blind reviews of the area `cmd` (7 files, 511 lines) at the frozen commit
`8100e1b922`, with no fixes between them, from `codex`.
Each occasion is one review, or one ingested report; its findings are matched against the ledger of distinct
defects so far. Reviews stop once fewer than 1 defect per thousand lines is estimated unseen, the chance that the next occasion
finds something new falls under 20%, the next defect would cost over $0.25, or 40 occasions have run.
Stopped: D37 has been found 5 times, so it goes to a spot fix first. The next defect should cost about $0.12. `skulkr ledger report cmd` rewrites this file from the ledger.

## Yield by occasion

The estimates on each row are Chao2 over every occasion up to it. "Unseen" is the estimated number of defects no
occasion has found; "next-new" is the chance the next occasion's finding is one of them. "$/defect" is what every
occasion up to the row has cost, divided by the distinct defects found so far.

|   # | source | findings | new | distinct |  Q1 |  Q2 | est. total | unseen | next-new |  cost | $/defect | minutes |
|----:|--------|---------:|----:|---------:|----:|----:|-----------:|-------:|---------:|------:|---------:|--------:|
|   1 | codex  |       13 |  13 |       13 |  13 |   0 |          – |      – |        – | $0.15 |    $0.01 |     2.8 |
|   2 | codex  |       13 |   3 |       16 |   4 |  12 |       16.3 |    0.3 |     2.0% | $0.23 |    $0.02 |     2.6 |
|   3 | codex  |       12 |   0 |       16 |   3 |   2 |       17.5 |    1.5 |     4.5% | $0.20 |    $0.04 |     4.6 |
|   4 | codex  |       12 |  12 |       28 |  15 |   2 |       70.2 |   42.2 |    26.5% | $0.25 |    $0.03 |     1.3 |
|   5 | codex  |       10 |   3 |       31 |  11 |   9 |       36.4 |    5.4 |    12.6% | $0.22 |    $0.03 |     1.2 |
|   6 | codex  |       10 |   2 |       33 |  10 |   7 |       39.0 |    6.0 |    10.9% | $0.24 |    $0.04 |     1.4 |
|   7 | codex  |       10 |   1 |       34 |   7 |  10 |       36.1 |    2.1 |     5.8% | $0.24 |    $0.05 |     1.4 |
|   8 | codex  |       11 |   1 |       35 |   7 |   7 |       38.1 |    3.1 |     5.9% | $0.23 |    $0.05 |     1.3 |
|   9 | codex  |        8 |   8 |       43 |  15 |   7 |       57.3 |   14.3 |    13.3% | $0.31 |    $0.05 |     2.2 |
|  10 | codex  |        6 |   2 |       45 |  13 |  11 |       51.9 |    6.9 |    10.2% | $0.29 |    $0.05 |     1.7 |
|  11 | codex  |       12 |   7 |       52 |  18 |  10 |       66.7 |   14.7 |    13.6% | $0.38 |    $0.05 |     2.9 |
|  12 | codex  |        6 |   2 |       54 |  19 |  10 |       70.5 |   16.5 |    13.9% | $0.28 |    $0.06 |     1.7 |
|  13 | codex  |       11 |   0 |       54 |  14 |  12 |       61.5 |    7.5 |     8.9% | $0.33 |    $0.06 |     2.1 |

## Estimates

Chao2 over one source is a floor for what that reviewer can find: its reviews resemble each other, so it misses
the same things every time. Chapman between two sources is better while they find different kinds of defect.

| over        | estimator | occasions | distinct | est. total | unseen | next-new | overlap |
|-------------|-----------|----------:|---------:|-----------:|-------:|---------:|--------:|
| codex       | Chao2     |         5 |       20 |       24.3 |    4.3 |    13.2% |       – |
| all sources | Chao2     |        13 |       54 |       13.0 |    7.5 |     8.9% |       – |

## Defects

Each source's column counts the occasions that found the defect.

| id  | defect                                                                                   | where                                                               | first | codex | severity |
|-----|------------------------------------------------------------------------------------------|---------------------------------------------------------------------|------:|------:|----------|
| D1  | A schema write failure leaves init unable to complete on retry                           | cmd/perch/init.go:78 (runInit)                                      |     1 |     3 | medium   |
| D2  | Init can overwrite a spec created by another init                                        | cmd/perch/init.go:75 (runInit)                                      |     1 |     3 | medium   |
| D3  | Shape and schema reject the documented project directory flag                            | cmd/perch/main.go:309 (runShape), cmd/perch/main.go:368 (runSchema) |     1 |     3 | medium   |
| D4  | A stray positional argument silently discards later flags                                | cmd/perch/main.go:124 (parse)                                       |     1 |     3 | high     |
| D5  | Subcommand help exits with a usage error                                                 | cmd/perch/main.go:108 (run)                                         |     1 |     2 | low      |
| D6  | Shape cannot pass a filename containing spaces as one argument                           | cmd/perch/main.go:322 (runShape)                                    |     1 |     3 | medium   |
| D7  | The documented Ctrl-C exit leaves the development bundle behind                          | cmd/perch/main.go:192 (runRun)                                      |     1 |     3 | medium   |
| D8  | Uninstall removes files and claims success after a failed bootout                        | cmd/perch/main.go:289 (runUninstall)                                |     1 |     3 | medium   |
| D9  | Uninstall can delete another app with the same display name                              | cmd/perch/main.go:292 (runUninstall)                                |     1 |     3 | high     |
| D10 | Install can replace another app with the same display name                               | cmd/perch/main.go:240 (runInstall)                                  |     1 |     3 | high     |
| D11 | The install message gives the wrong failure behavior for HTTP watches                    | cmd/perch/main.go:264 (runInstall)                                  |     1 |     3 | low      |
| D12 | The site CLI allows its output to erase the source docs                                  | cmd/site/main.go:20 (main)                                          |     1 |     2 | high     |
| D13 | Install replaces the working bundle before it can write the agent plist                  | cmd/perch/main.go:253 (runInstall)                                  |     1 |     3 | medium   |
| D14 | Init feeds the app name to the CEL template parser as source                             | cmd/perch/init.go:71 (runInit)                                      |     2 |     1 | low      |
| D15 | Extra positional arguments to the site CLI can silently hide later flags                 | cmd/site/main.go:17 (main)                                          |     2 |     1 | medium   |
| D16 | An AppIcon path error silently produces a generic Dock tile                              | cmd/perch/main.go:197 (runRun), cmd/perch/main.go:235 (runInstall)  |     2 |     1 | low      |
| D17 | A continued command line passes a newline to the sampled command                         | cmd/perch/argv.go:20 (splitArgv)                                    |     4 |     5 | low      |
| D18 | Init can overwrite the schema even when a spec already occupies its path                 | cmd/perch/init.go:65 (runInit)                                      |     4 |     2 | medium   |
| D19 | A newline in the project name can break the starter YAML                                 | cmd/perch/init.go:71 (runInit)                                      |     4 |     5 | low      |
| D20 | Foreground runs ignore the project directory as the app's working directory              | cmd/perch/main.go:64 (env.run)                                      |     4 |     4 | medium   |
| D21 | A blocked plist rename can leave the old installation partially replaced                 | cmd/perch/main.go:286 (runInstall)                                  |     4 |     5 | medium   |
| D22 | Interrupting install during reload can leave the app stopped or change its login setting | cmd/perch/main.go:292 (runInstall)                                  |     4 |     3 | medium   |
| D23 | Uninstall recursively deletes a directory at the expected plist path                     | cmd/perch/main.go:336 (runUninstall)                                |     4 |     3 | high     |
| D24 | Relative PATH entries for shape are resolved before changing directories                 | cmd/perch/main.go:401 (runOnce)                                     |     4 |     3 | medium   |
| D25 | Reading a sample can hang after its command exits                                        | cmd/perch/main.go:404 (runOnce)                                     |     4 |     3 | medium   |
| D26 | A terminal signal can be reported as an ordinary foreground failure                      | cmd/perch/stop.go:62 (runChild)                                     |     4 |     1 | low      |
| D27 | Serving on a dynamic port prints an address that cannot reach the site                   | cmd/site/main.go:49 (run)                                           |     4 |     5 | low      |
| D28 | Shape and schema resolve relative paths differently from a command started in -C         | cmd/perch/main.go:180 (under)                                       |     4 |     2 | low      |
| D29 | Changing app.name before uninstall leaves the installed bundle behind                    | cmd/perch/main.go:315 (runUninstall)                                |     5 |     1 | medium   |
| D30 | A signal sent to perch during compilation does not stop the compiler                     | cmd/perch/bundle.go:46 (bundleApp)                                  |     5 |     3 | medium   |
| D31 | Run can start the app after perch has already received a stop signal                     | cmd/perch/stop.go:53 (runChild)                                     |     5 |     2 | low      |
| D32 | A stop during Dock icon generation or signing can still publish the new installed app    | cmd/perch/bundle.go:48 (bundleApp)                                  |     6 |     2 | medium   |
| D33 | Init follows an editor-schema symlink and overwrites its target                          | cmd/perch/init.go:77 (runInit)                                      |     6 |     1 | medium   |
| D34 | Init overwrites an existing editor schema file                                           | cmd/perch/init.go:77 (runInit)                                      |     7 |     2 | medium   |
| D35 | Foreground run leaves watch subprocesses behind on Ctrl-C                                | cmd/perch/stop.go:61 (runChild)                                     |     8 |     3 | medium   |
| D36 | Concurrent installs can publish a plist that disagrees with the installed app            | cmd/perch/main.go:322 (runInstall)                                  |     9 |     4 | medium   |
| D37 | Uninstall can remove the files a concurrent install just published                       | cmd/perch/main.go:377 (runUninstall)                                |     9 |     5 | medium   |
| D38 | Reinstalling a renamed widget leaves its previous app behind permanently                 | cmd/perch/main.go:329 (runInstall)                                  |     9 |     5 | medium   |
| D39 | Shape sampling treats a watch's environment assignment as the executable                 | cmd/perch/main.go:481 (runOnce)                                     |     9 |     4 | medium   |
| D40 | Shape sampling cannot run executable scripts without a shebang                           | cmd/perch/main.go:492 (runOnce)                                     |     9 |     3 | low      |
| D41 | An install can replace the app even when publishing its plist fails                      | cmd/perch/main.go:329 (runInstall)                                  |     9 |     2 | medium   |
| D42 | Shape sampling accepts JSON that the same run watch will truncate                        | cmd/perch/main.go:492 (runOnce)                                     |     9 |     2 | medium   |
| D43 | A concurrent init can succeed with a missing editor schema                               | cmd/perch/init.go:88 (runInit)                                      |     9 |     1 | low      |
| D44 | An interrupt during Swift emission can leave a staged generated tree behind              | cmd/perch/main.go:221 (emit)                                        |    10 |     3 | low      |
| D45 | Shape and schema report success when stdout cannot accept their output                   | cmd/perch/main.go:469 (runShape), cmd/perch/main.go:517 (runSchema) |    10 |     1 | low      |
| D46 | Uninstall can delete an unrelated directory at the expected bundle path                  | cmd/perch/main.go:391 (runUninstall)                                |    11 |     1 | high     |
| D47 | Uninstall discards the recorded bundle path when ownership cannot be read                | cmd/perch/main.go:402 (runUninstall)                                |    11 |     2 | medium   |
| D48 | Default bundle IDs collide for unrelated non-Latin project names                         | cmd/perch/init.go:38 (defaultID)                                    |    11 |     1 | medium   |
| D49 | The install note incorrectly predicts failures for public and loopback HTTP watches      | cmd/perch/note.go:21 (networkNote)                                  |    11 |     1 | low      |
| D50 | Interrupting init can leave a starter file that prevents retry                           | cmd/perch/init.go:133 (writeNew)                                    |    11 |     2 | low      |
| D51 | Shape commands can hang indefinitely while the sampled process is still running          | cmd/perch/main.go:490 (runOnce)                                     |    11 |     1 | medium   |
| D52 | The site server prints an invalid URL for a scoped IPv6 listener                         | cmd/site/main.go:66 (serveDir)                                      |    11 |     1 | low      |
| D53 | The site command can build into a different directory than its output path names         | cmd/site/main.go:41 (run)                                           |    12 |     1 | low      |
| D54 | Shape sampling keeps unlimited command output in memory                                  | cmd/perch/main.go:487 (runOnce)                                     |    12 |     2 | medium   |
