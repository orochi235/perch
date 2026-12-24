## Newline-only badge text disappears
- where: internal/backend/swiftappkit/runtime/menu/Badge.swift:38 (shown)
- scenario: A pill with text "\n" and no symbol is dropped, although the schema says to draw the line break as a space. Text such as "Up\n\nDown" also loses one of the two spaces.
- evidence: read
- severity: low
- size: line
- cause: split discards empty segments before the empty-badge check
- confidence: sure

## A changing search placeholder discards the active field
- where: internal/backend/swiftappkit/runtime/menu/Menu.swift:187 (match)
- scenario: Type in a field whose placeholder is "Search ({{jobs.data.items.size()}})" while a poll changes the job count. The same YAML field is rebuilt with an empty query and loses its editor because its placeholder changed. The poll should update the hint and action while keeping the typed text and editor.
- evidence: read
- severity: medium
- fix: internal/backend/swiftappkit/render/menu.go, internal/backend/swiftappkit/runtime/menu/Field.swift
- size: design
- cause: the evaluated placeholder doubles as field identity
- confidence: sure

## A disappearing field can transfer the query to a different action
- where: internal/backend/swiftappkit/runtime/menu/Menu.swift:187 (match)
- scenario: Two fields use the same placeholder "Search", one guarded by a watch condition and submitting to the issue tracker, the second submitting to the docs site. Type in the first, then let a poll hide it. Refresh keeps its view and replaces its submit closure with the docs action. Pressing Enter can send the issue query to the docs site. The surviving docs field should retain only its own input and editor.
- evidence: read
- severity: medium
- fix: internal/backend/swiftappkit/render/menu.go
- size: design
- cause: placeholder matching conflates distinct declarations
- confidence: sure

## Reordering submenu rows can discard an active search that still exists
- where: internal/backend/swiftappkit/runtime/menu/Menu.swift:159 (refresh)
- scenario: An each list sorts jobs by recent activity. The open menu has Web then Docs submenus, both with search fields, and the user is typing in Web. A poll reverses their order. Matching Docs first drops Web from the reuse candidates, so refresh removes the existing Web submenu and recreates its field empty, despite Web still having the same title and field.
- evidence: read
- severity: medium
- size: design
- cause: reuse is limited to a forward-only subsequence
- confidence: sure

## A field added to a retained submenu can open without keyboard focus
- where: internal/backend/swiftappkit/runtime/menu/Menu.swift:175 (refresh)
- scenario: A closed submenu contains a nested submenu with a field, so the top-level refresh retains it. A poll makes a guarded direct field appear in the closed submenu. The focus scan runs before insertion and sees no direct fields, so opening that submenu leaves the new field without the keyboard even though it is the first direct field.
- evidence: read
- severity: medium
- size: function
- cause: focus assignment sees only surviving views
- confidence: sure

## Files read

internal/backend/swiftappkit/runtime/menu/Badge.swift
internal/backend/swiftappkit/runtime/menu/Field.swift
internal/backend/swiftappkit/runtime/menu/Look.swift
internal/backend/swiftappkit/runtime/menu/Menu.swift

<!-- done: 5 findings, files read: 4 -->
