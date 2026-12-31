## A poll can discard typed text while an identical search action remains
- where: internal/backend/swiftappkit/runtime/menu/Menu.swift:335 (Reuse.pairFields)
- scenario: A top-level `each:` has fields labeled Web and Docs, both running `[search, "{{query}}"]`. Click Docs and type a query. The next poll replaces the two labels with All. The placeholder pass finds nothing and the action-only pass gives All the first old field, Web, removing the Docs editor and its query. The same search action remains available and should retain the query.
- evidence: read
- severity: medium
- fix:
- size: function
- cause: action-only matching takes candidates in old menu order without considering the active editor
- confidence: sure

## A poll can clear a submenu query when two unchanged search actions move independently
- where: internal/backend/swiftappkit/runtime/menu/Menu.swift:362 (Reuse.pairSubmenus)
- scenario: An `each:` builds project submenus labeled Web and Docs, each with a search by project ID and a separate search by site ID. Type into Web's project search. On the next poll the labels become Web (2) and Docs (2), and the two projects exchange sites. The project search still has the same arguments, but each new submenu now claims a field from both old submenus. The ownership pass rejects both matches, and both label fallbacks miss because the new labels also form the new origin rows. The poll replaces the open submenu and loses the query for the unchanged project action.
- evidence: read
- severity: medium
- fix:
- size: design
- cause: submenu reuse requires all uniquely matched descendant actions to agree on a single owner
- confidence: sure

## The subtitle path assumes support that Sonoma does not provide
- where: internal/backend/swiftappkit/runtime/menu/Menu.swift:81 (Draw.look)
- scenario: The documented styled menu rows can combine `subtitle: "{{it.note}}"` with a custom font size, weight, or badge. Draw.look assigns both an attributed title and a native subtitle, but AppKit suppresses the subtitle on macOS 14 when an attributed title is present. On 14.0–14.3 the same code also enters the subtitle setter branch on every ordinary row, even with no subtitle, although the SDK marks the setter as introduced in 14.4.
- evidence: read
- severity: medium
- fix: docs/schema.md
- size: function
- cause: native subtitle availability and attributed-title support are treated as one macOS 14.0 capability
- confidence: sure

## Field refresh can leave a stale placeholder in the next poll's matching key
- where: internal/backend/swiftappkit/runtime/menu/Field.swift:55 (FieldItem.update)
- scenario: A repeated field has the placeholder Café with a precomposed é. While a query is typed, the source changes its spelling to an e plus combining acute, and leaves the action alone. Reuse keeps the field by its action, but update stores the new origin while leaving the old title and placeholder because Swift considers the spellings equal. On the following poll a second, precomposed Café appears with the same action. Reuse.pairFields reads the old title by its bytes and attaches the query to the newly arrived field, leaving the existing decomposed row empty.
- evidence: read
- severity: low
- fix:
- size: line
- cause: placeholder refresh and reuse use different equality rules
- confidence: sure

## Files read
internal/backend/swiftappkit/runtime/menu/Badge.swift
internal/backend/swiftappkit/runtime/menu/Field.swift
internal/backend/swiftappkit/runtime/menu/Look.swift
internal/backend/swiftappkit/runtime/menu/Menu.swift
<!-- done: 4 findings, files read: 4 -->
