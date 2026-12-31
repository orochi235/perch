## A repeated field loses its typed query when its action moves to another existing submenu
- where: internal/backend/swiftappkit/runtime/menu/Menu.swift:175 (Draw.refresh)
- scenario: Each project opens a submenu with a project-wide search and repeated per-job search fields, whose commands include the job ID. Type in the search for job 42 under project A. A poll moves job 42 to project B, while both projects and their project-wide searches stay. The per-job search still runs exactly the same command. The project-wide searches give the submenu matcher conflicting owners, so the unchanged project titles pair instead. Refresh then compares fields only within each paired submenu, discarding the editor in A and building an empty one in B. The schema says the poll keeps the text when a row still has the same action.
- evidence: read
- severity: medium
- fix:
- size: design
- cause: field reuse is scoped to matched parent menus
- confidence: sure

## A change to an unused action branch clears a repeated field
- where: internal/backend/swiftappkit/runtime/menu/Menu.swift:337 (Reuse.pairFields)
- scenario: A repeated field runs `[search, "{{it.useDefault ? it.defaultTerm : query}}"]`. While a row has `useDefault: false`, type into it and let a poll change only `defaultTerm`. The emitted identity includes the default term because CEL lowering walks both branches of a query-dependent expression. Pairing rejects the changed identity and creates a blank field, even though every possible query still produces the identical argv for that row.
- evidence: read
- severity: medium
- fix: internal/celswift/reads.go
- size: design
- cause: field matching treats unused branch values as action changes
- confidence: sure

## A placeholder change can leave a stale byte key that mispairs the field on the next poll
- where: internal/backend/swiftappkit/runtime/menu/Field.swift:55 (FieldItem.update)
- scenario: A repeated field uses the row's filename as its placeholder and runs the same `[search, "{{query}}"]` for every row. Type into the row whose name is NFC `Café`. A poll returns that name in decomposed form after a file is moved between filesystems. The reads-only fallback correctly keeps the field, but Swift string equality skips storing the new spelling. A second poll returns both spellings, as a case-sensitive byte-preserving filesystem can. The exact-byte pass now gives the typed text to the newly added NFC row because the retained field still carries the old bytes. It should match the decomposed row that survived the immediately preceding poll.
- evidence: read
- severity: low
- fix:
- size: line
- cause: canonical equality skips updating a byte-sensitive key
- confidence: sure

## A literal newline-only pill can leave a clickable blank row
- where: internal/backend/swiftappkit/runtime/menu/Badge.swift:40 (Badges.shown)
- scenario: A menu action with no label, icon, or subtitle uses `badges: [{text: "\n"}]` as its only presentation. The static check counts the nonempty badge list, but the runtime correctly draws no pill for a newline-only badge. This accepts and enables a row with nothing visible. The schema requires refusing a statically blank action. Keep the existing newline normalization and account for it at build time.
- evidence: read
- severity: low
- fix: internal/spec/menu/menu.go
- size: function
- cause: static visibility counts badge presence instead of drawable content
- confidence: sure

## Files read

internal/backend/swiftappkit/runtime/menu/Badge.swift
internal/backend/swiftappkit/runtime/menu/Field.swift
internal/backend/swiftappkit/runtime/menu/Look.swift
internal/backend/swiftappkit/runtime/menu/Menu.swift
<!-- done: 4 findings, files read: 4 -->
