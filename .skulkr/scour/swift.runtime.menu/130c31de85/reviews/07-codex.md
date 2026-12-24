## A poll can move a typed query to a different action with the same placeholder
- where: internal/backend/swiftappkit/runtime/menu/Menu.swift:188 (Draw.match)
- scenario: Two mutually exclusive field rows both say "Search", one opening the production search page and one opening the staging page. If a poll switches the active branch while a query is being typed, refresh retains the field and text and replaces its submit closure with the other row's action. Enter sends the query to the newly visible destination. Only the same logical row should inherit an in-progress query. An each list whose first row disappears can produce the same mix-up with a shared placeholder.
- evidence: read
- severity: high
- fix: internal/backend/swiftappkit/render/menu.go, internal/backend/swiftappkit/runtime/menu/Field.swift
- size: design
- cause: field identity is its displayed placeholder
- confidence: sure

## Changing a field's interpolated placeholder during a poll discards its query
- where: internal/backend/swiftappkit/runtime/menu/Menu.swift:188 (Draw.match)
- scenario: Type in a field whose placeholder is "Search {{jobs.data.count}} jobs". When the count changes on a poll, refresh creates an empty replacement and removes the active field. The same field should keep its edit and update its placeholder and action from the latest poll.
- evidence: read
- severity: medium
- fix: internal/backend/swiftappkit/render/menu.go, internal/backend/swiftappkit/runtime/menu/Field.swift
- size: design
- cause: mutable placeholder used as identity
- confidence: sure

## A submenu can inherit the query from a different submenu that shared its field label
- where: internal/backend/swiftappkit/runtime/menu/Menu.swift:194 (Draw.match)
- scenario: An each list of repositories has a submenu titled with each repository name and a "Find issue" field that submits against that repository. If a poll replaces the first repository with a new one, refresh can reuse its submenu and the typed query for the new repository. The fallback sees the old title disappear and the shared placeholder, then recursively updates the submit closure for the new repository. Each repository should have its own field state.
- evidence: read
- severity: medium
- fix: internal/backend/swiftappkit/render/menu.go
- size: design
- cause: submenu rename heuristic also matches unrelated rows
- confidence: sure

## A submenu field can retain abandoned text when the submenu opens again
- where: internal/backend/swiftappkit/runtime/menu/Menu.swift:129 (Draw.item)
- scenario: Open a submenu, type in its field, move back to the parent menu without submitting, and open that submenu again during the same parent tracking session. The submenu has no open-time update or reset hook and still owns the same FieldItem with the old query. The schema says the field starts empty when its menu next opens.
- evidence: read
- severity: medium
- fix: internal/backend/swiftappkit/runtime/menu/Field.swift
- size: function
- cause: fields reset only when the parent menu is rebuilt
- confidence: likely

## A poll can leave a submenu with no field eligible for initial focus
- where: internal/backend/swiftappkit/runtime/menu/Menu.swift:175 (Draw.refresh)
- scenario: A submenu contains two guarded fields with distinct placeholders. A poll swaps which one is visible while the submenu is closed and the parent menu is still open. If no field matches, the same-title submenu is rebuilt, so use a third guarded field inside a nested submenu that stays visible to keep the parent submenu eligible for reuse. Refresh removes the old direct field, checks for a focus candidate before inserting the new direct field, and leaves the new field without a focus claim when the submenu opens.
- evidence: read
- severity: medium
- fix:
- size: function
- cause: focus claim chosen before inserting new fields
- confidence: sure

## A poll can make a later submenu field take focus ahead of the first
- where: internal/backend/swiftappkit/runtime/menu/Menu.swift:176 (Draw.refresh)
- scenario: A closed submenu has a "Find issues" field. While the parent stays open, a poll makes a guarded "Find pull requests" field appear above it. The existing issue field retains its focus claim and takes the keyboard when the submenu opens, even though the pull request field now comes first. The menu should choose the first field at open time without interrupting any active edit during refresh.
- evidence: read
- severity: medium
- fix: internal/backend/swiftappkit/runtime/menu/Field.swift
- size: function
- cause: focus claim tracks survivor across submenu openings
- confidence: sure

## Reordering submenus discards an edit in a submenu that is still visible
- where: internal/backend/swiftappkit/runtime/menu/Menu.swift:159 (Draw.refresh)
- scenario: A watch supplies an each list of repositories ordered by recent activity. The user is typing in the "web" submenu when a poll reorders "web, docs" to "docs, web". Matching "docs" first removes both old entries from the candidate list. Refresh then rebuilds "web" and drops its active field and query, even though its title, placeholder and action all still identify the same row.
- evidence: read
- severity: medium
- fix:
- size: design
- cause: greedy forward matching discards earlier live candidates
- confidence: sure

## Files read

internal/backend/swiftappkit/runtime/menu/Badge.swift
internal/backend/swiftappkit/runtime/menu/Field.swift
internal/backend/swiftappkit/runtime/menu/Look.swift
internal/backend/swiftappkit/runtime/menu/Menu.swift

<!-- done: 7 findings, files read: 4 -->
