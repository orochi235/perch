# site.part2: saturation

Repeated blind reviews of the area `site.part2` (4 files, 666 lines) at the frozen commit
`f7d1917469`, with no fixes between them, from `codex`.
Each occasion is one review, or one ingested report; its findings are matched against the ledger of distinct
defects so far. Reviews stop once fewer than 1 defect per thousand lines is estimated unseen, the chance that the next occasion
finds something new falls under 20%, the next defect would cost over $0.26, or 40 occasions have run.
Stopped: D16 has been found 6 times, so it goes to a spot fix first. The next defect should cost about $0.23. `skulkr ledger report site.part2` rewrites this file from the ledger.

## Yield by occasion

The estimates on each row are Chao2 over every occasion up to it. "Unseen" is the estimated number of defects no
occasion has found; "next-new" is the chance the next occasion's finding is one of them. "$/defect" is what every
occasion up to the row has cost, divided by the distinct defects found so far.

|   # | source | findings | new | distinct |  Q1 |  Q2 | est. total | unseen | next-new |  cost | $/defect | minutes |
|----:|--------|---------:|----:|---------:|----:|----:|-----------:|-------:|---------:|------:|---------:|--------:|
|   1 | codex  |        8 |   8 |        8 |   8 |   0 |          – |      – |        – | $0.28 |    $0.04 |     1.5 |
|   2 | codex  |        8 |   3 |       11 |   6 |   5 |       12.8 |    1.8 |    14.1% | $0.26 |    $0.05 |     1.4 |
|   3 | codex  |        8 |   2 |       13 |   6 |   3 |       17.0 |    4.0 |    16.7% | $0.26 |    $0.06 |     1.7 |
|   4 | codex  |        5 |   0 |       13 |   4 |   5 |       14.2 |    1.2 |     7.3% | $0.24 |    $0.08 |     1.6 |
|   5 | codex  |       10 |   3 |       16 |   6 |   3 |       20.8 |    4.8 |    12.0% | $0.29 |    $0.08 |     2.0 |
|   6 | codex  |        5 |   0 |       16 |   6 |   2 |       23.5 |    7.5 |    11.8% | $0.24 |    $0.10 |     1.5 |

## Estimates

Chao2 over one source is a floor for what that reviewer can find: its reviews resemble each other, so it misses
the same things every time. Chapman between two sources is better while they find different kinds of defect.

| over        | estimator | occasions | distinct | est. total | unseen | next-new | overlap |
|-------------|-----------|----------:|---------:|-----------:|-------:|---------:|--------:|
| codex       | Chao2     |        14 |       29 |       42.4 |   13.4 |    15.4% |       – |
| all sources | Chao2     |        14 |       29 |        6.0 |   13.4 |    15.4% |       – |

## Defects

Each source's column counts the occasions that found the defect.

| id  | defect                                                                                                                              | where                                                   | first | codex | severity |
|-----|-------------------------------------------------------------------------------------------------------------------------------------|---------------------------------------------------------|------:|------:|----------|
| D1  | A code comment can cut a reference page in half                                                                                     | internal/site/load.go:97 (schemaSection)                |     – |     0 | medium   |
| D2  | Links to unpublished Markdown files lose their target heading                                                                       | internal/site/render.go:87 (Site.rewrite)               |     – |     0 | medium   |
| D3  | The same heading in two reference sections redirects local links to the later section                                               | internal/site/load.go:48 (Load)                         |     – |     0 | medium   |
| D4  | Links to Setext headings land at the top of the page                                                                                | internal/site/load.go:154 (headings)                    |     – |     0 | low      |
| D5  | Relative Markdown images fail when published at a different URL                                                                     | internal/site/render.go:55 (Transform)                  |     – |     0 | medium   |
| D6  | Duplicate section slugs silently drop reference content                                                                             | internal/site/load.go:156 (Site.checkSchemaIsPublished) |     – |     0 | medium   |
| D7  | Rewritten links to local pages lose their query string                                                                              | internal/site/render.go:103 (Site.rewrite)              |     – |     0 | low      |
| D8  | Markdown reference definitions stop working across schema sections                                                                  | internal/site/load.go:100 (schemaSection)               |     – |     0 | medium   |
| D9  | Valid tab-separated schema headings bypass section coverage                                                                         | internal/site/load.go:113 (sectionStarts)               |     – |     0 | medium   |
| D10 | Relative SVG image URLs lose their view fragment                                                                                    | internal/site/render.go:138 (Site.publishImage)         |     – |     0 | low      |
| D11 | A later placeholder can be substituted into an earlier code example                                                                 | internal/site/render.go:59 (renderMarkdown)             |     – |     0 | low      |
| D12 | HTML blocks can hide real schema sections from publication                                                                          | internal/site/load.go:110 (sectionStarts)               |     – |     0 | low      |
| D13 | Markdown headings indented by up to three spaces evade schema section coverage                                                      | internal/site/load.go:113 (sectionStarts)               |     – |     0 | low      |
| D14 | Splitting the schema into pages loses the original fragment of later headings that share a name, so links to them no longer resolve | internal/site/load.go:50 (Load)                         |     1 |     5 | medium   |
| D15 | The link check accepts a directory as a valid target where an index file is required                                                | internal/site/links.go:148 (tree.serves)                |     1 |     2 | low      |
| D16 | A mistyped link to a repository file passes the site build without an error                                                         | internal/site/render.go:160 (Site.rewrite)              |     1 |     6 | medium   |
| D17 | Markdown image paths containing character references are copied under the wrong filename                                            | internal/site/render.go:166 (Site.publishImage)         |     1 |     3 | medium   |
| D18 | Images written as raw HTML bypass asset publishing                                                                                  | internal/site/render.go:112 (Site.rewriteLinks)         |     1 |     1 | medium   |
| D19 | The link checker rejects links to valid named HTML anchors                                                                          | internal/site/links.go:97 (readPage)                    |     1 |     6 | low      |
| D20 | The link checker rejects uppercase forms of the top-of-page fragment                                                                | internal/site/links.go:61 (checkLinks)                  |     1 |     3 | low      |
| D21 | A duplicate nav entry can replace an entire schema page without failing the build                                                   | internal/site/load.go:40 (Load)                         |     1 |     5 | medium   |
| D22 | Publishing one schema section twice passes the publication check                                                                    | internal/site/load.go:153 (checkSchemaIsPublished)      |     2 |     1 | low      |
| D23 | Markdown backslash escapes in link or image destinations can make existing images fail the build                                    | internal/site/render.go:113 (rewriteLinks)              |     2 |     3 | medium   |
| D24 | Raw HTML links and anchors are not rewritten to follow a schema section to its new page                                             | internal/site/render.go:107 (rewriteLinks)              |     2 |     4 | medium   |
| D25 | The link check rejects valid text fragment links                                                                                    | internal/site/links.go:62 (checkLinks)                  |     3 |     1 | low      |
| D26 | Broken video poster URLs pass the link check                                                                                        | internal/site/links.go:93 (readPage)                    |     3 |     2 | low      |
| D27 | Inert template IDs can satisfy links that cannot scroll anywhere                                                                    | internal/site/links.go:95 (readPage)                    |     5 |     1 | low      |
| D28 | Wrapping a reference section heading changes its navigation key                                                                     | internal/site/load.go:179 (anchor)                      |     5 |     1 | low      |
| D29 | Heading links copied from GitHub fail for accented words and underscores                                                            | internal/site/render.go:61 (Page.parse)                 |     5 |     1 | medium   |
