# install: saturation

Repeated blind reviews of the area `install` (7 files, 386 lines) at the frozen commit
`8100e1b922`, with no fixes between them, from `codex`.
Each occasion is one review, or one ingested report; its findings are matched against the ledger of distinct
defects so far. Reviews stop once fewer than 1 defect per thousand lines is estimated unseen, the chance that the next occasion
finds something new falls under 20%, the next defect would cost over $0.26, or 40 occasions have run.
Stopped: D33 has been found 5 times, so it goes to a spot fix first. The next defect should cost about $0.15. `skulkr ledger report install` rewrites this file from the ledger.

## Yield by occasion

The estimates on each row are Chao2 over every occasion up to it. "Unseen" is the estimated number of defects no
occasion has found; "next-new" is the chance the next occasion's finding is one of them. "$/defect" is what every
occasion up to the row has cost, divided by the distinct defects found so far.

|   # | source | findings | new | distinct |  Q1 |  Q2 | est. total | unseen | next-new |  cost | $/defect | minutes |
|----:|--------|---------:|----:|---------:|----:|----:|-----------:|-------:|---------:|------:|---------:|--------:|
|   1 | codex  |        8 |   8 |        8 |   8 |   0 |          – |      – |        – | $0.14 |    $0.02 |     4.0 |
|   2 | codex  |        7 |   2 |       10 |   4 |   6 |       10.7 |    0.7 |     6.3% | $0.16 |    $0.03 |     1.8 |
|   3 | codex  |        7 |   0 |       10 |   2 |   3 |       10.4 |    0.4 |     3.5% | $0.17 |    $0.05 |     1.6 |
|   4 | codex  |        5 |   4 |       14 |   6 |   3 |       18.5 |    4.5 |    16.1% | $0.20 |    $0.05 |     0.9 |
|   5 | codex  |        7 |   3 |       17 |   6 |   6 |       19.4 |    2.4 |    11.4% | $0.20 |    $0.05 |     1.1 |
|   6 | codex  |        6 |   5 |       22 |  11 |   6 |       30.4 |    8.4 |    22.0% | $0.25 |    $0.05 |     1.5 |
|   7 | codex  |        7 |   4 |       26 |  12 |   9 |       32.9 |    6.9 |    19.6% | $0.31 |    $0.06 |     1.9 |
|   8 | codex  |        6 |   1 |       27 |  11 |   9 |       32.9 |    5.9 |    16.2% | $0.23 |    $0.06 |     1.3 |
|   9 | codex  |        6 |   1 |       28 |   9 |  12 |       31.0 |    3.0 |    11.1% | $0.24 |    $0.07 |     1.6 |
|  10 | codex  |        6 |   2 |       30 |  11 |  10 |       35.4 |    5.4 |    13.7% | $0.28 |    $0.07 |     1.8 |
|  11 | codex  |        7 |   1 |       31 |   9 |  12 |       34.1 |    3.1 |     9.5% | $0.26 |    $0.08 |     1.5 |
|  12 | codex  |        5 |   3 |       34 |  12 |  11 |       40.0 |    6.0 |    12.9% | $0.28 |    $0.08 |     1.6 |
|  13 | codex  |        6 |   3 |       37 |  14 |  12 |       44.5 |    7.5 |    14.2% | $0.29 |    $0.08 |     1.8 |
|  14 | codex  |        3 |   1 |       38 |  15 |  11 |       47.5 |    9.5 |    15.1% | $0.23 |    $0.09 |     1.6 |
|  15 | codex  |        6 |   3 |       41 |  17 |  12 |       52.2 |   11.2 |    16.3% | $0.31 |    $0.09 |     2.6 |
|  16 | codex  |        6 |   2 |       43 |  18 |  13 |       54.7 |   11.7 |    16.3% | $0.32 |    $0.09 |     2.4 |

## Estimates

Chao2 over one source is a floor for what that reviewer can find: its reviews resemble each other, so it misses
the same things every time. Chapman between two sources is better while they find different kinds of defect.

| over        | estimator | occasions | distinct | est. total | unseen | next-new | overlap |
|-------------|-----------|----------:|---------:|-----------:|-------:|---------:|--------:|
| codex       | Chao2     |         5 |       14 |       30.2 |   16.2 |    31.2% |       – |
| all sources | Chao2     |        16 |       43 |       16.0 |   11.7 |    16.3% |       – |

## Defects

Each source's column counts the occasions that found the defect.

| id  | defect                                                                                                             | where                                              | first | codex | severity |
|-----|--------------------------------------------------------------------------------------------------------------------|----------------------------------------------------|------:|------:|----------|
| D1  | Repository paths containing brackets can silently drop icon assets                                                 | internal/install/bundle.go:124 (copyIcons)         |     1 |     2 | medium   |
| D2  | Installing two apps with the same name overwrites the first app                                                    | internal/install/bundle.go:108 (BuildBundle)       |     1 |     3 | high     |
| D3  | Bundle replacement can discard the previous app if publication fails                                               | internal/install/bundle.go:108 (BuildBundle)       |     1 |     3 | medium   |
| D4  | Reinstalling an agent disabled at login stops it and fails to restart it                                           | internal/install/launchctl.go:39 (Reload)          |     1 |     3 | medium   |
| D5  | Reload can time out even though launchd releases the label within the wait                                         | internal/install/launchctl.go:41 (Reload)          |     1 |     2 | low      |
| D6  | Reload treats a failed launchctl probe as proof the label is gone                                                  | internal/install/launchctl.go:38 (Reload)          |     1 |     2 | low      |
| D7  | Project-local PATH entries stop resolving after installation                                                       | internal/install/plist.go:119 (InstallPATH)        |     1 |     3 | medium   |
| D8  | A carriage return in the app name changes its executable path in both plists                                       | internal/install/plist.go:125 (escape)             |     1 |    15 | low      |
| D9  | Unreadable artwork directories are silently ignored, producing bundles without artwork                             | internal/install/bundle.go:124 (copyIcons)         |     2 |     1 | low      |
| D10 | A valid YAML app name can produce a malformed plist                                                                | internal/install/plist.go:125 (escape)             |     2 |     5 | low      |
| D11 | A directory at the LaunchAgent plist path passes staging and breaks the install after the bundle has been replaced | internal/install/agent.go:20 (StageAgent)          |     4 |     2 | medium   |
| D12 | Concurrent installs can overwrite another app despite the bundle ownership check                                   | internal/install/bundle.go:76 (BuildBundle)        |     4 |     2 | medium   |
| D13 | A cleanup error leaves the new bundle installed without publishing its staged LaunchAgent plist                    | internal/install/bundle.go:146 (publish)           |     4 |     2 | medium   |
| D14 | Relative PATH entries containing a symlink followed by parent traversal resolve differently after install          | internal/install/plist.go:133 (InstallPATH)        |     4 |     1 | low      |
| D15 | An installed widget loses the working directory its relative commands need                                         | internal/install/plist.go:74 (agentTmpl)           |     5 |     1 | medium   |
| D16 | Reload discards the reason launchd refused to stop the old job                                                     | internal/install/launchctl.go:44 (Reload)          |     5 |     1 | low      |
| D17 | Non-square Dock artwork is silently stretched into each icon size                                                  | internal/install/icns.go:35 (BuildICNS)            |     5 |     1 | low      |
| D18 | A reinstall can lose the previous app when another project installs to the same name                               | internal/install/bundle.go:193 (publish)           |     6 |     2 | medium   |
| D19 | A locked LaunchAgent symlink passes staging and fails only after the app has been replaced                         | internal/install/agent.go:50 (StageAgent)          |     6 |     2 | medium   |
| D20 | Uninstall can identify the wrong app from an edited LaunchAgent                                                    | internal/install/agent.go:75 (AgentBundle)         |     6 |     3 | low      |
| D21 | IDs that differ only in case overwrite each other's LaunchAgent plist                                              | internal/install/agent.go:37 (StageAgent)          |     6 |     5 | medium   |
| D22 | A replaceable plist owned by another user blocks installation                                                      | internal/install/agent.go:51 (StageAgent)          |     6 |     5 | medium   |
| D23 | Concurrent installs can displace an existing bundle with a different app ID                                        | internal/install/bundle.go:174 (publish)           |     7 |     4 | medium   |
| D24 | Installing can recursively erase a directory whose bundle identity is missing                                      | internal/install/owner.go:58 (checkOwnerAt)        |     7 |     3 | high     |
| D25 | Overlapping reloads can leave a widget stopped when it was off at login                                            | internal/install/launchctl.go:87 (bootstrap)       |     7 |     2 | medium   |
| D26 | Copying icons onto a case-insensitive volume can silently substitute artwork                                       | internal/install/bundle.go:229 (copyIcons)         |     7 |     1 | low      |
| D27 | Uninstall can report completion while launchd still holds the old label                                            | internal/install/launchctl.go:71 (Unload)          |     8 |     2 | low      |
| D28 | The Dock artwork reference gives a stricter size than perch requires                                               | internal/install/icns.go:28 (BuildICNS)            |     9 |     1 | low      |
| D29 | Plist staging misses a no-delete ACL, so the app can be replaced before the plist publication fails                | internal/install/agent.go:51 (StageAgent)          |    10 |     2 | medium   |
| D30 | Uninstall can lose the recorded app when the home directory is reached through another alias                       | internal/install/agent.go:82 (AgentBundle)         |    10 |     1 | low      |
| D31 | A stuck launchctl probe can keep install from finishing after Ctrl-C                                               | internal/install/launchctl.go:123 (CLI.Loaded)     |    11 |     1 | medium   |
| D32 | A malformed executable path in an edited agent can claim an unrelated directory                                    | internal/install/agent.go:139 (AgentBundle)        |    12 |     1 | medium   |
| D33 | A LaunchAgent plist symlink to a FIFO can hang install and uninstall                                               | internal/install/agent.go:51 (CheckAgent)          |    12 |     5 | medium   |
| D34 | Publish can discard an app other than the one that passed the ownership check                                      | internal/install/bundle.go:223 (publish)           |    12 |     1 | low      |
| D35 | Installing can overwrite an unreadable LaunchAgent that has a different label                                      | internal/install/agent.go:51 (CheckAgent)          |    13 |     1 | low      |
| D36 | Force-killed installs leave staged files that future installs never collect                                        | internal/install/bundle.go:145 (StageBundle)       |    13 |     2 | low      |
| D37 | A failed status lookup can discard a running widget before the reinstall fails                                     | internal/install/launchctl.go:55 (Reload)          |    13 |     1 | medium   |
| D38 | A working edited LaunchAgent can lose the record of an app under its previous name                                 | internal/install/agent.go:140 (AgentBundle)        |    14 |     1 | low      |
| D39 | A stale LaunchAgent record can make uninstall delete a plain file                                                  | internal/install/owner.go:45 (checkOwnerAt)        |    15 |     1 | medium   |
| D40 | Replacing an agent can silently displace a different agent's plist                                                 | internal/install/agent.go:93 (StagedAgent.Publish) |    15 |     2 | low      |
| D41 | Saving Dock artwork during packaging can produce a mixed icon                                                      | internal/install/icns.go:48 (BuildICNS)            |    15 |     1 | low      |
| D42 | A special Info.plist (such as a FIFO) can stall install and uninstall during the bundle ownership check            | internal/install/owner.go:45 (checkOwnerAt)        |    16 |     1 | low      |
| D43 | An install can lose its reload to a simultaneous Start action                                                      | internal/install/launchctl.go:117 (bootstrap)      |    16 |     1 | low      |
