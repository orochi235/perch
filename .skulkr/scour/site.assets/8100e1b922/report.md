# site.assets: saturation

Repeated blind reviews of the area `site.assets` (2 files, 440 lines) at the frozen commit
`8100e1b922`, with no fixes between them, from `codex`.
Each occasion is one review, or one ingested report; its findings are matched against the ledger of distinct
defects so far. Reviews stop once fewer than 1 defect per thousand lines is estimated unseen, the chance that the next occasion
finds something new falls under 20%, the next defect would cost over $0.25, or 40 occasions have run.
Stopped: D26 has been found 5 times, so it goes to a spot fix first. The next defect should cost about $0.09. `skulkr ledger report site.assets` rewrites this file from the ledger.

## Yield by occasion

The estimates on each row are Chao2 over every occasion up to it. "Unseen" is the estimated number of defects no
occasion has found; "next-new" is the chance the next occasion's finding is one of them. "$/defect" is what every
occasion up to the row has cost, divided by the distinct defects found so far.

|   # | source | findings | new | distinct |  Q1 |  Q2 | est. total | unseen | next-new |  cost | $/defect | minutes |
|----:|--------|---------:|----:|---------:|----:|----:|-----------:|-------:|---------:|------:|---------:|--------:|
|   1 | codex  |       10 |  10 |       10 |  10 |   0 |          – |      – |        – | $0.12 |    $0.01 |     1.9 |
|   2 | codex  |        8 |   1 |       11 |   4 |   7 |       11.6 |    0.6 |     4.9% | $0.19 |    $0.03 |     2.1 |
|   3 | codex  |        9 |   2 |       13 |   3 |   6 |       13.5 |    0.5 |     3.7% | $0.18 |    $0.04 |     2.9 |
|   4 | codex  |        5 |   5 |       18 |   8 |   6 |       22.0 |    4.0 |    16.7% | $0.17 |    $0.04 |     0.8 |
|   5 | codex  |        3 |   1 |       19 |   6 |   9 |       20.6 |    1.6 |     9.5% | $0.14 |    $0.04 |     0.5 |
|   6 | codex  |        6 |   2 |       21 |   6 |   9 |       22.7 |    1.7 |     8.9% | $0.19 |    $0.05 |     1.0 |
|   7 | codex  |        5 |   2 |       23 |   8 |   7 |       26.9 |    3.9 |    12.9% | $0.18 |    $0.05 |     1.0 |
|   8 | codex  |        7 |   2 |       25 |   8 |   8 |       28.5 |    3.5 |    10.9% | $0.19 |    $0.05 |     1.1 |
|   9 | codex  |        5 |   5 |       30 |  13 |   8 |       39.4 |    9.4 |    18.2% | $0.24 |    $0.05 |     1.3 |
|  10 | codex  |        6 |   3 |       33 |  13 |  11 |       39.9 |    6.9 |    16.1% | $0.23 |    $0.06 |     1.4 |
|  11 | codex  |        3 |   1 |       34 |  14 |   9 |       43.9 |    9.9 |    17.5% | $0.22 |    $0.06 |     1.4 |
|  12 | codex  |        5 |   3 |       37 |  17 |   9 |       51.7 |   14.7 |    20.4% | $0.21 |    $0.06 |     1.2 |
|  13 | codex  |        6 |   4 |       41 |  21 |   9 |       63.6 |   22.6 |    23.9% | $0.26 |    $0.06 |     1.6 |

## Estimates

Chao2 over one source is a floor for what that reviewer can find: its reviews resemble each other, so it misses
the same things every time. Chapman between two sources is better while they find different kinds of defect.

| over        | estimator | occasions | distinct | est. total | unseen | next-new | overlap |
|-------------|-----------|----------:|---------:|-----------:|-------:|---------:|--------:|
| codex       | Chao2     |         5 |       16 |       47.2 |   31.2 |    50.1% |       – |
| all sources | Chao2     |        13 |       41 |       13.0 |   22.6 |    23.9% |       – |

## Defects

Each source's column counts the occasions that found the defect.

| id  | defect                                                                                                   | where                                                                                                            | first | codex | severity |
|-----|----------------------------------------------------------------------------------------------------------|------------------------------------------------------------------------------------------------------------------|------:|------:|----------|
| D1  | Desktop job submenus extend past the right edge of the viewport                                          | internal/site/assets/site.css:339 (`.submenu`)                                                                   |     1 |     3 | medium   |
| D2  | Disabled submenu previews still open and highlight                                                       | internal/site/assets/site.css:348 (`.row.sub:hover > .submenu`)                                                  |     1 |     2 | medium   |
| D3  | Submenu styles override disabled rows and headers                                                        | internal/site/assets/site.css:349 (`.submenu .row`)                                                              |     1 |     2 | low      |
| D4  | Sticky header covers headings reached through documentation links                                        | internal/site/assets/site.css:71 (`.top`)                                                                        |     1 |     2 | medium   |
| D5  | Status tint dots disappear on artwork                                                                    | internal/site/assets/site.css:299 (`.tint-dot .icon::after`)                                                     |     1 |     2 | medium   |
| D6  | Accent tint colors the entire preview symbol                                                             | internal/site/assets/site.css:295 (`.tint-glyph .icon, .tint-accent .icon`)                                      |     1 |     3 | medium   |
| D7  | Opaque chip and menu previews omit the contrasting foreground                                            | internal/site/assets/site.css:296 (`.tint-chip .icon`), internal/site/assets/site.css:325 (`.menu-tinted .menu`) |     1 |     3 | medium   |
| D8  | State buttons leave their selection invisible to assistive technology                                    | internal/site/assets/layout.html:51 (preview click handler)                                                      |     1 |     3 | medium   |
| D9  | A shortcut can spill out of a row with a subtitle                                                        | internal/site/assets/site.css:331 (`.row > .key`)                                                                |     1 |     2 | low      |
| D10 | YAML comments are too faint to read at the default code size                                             | internal/site/assets/site.css:190 (`.yaml .c`)                                                                   |     1 |     2 | low      |
| D11 | On mobile, keyboard focus jumps past the article to the sidebar                                          | internal/site/assets/site.css:376 (mobile .sidebar)                                                              |     2 |     1 | low      |
| D12 | The header navigation overflows narrow phone viewports                                                   | internal/site/assets/site.css:92 (.top-nav)                                                                      |     3 |     1 | medium   |
| D13 | Wide schema tables push the document beyond phone viewports                                              | internal/site/assets/site.css:197 (table)                                                                        |     3 |     1 | medium   |
| D14 | Resizing across the mobile breakpoint moves the sidebar and drops keyboard focus from it                 | internal/site/assets/layout.html:49 (placeSidebar)                                                               |     4 |     5 | medium   |
| D15 | The active preview state button is hard to read in light mode                                            | internal/site/assets/site.css:245 (.state[aria-pressed="true"])                                                  |     4 |     5 | medium   |
| D16 | Dark-mode preview row highlights wash out their white text                                               | internal/site/assets/site.css:358 (.row.action:hover, .row.sub:hover, .row.sub:focus)                            |     4 |     3 | medium   |
| D17 | Light-mode documentation links fall below the normal-text contrast minimum                               | internal/site/assets/site.css:62 (a)                                                                             |     4 |     4 | medium   |
| D18 | A leading plain badge runs into the menu label with no separation                                        | internal/site/assets/site.css:289 (.run)                                                                         |     4 |     2 | low      |
| D19 | Submenu arrows can overlap their row labels                                                              | internal/site/assets/site.css:348 (.row)                                                                         |     5 |     4 | medium   |
| D20 | The top navigation and page pager landmarks have indistinguishable names for assistive technology        | internal/site/assets/layout.html:12 (top navigation), internal/site/assets/layout.html:36 (pager)                |     6 |     1 | low      |
| D21 | Status text wraps inside the fixed-height status item                                                    | internal/site/assets/site.css:274 (.statusitem), internal/site/assets/site.css:323 (.badge)                      |     6 |     1 | low      |
| D22 | A submenu row's subtitle can push the chevron below the row                                              | internal/site/assets/site.css:360 (.chev)                                                                        |     7 |     2 | medium   |
| D23 | Desktop preview submenus opened by hover or focus cover the example with no way to dismiss them in place | internal/site/assets/site.css:375 (.row.sub:hover, .row.sub:focus, .row.sub:focus-within)                        |     7 |     1 | low      |
| D24 | Previews hide every state after the first when scripting is blocked                                      | internal/site/assets/layout.html:46 (inline preview script)                                                      |     8 |     1 | low      |
| D25 | A preview pill can wrap its text onto a second line                                                      | internal/site/assets/site.css:283 (.pill)                                                                        |     8 |     1 | low      |
| D26 | Escape can close a different submenu from the one being used with the keyboard                           | internal/site/assets/layout.html:80 (Escape key handler)                                                         |     9 |     5 | medium   |
| D27 | Narrow pages without JavaScript tab through the visually trailing sidebar before the article             | internal/site/assets/site.css:426 (narrow shell layout)                                                          |     9 |     5 | low      |
| D28 | Repeated leftward submenu placement can put items outside the viewport                                   | internal/site/assets/site.css:389 (desktop submenu placement)                                                    |     9 |     1 | low      |
| D29 | Outlined badge previews fade the foreground along with the border                                        | internal/site/assets/site.css:301 (.pill.outline)                                                                |     9 |     2 | low      |
| D30 | A preview shortcut can fall below its row title                                                          | internal/site/assets/site.css:371 (.row > .key)                                                                  |     9 |     1 | low      |
| D31 | State tabs hide their fallback before their click handlers are installed                                 | internal/site/assets/layout.html:7 (preview initialization)                                                      |    10 |     1 | low      |
| D32 | Escape throws on Safari versions that can still open the Jobs flyouts                                    | internal/site/assets/layout.html:80 (Escape keydown handler)                                                     |    10 |     1 | low      |
| D33 | The artwork preview undersizes the icons it is meant to demonstrate                                      | internal/site/assets/site.css:290 (artwork icon sizing)                                                          |    10 |     1 | low      |
| D34 | Preview badges and pills collapse spaces that the app draws                                              | internal/site/assets/site.css:339 (badge and pill whitespace)                                                    |    11 |     1 | low      |
| D35 | A touch-only tablet can get the desktop submenus that depend on hover to open                            | internal/site/assets/site.css:399 (submenu visibility rules)                                                     |    12 |     1 | low      |
| D36 | Enlarged text can leave linked headings hidden under the sticky header                                   | internal/site/assets/site.css:52 (html scroll padding)                                                           |    12 |     1 | low      |
| D37 | Forced colors mode removes the keyboard focus indicator from submenu rows                                | internal/site/assets/site.css:375 (submenu focus rule)                                                           |    12 |     1 | low      |
| D38 | Changing the layout across the breakpoint can move the focused sidebar link off screen                   | internal/site/assets/layout.html:55 (placeSidebar)                                                               |    13 |     1 | low      |
| D39 | Preview menus lose AppKit's shared icon column                                                           | internal/site/assets/site.css:384 (.row > .icon)                                                                 |    13 |     1 | low      |
| D40 | Opaque menu tints can make preview text hard to read in light mode                                       | internal/site/assets/site.css:354 (.menu-tinted .menu)                                                           |    13 |     1 | low      |
| D41 | Dark-mode links in article prose are identifiable only by color before hover                             | internal/site/assets/site.css:64 (base anchor styles)                                                            |    13 |     1 | low      |
