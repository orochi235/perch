## A poll skips a search placeholder update when only its Unicode spelling changes
- where: internal/backend/swiftappkit/runtime/menu/Field.swift:55 (FieldItem.update)
- scenario: A retained field interpolates a filename from watch output. The filename changes from NFC `café` to the decomposed spelling supplied by another filesystem. Swift's canonical string equality returns true, so the menu item's title and search placeholder keep the old bytes while the action and origin already hold the current poll's values. Menu reuse compares labels by bytes, so the stale title also gives the next repeated-field pairing the wrong previous placeholder.
- evidence: read
- severity: low
- size: line
- cause: canonical equality in a byte-exact label update
- confidence: sure

## A poll can discard the query from the active field when equivalent rows contract
- where: internal/backend/swiftappkit/runtime/menu/Menu.swift:334 (Reuse.pairFields)
- scenario: An `each:` draws two fields labeled Search, both running `[search, "{{query}}"]`. The user clicks the second and types. A poll removes one row. The remaining field still runs exactly the same action, but pairing takes the first old field, so the second is removed with its query and editor. The active field could be retained safely because the emitted action and label are identical.
- evidence: read
- severity: medium
- size: function
- cause: duplicate field matching prefers menu order over the active editor
- confidence: sure

## A field moving between submenus can erase a different field's still-valid query
- where: internal/backend/swiftappkit/runtime/menu/Menu.swift:361 (Reuse.pairSubmenus)
- scenario: Repeat project submenus with labels such as Web (1) and Docs (1) that interpolate counts. Each has a field that searches its project ID and a second field, guarded by `when:`, that searches the active deployment. While the user types in Web's project search, a poll changes both counts and moves the active deployment from Web to Docs. The new Docs has unique field matches in both old submenus, so the reciprocal `sole` check rejects old Web even for the unchanged Web project search. Both title fallbacks miss because the enclosing `each:` labels changed. The open Web submenu and its query are discarded even though its project search has an unambiguous matching action.
- evidence: read
- severity: medium
- size: design
- cause: conflicting evidence from another field vetoes the match for the active field
- confidence: sure

## Polling removes the highlighted action during keyboard navigation
- where: internal/backend/swiftappkit/runtime/menu/Menu.swift:166 (Draw.refresh)
- scenario: With a one-second watch interval, open the status menu and arrow to a fixed Reload action. A poll returning the same data constructs a replacement action item because pairing only recognizes fields and submenus. The highlighted item is removed in `arrange` with no restoration of the selection, so the user can lose the target before pressing Return even though the menu contents stayed the same.
- evidence: read
- severity: medium
- size: design
- cause: unconditional replacement of ordinary menu rows
- confidence: likely

## Files read

internal/backend/swiftappkit/runtime/menu/Badge.swift
internal/backend/swiftappkit/runtime/menu/Field.swift
internal/backend/swiftappkit/runtime/menu/Look.swift
internal/backend/swiftappkit/runtime/menu/Menu.swift

<!-- done: 4 findings, files read: 4 -->
