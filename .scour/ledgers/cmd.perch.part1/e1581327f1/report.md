# cmd.perch.part1: saturation

Repeated blind reviews of the area `cmd.perch.part1` (4 files, 955 lines) at the frozen commit
`e1581327f1`, with no fixes between them, from `codex`.
Each occasion is one review, or one ingested report; its findings are matched against the ledger of distinct
defects so far. Reviews stop once fewer than 1 defect per thousand lines is estimated unseen, the chance that the next occasion
finds something new falls under 20%, the next defect would cost over $0.26, or 40 occasions have run.
Stopped: D49 has been found 5 times, so it goes to a spot fix first. The next defect should cost about $0.15. `skulkr ledger report cmd.perch.part1` rewrites this file from the ledger.

## Yield by occasion

The estimates on each row are Chao2 over every occasion up to it. "Unseen" is the estimated number of defects no
occasion has found; "next-new" is the chance the next occasion's finding is one of them. "$/defect" is what every
occasion up to the row has cost, divided by the distinct defects found so far.

|   # | source | findings | new | distinct |  Q1 |  Q2 | est. total | unseen | next-new |  cost | $/defect | minutes |
|----:|--------|---------:|----:|---------:|----:|----:|-----------:|-------:|---------:|------:|---------:|--------:|
|   1 | codex  |        6 |   6 |        6 |   6 |   0 |          – |      – |        – | $0.29 |    $0.05 |     2.1 |
|   2 | codex  |        6 |   2 |        8 |   4 |   4 |        9.0 |    1.0 |    11.1% | $0.34 |    $0.08 |     2.4 |
|   3 | codex  |        6 |   3 |       11 |   7 |   1 |       18.0 |    7.0 |    34.0% | $0.33 |    $0.09 |     2.1 |
|   4 | codex  |        8 |   2 |       13 |   7 |   2 |       22.2 |    9.2 |    22.6% | $0.30 |    $0.10 |     1.9 |
|   5 | codex  |        7 |   2 |       15 |   9 |   0 |       43.8 |   28.8 |    25.7% | $0.35 |    $0.11 |     2.6 |

## Estimates

Chao2 over one source is a floor for what that reviewer can find: its reviews resemble each other, so it misses
the same things every time. Chapman between two sources is better while they find different kinds of defect.

| over        | estimator | occasions | distinct | est. total | unseen | next-new | overlap |
|-------------|-----------|----------:|---------:|-----------:|-------:|---------:|--------:|
| codex       | Chao2     |        18 |       60 |       75.3 |   15.3 |    11.0% |       – |
| all sources | Chao2     |        18 |       60 |        5.0 |   15.3 |    11.0% |       – |

## Defects

Each source's column counts the occasions that found the defect.

| id  | defect                                                                                         | where                                                               | first | codex | severity |
|-----|------------------------------------------------------------------------------------------------|---------------------------------------------------------------------|------:|------:|----------|
| D1  | A schema write failure leaves init unable to complete on retry                                 | cmd/perch/init.go:78 (runInit)                                      |     – |     0 | medium   |
| D2  | Init can overwrite a spec created by another init                                              | cmd/perch/init.go:75 (runInit)                                      |     – |     0 | medium   |
| D3  | Shape and schema reject the documented project directory flag                                  | cmd/perch/main.go:309 (runShape), cmd/perch/main.go:368 (runSchema) |     – |     0 | medium   |
| D4  | A stray positional argument silently discards later flags                                      | cmd/perch/main.go:124 (parse)                                       |     – |     0 | high     |
| D5  | Subcommand help exits with a usage error                                                       | cmd/perch/main.go:108 (run)                                         |     – |     0 | low      |
| D6  | Shape cannot pass a filename containing spaces as one argument                                 | cmd/perch/main.go:322 (runShape)                                    |     – |     0 | medium   |
| D7  | The documented Ctrl-C exit leaves the development bundle behind                                | cmd/perch/main.go:192 (runRun)                                      |     – |     0 | medium   |
| D8  | Uninstall removes files and claims success after a failed bootout                              | cmd/perch/main.go:289 (runUninstall)                                |     – |     0 | medium   |
| D9  | Uninstall can delete another app with the same display name                                    | cmd/perch/main.go:292 (runUninstall)                                |     – |     0 | high     |
| D10 | Install can replace another app with the same display name                                     | cmd/perch/main.go:240 (runInstall)                                  |     – |     0 | high     |
| D11 | The install message gives the wrong failure behavior for HTTP watches                          | cmd/perch/main.go:264 (runInstall)                                  |     – |     0 | low      |
| D12 | Install replaces the working bundle before it can write the agent plist                        | cmd/perch/main.go:253 (runInstall)                                  |     – |     0 | medium   |
| D13 | Init feeds the app name to the CEL template parser as source                                   | cmd/perch/init.go:71 (runInit)                                      |     – |     0 | low      |
| D14 | An AppIcon path error silently produces a generic Dock tile                                    | cmd/perch/main.go:197 (runRun), cmd/perch/main.go:235 (runInstall)  |     – |     0 | low      |
| D15 | A continued command line passes a newline to the sampled command                               | cmd/perch/argv.go:20 (splitArgv)                                    |     – |     0 | low      |
| D16 | Init can overwrite the schema even when a spec already occupies its path                       | cmd/perch/init.go:65 (runInit)                                      |     – |     0 | medium   |
| D17 | A newline in the project name can break the starter YAML                                       | cmd/perch/init.go:71 (runInit)                                      |     – |     0 | low      |
| D18 | Foreground runs ignore the project directory as the app's working directory                    | cmd/perch/main.go:64 (env.run)                                      |     – |     0 | medium   |
| D19 | A blocked plist rename can leave the old installation partially replaced                       | cmd/perch/main.go:286 (runInstall)                                  |     – |     0 | medium   |
| D20 | Interrupting install during reload can leave the app stopped or change its login setting       | cmd/perch/main.go:292 (runInstall)                                  |     – |     0 | medium   |
| D21 | Uninstall recursively deletes a directory at the expected plist path                           | cmd/perch/main.go:336 (runUninstall)                                |     – |     0 | high     |
| D22 | Relative PATH entries for shape are resolved before changing directories                       | cmd/perch/main.go:401 (runOnce)                                     |     – |     0 | medium   |
| D23 | Reading a sample can hang after its command exits                                              | cmd/perch/main.go:404 (runOnce)                                     |     – |     0 | medium   |
| D24 | Shape and schema resolve relative paths differently from a command started in -C               | cmd/perch/main.go:180 (under)                                       |     – |     0 | low      |
| D25 | Changing app.name before uninstall leaves the installed bundle behind                          | cmd/perch/main.go:315 (runUninstall)                                |     – |     0 | medium   |
| D26 | A signal sent to perch during compilation does not stop the compiler                           | cmd/perch/bundle.go:46 (bundleApp)                                  |     – |     0 | medium   |
| D27 | A stop during Dock icon generation or signing can still publish the new installed app          | cmd/perch/bundle.go:48 (bundleApp)                                  |     – |     0 | medium   |
| D28 | Init follows an editor-schema symlink and overwrites its target                                | cmd/perch/init.go:77 (runInit)                                      |     – |     0 | medium   |
| D29 | Init overwrites an existing editor schema file                                                 | cmd/perch/init.go:77 (runInit)                                      |     – |     0 | medium   |
| D30 | Concurrent installs can publish a plist that disagrees with the installed app                  | cmd/perch/main.go:322 (runInstall)                                  |     – |     0 | medium   |
| D31 | Uninstall can remove the files a concurrent install just published                             | cmd/perch/main.go:377 (runUninstall)                                |     – |     0 | medium   |
| D32 | Reinstalling a renamed widget leaves its previous app behind permanently                       | cmd/perch/main.go:329 (runInstall)                                  |     – |     0 | medium   |
| D33 | Shape sampling treats a watch's environment assignment as the executable                       | cmd/perch/main.go:481 (runOnce)                                     |     – |     0 | medium   |
| D34 | Shape sampling cannot run executable scripts without a shebang                                 | cmd/perch/main.go:492 (runOnce)                                     |     – |     0 | low      |
| D35 | An install can replace the app even when publishing its plist fails                            | cmd/perch/main.go:329 (runInstall)                                  |     – |     0 | medium   |
| D36 | Shape sampling accepts JSON that the same run watch will truncate                              | cmd/perch/main.go:492 (runOnce)                                     |     – |     0 | medium   |
| D37 | A concurrent init can succeed with a missing editor schema                                     | cmd/perch/init.go:88 (runInit)                                      |     – |     0 | low      |
| D38 | An interrupt during Swift emission can leave a staged generated tree behind                    | cmd/perch/main.go:221 (emit)                                        |     – |     0 | low      |
| D39 | Shape and schema report success when stdout cannot accept their output                         | cmd/perch/main.go:469 (runShape), cmd/perch/main.go:517 (runSchema) |     – |     0 | low      |
| D40 | Uninstall can delete an unrelated directory at the expected bundle path                        | cmd/perch/main.go:391 (runUninstall)                                |     – |     0 | high     |
| D41 | Uninstall discards the recorded bundle path when ownership cannot be read                      | cmd/perch/main.go:402 (runUninstall)                                |     – |     0 | medium   |
| D42 | Default bundle IDs collide for unrelated non-Latin project names                               | cmd/perch/init.go:38 (defaultID)                                    |     – |     0 | medium   |
| D43 | Interrupting init can leave a starter file that prevents retry                                 | cmd/perch/init.go:133 (writeNew)                                    |     – |     0 | low      |
| D44 | Shape commands can hang indefinitely while the sampled process is still running                | cmd/perch/main.go:490 (runOnce)                                     |     – |     0 | medium   |
| D45 | Shape sampling keeps unlimited command output in memory                                        | cmd/perch/main.go:487 (runOnce)                                     |     – |     0 | medium   |
| D46 | Init assigns the same LaunchAgent label to distinct ASCII project names                        | cmd/perch/init.go:45 (defaultID)                                    |     1 |     5 | medium   |
| D47 | Shape splits an unquoted carriage return that shell-style quoting preserves                    | cmd/perch/argv.go:41 (splitArgv)                                    |     1 |     3 | low      |
| D48 | An interrupted reinstall can leave launchd pointing at a deleted bundle                        | cmd/perch/main.go:377 (runInstall)                                  |     1 |     4 | medium   |
| D49 | Reinstall discards the previous bundle location if its plist cannot be read                    | cmd/perch/main.go:362 (runInstall)                                  |     1 |     5 | medium   |
| D50 | Schema refresh can destroy the previous schema on a failed write                               | cmd/perch/main.go:625 (runSchema)                                   |     1 |     4 | medium   |
| D51 | Init keeps an editor schema the current user cannot read                                       | cmd/perch/init.go:143 (hasSchema)                                   |     1 |     1 | low      |
| D52 | Shape loses undecodable (non-UTF-8) bytes in command arguments when splitting the command line | cmd/perch/argv.go:21 (splitArgv)                                    |     2 |     1 | low      |
| D53 | Shape advertises an output-limit error that it does not return when stderr exceeds the limit   | cmd/perch/main.go:552 (runShape)                                    |     2 |     1 | low      |
| D54 | Init can leave an empty spec that blocks retries after a crash                                 | cmd/perch/init.go:163 (writeNew)                                    |     3 |     1 | low      |
| D55 | A named pipe at the Dock artwork path reaches the image converter                              | cmd/perch/bundle.go:72 (findAppIcon)                                |     3 |     1 | low      |
| D56 | Uninstall can delete a regular file in place of the recorded app                               | cmd/perch/main.go:471 (runUninstall)                                |     3 |     3 | high     |
| D57 | Init can leave a staging file behind after a successful fallback write                         | cmd/perch/init.go:163 (writeNew)                                    |     4 |     1 | low      |
| D58 | Concurrent init can leave a starter spec pointing to a missing schema                          | cmd/perch/init.go:167 (writeNew)                                    |     4 |     1 | low      |
| D59 | Init can accept an invalid editor schema that another process creates concurrently             | cmd/perch/init.go:101 (runInit)                                     |     5 |     1 | low      |
| D60 | A delayed build can overwrite Swift emitted from a newer spec                                  | cmd/perch/main.go:219 (emit)                                        |     5 |     1 | medium   |
