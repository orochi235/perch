## A poll can keep a query for a different command when the commands agree on the probe string
- where: internal/backend/swiftappkit/runtime/menu/Menu.swift:294 (Reuse.action)
- scenario: A repeated field runs `[search, "{{query == 'query' ? 'default' : it.id}}", "{{query}}"]`. The only row is replaced by a row with a different ID while the user has typed `invoice`. Both factories produce the same argv for the hard-coded probe `query`, so the text survives and Enter searches the replacement ID. The old action is gone for the text the user actually typed, so the field should clear.
- evidence: read
- severity: medium
- fix: internal/backend/swiftappkit/render/menu.go
- size: design
- cause: action identity inferred from one sample query
- confidence: sure

## Adding a same-titled submenu erases a query whose action still exists
- where: internal/backend/swiftappkit/runtime/menu/Menu.swift:343 (Reuse.pairSubmenus)
- scenario: An `each:` submenu uses the job name as its title and contains a search field whose argv includes the job ID. While typing in the only `Worker` submenu (ID 42), a poll adds another `Worker` (ID 43). The title bucket changes from one to two, and both buckets are excluded from the descendant-action fallback because the title exists on both sides. The original submenu closes and its query disappears even though the same field action survives uniquely in ID 42.
- evidence: read
- severity: medium
- size: function
- cause: descendant matching excludes unresolved shared titles
- confidence: sure

## Reused submenus keep old ancestor labels for later polls
- where: internal/backend/swiftappkit/runtime/menu/Menu.swift:183 (Draw.refresh)
- scenario: A repeated project submenu titled `Web 1` has a project-ID search field and an actions-only nested submenu titled `Deploy (1)`. A poll changes the project title to `Web 2`, with the search action unchanged, so the project is reused and the nested submenu is reused by title. With the nested submenu open, the next poll changes only its title to `Deploy (2)`. Its saved origin still says `Web 1`, so the ancestor match fails and the submenu is replaced and closed. The ancestor label stayed `Web 2` across that poll, which should keep the nested submenu open.
- evidence: read
- severity: medium
- size: function
- cause: refresh discards the incoming origin
- confidence: sure

## A shared search action vetoes a unique match for a renamed submenu
- where: internal/backend/swiftappkit/runtime/menu/Menu.swift:404 (Reuse.sole)
- scenario: Each project submenu contains a global search field and a project search field whose command includes the project ID. The titles include changing counts, and a poll updates the counts for both Web and Docs while the user types into Web's project search. Each project search still identifies exactly one submenu before and after the poll. The global search is shared, so its owner is nil and sole returns nil even when the project search identifies Web unambiguously. The poll closes the submenu and discards the query for an unchanged project action.
- evidence: read
- severity: medium
- size: function
- cause: ambiguous evidence overrides a unique action match
- confidence: sure

## Field reuse treats byte-distinct command arguments as identical
- where: internal/backend/swiftappkit/runtime/menu/Menu.swift:326 (Reuse.pairFields)
- scenario: A repeated field runs a search command with a record key from JSON and the typed query as separate arguments. One poll replaces the sole record keyed by precomposed é with a different record keyed by e followed by a combining acute accent. A command that passes the key to a byte-sensitive lookup distinguishes the two, but the Swift String dictionary key equates them. The field keeps its query and Enter passes it to the replacement record.
- evidence: read
- severity: low
- size: function
- cause: canonical string equality used for argv identity
- confidence: sure

## Files read

internal/backend/swiftappkit/runtime/menu/Badge.swift
internal/backend/swiftappkit/runtime/menu/Field.swift
internal/backend/swiftappkit/runtime/menu/Look.swift
internal/backend/swiftappkit/runtime/menu/Menu.swift

<!-- done: 5 findings, files read: 4 -->
