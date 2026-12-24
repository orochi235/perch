## Pill badges delete leading and trailing line breaks and collapse consecutive breaks
- where: internal/backend/swiftappkit/runtime/menu/Badge.swift:37 (Badges.shown)
- scenario: A badge template renders a multiline status such as "Ready\n\nRetrying". The pill displays "Ready Retrying", although the schema says each line break is drawn as a space. A badge consisting only of a line break is dropped entirely.
- evidence: read
- severity: low
- size: line
- cause: split omits empty subsequences
- confidence: sure

## A poll can submit a search against the wrong repeated row
- where: internal/backend/swiftappkit/runtime/menu/Menu.swift:185 (Draw.match)
- scenario: Use an each: list of records to make fields with the same "Filter" placeholder and run arguments containing both it.id and query. Type in the field for record A and let a poll insert record B before A. The old A field is matched to B, retains A's typed query, and gets B's submit closure. Enter runs the query against B. Matching should preserve the field's record identity or discard its text if identity cannot be established.
- evidence: read
- severity: medium
- fix: internal/backend/swiftappkit/render/menu.go
- size: design
- cause: placeholders substitute for row identity during reconciliation
- confidence: sure

## Refreshed submenus can reopen with the keyboard on a later field
- where: internal/backend/swiftappkit/runtime/menu/Menu.swift:175 (Draw.refresh)
- scenario: Open the status menu with a submenu containing a fallback search field. While the status menu stays open, a poll makes an earlier conditional field appear in the same submenu. When that submenu opens, the fallback still has the autofocus flag and the earlier field has none. If a poll replaces the submenu's only field with one of another placeholder, neither field takes focus on reopen.
- evidence: read
- severity: medium
- size: function
- cause: autofocus is calculated from surviving items before insertion
- confidence: sure

## Polling a reordered list replaces a surviving field and loses its input
- where: internal/backend/swiftappkit/runtime/menu/Menu.swift:159 (Draw.refresh)
- scenario: An each: field uses distinct record names as placeholders. With rows A then B, type into A. The next poll returns the same records ordered B then A. Matching B removes A from the available matches, so A is redrawn and the typed query is lost, even though A is still present with the same placeholder.
- evidence: read
- severity: medium
- size: design
- cause: matching a later item discards every earlier candidate
- confidence: sure

## A changing placeholder erases the active search query
- where: internal/backend/swiftappkit/runtime/menu/Menu.swift:188 (Draw.match)
- scenario: Use a field with the placeholder "Search {{jobs.data.jobs.size()}} jobs". Type while the status menu is open and let the next poll change the count. The lowered field node still comes from the same YAML item, but the old field is removed because its title differs. The typed query and editor are lost. The existing field should update its placeholder and action while preserving the query.
- evidence: read
- severity: medium
- fix: internal/backend/swiftappkit/render/menu.go
- size: design
- cause: rendered placeholder is used as field identity
- confidence: sure

## Reopening a submenu keeps its previously typed search text
- where: internal/backend/swiftappkit/runtime/menu/Menu.swift:130 (Draw.item)
- scenario: Open a submenu containing a field, type a query without submitting, move to a sibling row to close the submenu, then reopen the submenu while the status dropdown is still tracking. The submenu has the same FieldItem and search control, so the query remains. The schema says the text is gone the next time that menu opens. Only the top-level controller has a menuNeedsUpdate rebuild hook.
- evidence: read
- severity: medium
- size: design
- cause: submenu instances have no open or close lifecycle for fields
- confidence: likely

## Files read

internal/backend/swiftappkit/runtime/menu/Badge.swift
internal/backend/swiftappkit/runtime/menu/Field.swift
internal/backend/swiftappkit/runtime/menu/Look.swift
internal/backend/swiftappkit/runtime/menu/Menu.swift

<!-- done: 6 findings, files read: 4 -->
