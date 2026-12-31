## A poll can keep a repeated field's text for a different action
- where: internal/backend/swiftappkit/runtime/menu/Menu.swift:294 (Reuse.action)
- scenario: A repeated field runs `[finder, "{{query == 'query' ? 'all' : it.id}}", "{{query}}"]` with a constant placeholder. Type "invoice" in the only row, then let a poll replace its id from "personal" to "work". Both actions yield the same argv for the hard-coded probe "query", so refresh keeps the text and Enter searches work. For the pending text, the old and new actions have different argv, so the replacement should start empty.
- evidence: read
- severity: medium
- fix:
- size: function
- cause: action identity sampled with unrelated input
- confidence: sure

## Reordering same-title submenus discards queries for actions that are still present
- where: internal/backend/swiftappkit/runtime/menu/Menu.swift:343 (Reuse.pairSubmenus)
- scenario: Repeat a submenu titled "Files" over two accounts, each with a search field whose argv contains that account's id. Type in the first submenu and let a poll reverse the accounts. The equal title counts make refresh pair the submenus by position. Each inner refresh then sees a changed account id and replaces its field. The matching action still exists in the other row, so the query should follow that row.
- evidence: read
- severity: medium
- fix:
- size: function
- cause: title matching consumes ambiguous submenus before comparing actions
- confidence: sure

## Field reuse treats distinct Unicode action arguments as equal
- where: internal/backend/swiftappkit/runtime/menu/Menu.swift:327 (Reuse.pairFields)
- scenario: A repeated search field with a constant placeholder posts a JSON object whose dynamic key is the current row's name and whose value is the query. A poll replaces a row named with precomposed "café" with one named using "e" plus a combining acute accent. Swift's String dictionary keys compare the rendered bodies as canonically equivalent. Refresh carries the old query forward even though Enter sends a different UTF-8 key, which a server can distinguish just as perch's POST duplicate-key check does.
- evidence: read
- severity: low
- fix:
- size: function
- cause: canonical string equality for byte-distinct actions
- confidence: sure

## Files read
internal/backend/swiftappkit/runtime/menu/Badge.swift
internal/backend/swiftappkit/runtime/menu/Field.swift
internal/backend/swiftappkit/runtime/menu/Look.swift
internal/backend/swiftappkit/runtime/menu/Menu.swift
<!-- done: 3 findings, files read: 4 -->
