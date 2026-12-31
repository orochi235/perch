## Plain badges ignore the label's configured font weight
- where: internal/backend/swiftappkit/runtime/menu/Badge.swift:53 (Badges.run)
- scenario: Set `weight: bold` on a row with a plain count badge. The title is bold but the inline count is always regular, even though the badge is part of the label's text and the row sets the label's weight.
- evidence: read
- severity: low
- fix: internal/backend/swiftappkit/runtime/menu/Look.swift
- size: function
- cause: hard-coded regular weight in the tabular-digit font
- confidence: sure

## A repeated field can keep text after its action changes
- where: internal/backend/swiftappkit/runtime/menu/Menu.swift:294 (Reuse.action)
- scenario: A repeated search row has `run: [search, "{{it.mode ? query : 'query'}}"]`. A poll flips `mode` from true to false while the user has typed `database`. Both closures emit the same argv for the synthetic input `query`, so the field keeps the text. Enter now searches for the literal `query` instead of `database`. The changed action should cause the text to clear when there is no row with the old action.
- evidence: read
- severity: medium
- fix: internal/backend/swiftappkit/render/menu.go, internal/backend/swiftappkit/runtime/menu/Field.swift
- size: design
- cause: comparing query-dependent actions on a single synthetic input
- confidence: sure

## Queries are lost when repeated submenu titles trade places
- where: internal/backend/swiftappkit/runtime/menu/Menu.swift:343 (Reuse.pairSubmenus)
- scenario: An `each:` lists two jobs using their queue positions as submenu titles, `Job 1` and `Job 2`. Each submenu contains a search field whose command includes the stable job ID and the query. A poll swaps the jobs' positions while a query is in progress. Title matching reserves both old submenus before looking at their fields. Each subsequent recursive refresh sees a different action inside its old submenu and drops the field, although the original action still exists under the other title. The query should follow its job.
- evidence: read
- severity: medium
- fix:
- size: function
- cause: title matches exclude stronger field matches
- confidence: sure

## Reused submenus compare later polls against outdated ancestor labels
- where: internal/backend/swiftappkit/runtime/menu/Menu.swift:183 (Draw.refresh)
- scenario: An `each:` row labeled `web (1)` has a search field with a stable command and a nested submenu labeled `Files (1)` with ordinary action items. One poll changes the outer title to `web (2)`. The outer row is retained through the stable search action and the nested submenu through its unchanged title. A second poll leaves the outer title alone and changes the nested title to `Files (2)`. The old nested item still has `web (1)` in its origin, so the origin fallback misses and replaces the nested submenu. If it is open, this closes it even though the containing row has stayed the same since the previous poll.
- evidence: read
- severity: medium
- fix:
- size: function
- cause: submenu origin is stored only at construction
- confidence: sure

## A shared search field blocks reuse of renamed submenus with distinct search actions
- where: internal/backend/swiftappkit/runtime/menu/Menu.swift:408 (Reuse.sole)
- scenario: An `each:` draws Web and Docs submenus with a changing count in each title. Both contain a global search with identical argv, and each contains a second search with its own stable service ID in argv. A poll changes both counts while the user types in Web's service search. The unique service command identifies Web on both sides of the poll, but the shared global command makes `sole` return nil anyway. The open submenu is replaced and the service query disappears even though its action still exists and identifies the submenu.
- evidence: read
- severity: medium
- fix:
- size: function
- cause: a shared action vetoes an otherwise unique submenu match
- confidence: sure

## Repeated fields conflate distinct command arguments with canonically equivalent text
- where: internal/backend/swiftappkit/runtime/menu/Menu.swift:326 (Reuse.pairFields)
- scenario: A JSON watch emits a job ID used as a separate argv element in a repeated search field. One poll replaces ID `café` (U+00E9) with `café` (U+0065 U+0301), which a command or remote service can distinguish by bytes. A constant search placeholder and Swift's canonical String equality give both rows the same reuse key. The old query remains and Enter sends it with the new ID, although the action for the original ID disappeared.
- evidence: read
- severity: low
- fix:
- size: function
- cause: canonical string equality in keys for byte-sensitive actions
- confidence: sure

## Files read

internal/backend/swiftappkit/runtime/menu/Badge.swift
internal/backend/swiftappkit/runtime/menu/Field.swift
internal/backend/swiftappkit/runtime/menu/Look.swift
internal/backend/swiftappkit/runtime/menu/Menu.swift

<!-- done: 6 findings, files read: 4 -->
