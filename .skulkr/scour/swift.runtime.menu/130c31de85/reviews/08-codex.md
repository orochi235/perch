## Badge line breaks are dropped or collapsed instead of becoming spaces
- where: internal/backend/swiftappkit/runtime/menu/Badge.swift:38 (Badges.shown)
- scenario: A pill gets "Build\n\nfailed" from a watched JSON string → it draws "Build failed" instead of replacing each line break with a space. Leading and trailing line breaks also disappear.
- evidence: read
- severity: low
- size: line
- cause: split omits empty subsequences
- confidence: sure

## A whitespace-only search query never reaches its action
- where: internal/backend/swiftappkit/runtime/menu/Field.swift:41 (FieldItem.enter)
- scenario: A user types one space in a field wired to a literal text search via run and presses Enter → the menu stays open and the command never receives the space as its argument. The schema reserves this behavior for empty input and promises the text as typed for run.
- evidence: read
- severity: low
- size: line
- cause: trimming before the emptiness check
- confidence: sure

## A changing field placeholder discards input during a poll
- where: internal/backend/swiftappkit/runtime/menu/Menu.swift:188 (Draw.match)
- scenario: A field uses "Search {{jobs.data.jobs.size()}} jobs" as its placeholder. A job arrives as the user types → refresh replaces the field, losing the query and editor focus, though the same field and action remain present.
- evidence: read
- severity: medium
- fix: internal/backend/swiftappkit/render/menu.go, internal/backend/swiftappkit/runtime/menu/Menu.swift, internal/backend/swiftappkit/runtime/Preview.swift
- size: design
- cause: presentation text doubles as field identity
- confidence: sure

## Duplicate field placeholders can transfer a typed query to a different action
- where: internal/backend/swiftappkit/runtime/menu/Menu.swift:188 (Draw.match)
- scenario: Two guarded fields both say "Search" and run commands for different services. While the user types into the first, its guard becomes false → refresh keeps the first editor and binds the second command to it. Enter runs the search against the other service.
- evidence: read
- severity: medium
- fix: internal/backend/swiftappkit/render/menu.go, internal/backend/swiftappkit/runtime/menu/Menu.swift, internal/backend/swiftappkit/runtime/Preview.swift
- size: design
- cause: matching fields by nonunique placeholders
- confidence: sure

## A poll can leave a submenu with fields but no autofocus
- where: internal/backend/swiftappkit/runtime/menu/Menu.swift:175 (Draw.refresh)
- scenario: A submenu originally has two guarded fields and both disappear in a poll that reveals a third. If the submenu remains matched through a field in a nested submenu, refresh removes both old fields, checks focus before inserting the replacement, and never marks the replacement for focus. Opening that submenu while the outer menu remains open does not put the keyboard in the field.
- evidence: read
- severity: medium
- size: function
- cause: focus assignment ignores newly inserted fields
- confidence: sure

## Reordering repeated search rows can discard the active editor
- where: internal/backend/swiftappkit/runtime/menu/Menu.swift:159 (Draw.refresh)
- scenario: An each list has fields "Search web" and "Search docs", in that order. The user types in "Search web" while the next poll returns docs before web → matching docs consumes both old entries, so refresh destroys the active web field and inserts an empty replacement even though its placeholder and action are unchanged.
- evidence: read
- severity: medium
- size: function
- cause: forward-only matching discards preceding fields
- confidence: sure

## Files read

internal/backend/swiftappkit/runtime/menu/Badge.swift
internal/backend/swiftappkit/runtime/menu/Field.swift
internal/backend/swiftappkit/runtime/menu/Look.swift
internal/backend/swiftappkit/runtime/menu/Menu.swift

<!-- done: 6 findings, files read: 4 -->
