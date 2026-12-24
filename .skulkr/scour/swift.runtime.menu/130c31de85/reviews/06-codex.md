## Pill badges discard spaces at line breaks
- where: internal/backend/swiftappkit/runtime/menu/Badge.swift:38 (Badges.shown)
- scenario: A badge interpolates a poll result containing "Waiting\n\nfor approval". It displays "Waiting for approval" even though the schema says each line break is drawn as a space. Leading and trailing line breaks are stripped too, and a badge containing only a newline disappears.
- evidence: read
- severity: low
- fix: 
- size: line
- cause: splitting omits empty subsequences
- confidence: sure

## A poll can retarget a field with the same placeholder to a different job
- where: internal/backend/swiftappkit/runtime/menu/Menu.swift:188 (Draw.match)
- scenario: An each row emits field: Filter logs and runs an argument list containing both it.id and query. A user types in the field for job A. The next poll removes A, leaving job B with the same placeholder. Draw.refresh keeps A's live field and replaces its submit closure with B's, so Enter sends the query to B. The query should stay associated with A or be discarded when A disappears.
- evidence: read
- severity: medium
- fix: internal/backend/swiftappkit/render/menu.go, internal/backend/swiftappkit/runtime/Preview.swift
- size: design
- cause: field identity derived from display text
- confidence: sure

## A changing placeholder discards an in-progress query
- where: internal/backend/swiftappkit/runtime/menu/Menu.swift:188 (Draw.match)
- scenario: A single search field interpolates the current job count into its placeholder. While the user types, a poll changes that count. Matching the new placeholder against the old title fails, and refresh replaces the field, dropping its typed text and focus. The same search field should retain both while updating its placeholder and action.
- evidence: read
- severity: medium
- fix: internal/backend/swiftappkit/render/menu.go, internal/backend/swiftappkit/runtime/menu/Field.swift, internal/backend/swiftappkit/runtime/Preview.swift
- size: design
- cause: field identity derived from mutable placeholder
- confidence: sure

## A changing submenu title can transfer a query to another submenu
- where: internal/backend/swiftappkit/runtime/menu/Menu.swift:194 (Draw.match)
- scenario: Each job opens a submenu titled with its name and a changing count, and each submenu contains a Filter logs field. A poll removes the first job and updates the second job's count. With no exact title match, the second job can inherit the first job's submenu and any query typed there, now bound to the second job. Only the second job's own field state should carry forward.
- evidence: read
- severity: medium
- fix: internal/backend/swiftappkit/render/menu.go, internal/backend/swiftappkit/runtime/Preview.swift
- size: design
- cause: submenu fallback matches unrelated rows by shared placeholders
- confidence: sure

## A newly available field in a retained submenu can open without keyboard focus
- where: internal/backend/swiftappkit/runtime/menu/Menu.swift:175 (Draw.refresh)
- scenario: A submenu initially contains a focused field guarded by a condition and one nested submenu containing another field. A poll swaps the guarded field for a different one, leaving the nested submenu in place so the parent submenu is retained. The old field is removed, the focus scan finds no direct fields, and the replacement is inserted with takesFocus false. Opening that submenu while the top-level menu is still tracking leaves its first field unfocused.
- evidence: read
- severity: medium
- fix: 
- size: function
- cause: focus assignment precedes insertion and only considers surviving fields
- confidence: sure

## Reordering search rows discards a query even with unique, unchanged placeholders
- where: internal/backend/swiftappkit/runtime/menu/Menu.swift:159 (Draw.refresh)
- scenario: An each list emits Find web followed by Find docs. The user types in Find web, and the next poll reverses the order with both jobs still present. Matching Find docs consumes both old candidates, so Find web is rebuilt empty even though the original field still has an exact match. The query should survive the reorder.
- evidence: read
- severity: medium
- fix: internal/backend/swiftappkit/runtime/menu/Field.swift
- size: design
- cause: reuse discards all candidates before the first match
- confidence: sure

## Polling replaces an open submenu that contains ordinary actions
- where: internal/backend/swiftappkit/runtime/menu/Menu.swift:148 (Draw.refresh)
- scenario: With the documented Jobs menu open, a user pauses over a job's Logs and Kill submenu as a poll completes with the same jobs. The refresh removes the parent item and installs a different NSMenu with identical children, detaching the submenu the user was navigating. An unchanged open submenu should stay attached while its actions are refreshed.
- evidence: read
- severity: medium
- fix:
- size: design
- cause: refresh only reuses submenus containing fields
- confidence: likely

## Files read
internal/backend/swiftappkit/runtime/menu/Badge.swift
internal/backend/swiftappkit/runtime/menu/Field.swift
internal/backend/swiftappkit/runtime/menu/Look.swift
internal/backend/swiftappkit/runtime/menu/Menu.swift

<!-- done: 7 findings, files read: 4 -->
