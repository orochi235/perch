# install: saturation

Repeated blind reviews of the area `install` (6 files, 386 lines) at the frozen commit
`8100e1b922`, with no fixes between them, from `codex`.
Each occasion is one review, or one ingested report; its findings are matched against the ledger of distinct
defects so far. Reviews stop once fewer than 1 defect per thousand lines is estimated unseen, the chance that the next occasion
finds something new falls under 20%, the next defect would cost over $0.22, or 40 occasions have run.
Not stopped yet. The next defect should cost about $0.09. `skulkr scour report install` rewrites this file from the ledger.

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

## Estimates

Chao2 over one source is a floor for what that reviewer can find: its reviews resemble each other, so it misses
the same things every time. Chapman between two sources is better while they find different kinds of defect.

| over        | estimator | occasions | distinct | est. total | unseen | next-new | overlap |
|-------------|-----------|----------:|---------:|-----------:|-------:|---------:|--------:|
| codex       | Chao2     |         2 |        8 |        9.0 |    1.0 |    11.1% |       – |
| all sources | Chao2     |         5 |       17 |        5.0 |    2.4 |    11.4% |       – |

## Defects

Each source's column counts the occasions that found the defect.

| id  | defect                                                                                                             | where                                        | first | codex | severity |
|-----|--------------------------------------------------------------------------------------------------------------------|----------------------------------------------|------:|------:|----------|
| D1  | Repository paths containing brackets can silently drop icon assets                                                 | internal/install/bundle.go:124 (copyIcons)   |     1 |     2 | medium   |
| D2  | Installing two apps with the same name overwrites the first app                                                    | internal/install/bundle.go:108 (BuildBundle) |     1 |     3 | high     |
| D3  | Bundle replacement can discard the previous app if publication fails                                               | internal/install/bundle.go:108 (BuildBundle) |     1 |     3 | medium   |
| D4  | Reinstalling an agent disabled at login stops it and fails to restart it                                           | internal/install/launchctl.go:39 (Reload)    |     1 |     3 | medium   |
| D5  | Reload can time out even though launchd releases the label within the wait                                         | internal/install/launchctl.go:41 (Reload)    |     1 |     2 | low      |
| D6  | Reload treats a failed launchctl probe as proof the label is gone                                                  | internal/install/launchctl.go:38 (Reload)    |     1 |     2 | low      |
| D7  | Project-local PATH entries stop resolving after installation                                                       | internal/install/plist.go:119 (InstallPATH)  |     1 |     3 | medium   |
| D8  | A carriage return in the app name changes its executable path in both plists                                       | internal/install/plist.go:125 (escape)       |     1 |     5 | low      |
| D9  | Unreadable artwork directories are silently ignored, producing bundles without artwork                             | internal/install/bundle.go:124 (copyIcons)   |     2 |     1 | low      |
| D10 | A valid YAML app name can produce a malformed plist                                                                | internal/install/plist.go:125 (escape)       |     2 |     1 | low      |
| D11 | A directory at the LaunchAgent plist path passes staging and breaks the install after the bundle has been replaced | internal/install/agent.go:20 (StageAgent)    |     4 |     2 | medium   |
| D12 | Concurrent installs can overwrite another app despite the bundle ownership check                                   | internal/install/bundle.go:76 (BuildBundle)  |     4 |     2 | medium   |
| D13 | A cleanup error leaves the new bundle installed without publishing its staged LaunchAgent plist                    | internal/install/bundle.go:146 (publish)     |     4 |     2 | medium   |
| D14 | Relative PATH entries containing a symlink followed by parent traversal resolve differently after install          | internal/install/plist.go:133 (InstallPATH)  |     4 |     1 | low      |
| D15 | An installed widget loses the working directory its relative commands need                                         | internal/install/plist.go:74 (agentTmpl)     |     5 |     1 | medium   |
| D16 | Reload discards the reason launchd refused to stop the old job                                                     | internal/install/launchctl.go:44 (Reload)    |     5 |     1 | low      |
| D17 | Non-square Dock artwork is silently stretched into each icon size                                                  | internal/install/icns.go:35 (BuildICNS)      |     5 |     1 | low      |
