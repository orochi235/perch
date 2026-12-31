## A poll can discard a query even when the same search action survives
- where: internal/backend/swiftappkit/runtime/menu/Menu.swift:330 (Reuse.pairFields)
- scenario: An `each:` emits a search field per alias, with the alias in the placeholder and the same repository ID in both rows' `run` arguments. Type into the second alias, then let a poll replace both aliases with one renamed alias for the same repository. Neither old placeholder matches, so the action-only pass keeps the first, empty field and removes the one being edited, although the remaining row still runs the same action for any query.
- evidence: read
- severity: medium
- fix:
- size: function
- cause: fallback matches equivalent actions in menu order without considering the active editor
- confidence: sure

## A field keeps the previous placeholder's byte spelling after a poll
- where: internal/backend/swiftappkit/runtime/menu/Field.swift:55 (FieldItem.update)
- scenario: A watch changes a search placeholder from precomposed `Café` to the decomposed spelling. The reused field keeps the previous title and placeholder because Swift compares them equal, even though `Reuse.pairFields` compares placeholder bytes on the next poll. If a second equivalent-action row now takes the precomposed spelling, that stale title can make the old editor follow the second row while the original row gets a new field.
- evidence: read
- severity: low
- fix:
- size: line
- cause: canonical equality in the update conflicts with byte equality in reuse
- confidence: sure

## A second search action can make a poll forget which submenu is being edited
- where: internal/backend/swiftappkit/runtime/menu/Menu.swift:361 (Reuse.pairSubmenus)
- scenario: Two project submenus are repeated by `each:`. Each title includes a changing job count and each contains a search targeting its stable project ID and another search targeting its current runner ID. Type in the project search, then let a poll update both counts and swap the runners between projects. The stable project action points to the original submenu and the runner action points to the other one, so `sole` rejects the match. Neither title fallback can match the changed labels. Refresh removes the open submenu and loses the query even though its project search is still present with exactly the same arguments.
- evidence: read
- severity: medium
- fix:
- size: function
- cause: unrelated descendant actions veto the active field's submenu match
- confidence: sure

## A repeated Swift field misses duplicate-label changes in sibling submenus
- where: internal/backend/swiftappkit/runtime/menu/Menu.swift:324 (Reuse.pairFields)
- scenario: An `each:` draws two equally titled project submenus, both with a conditional `field: Search` calling the same Swift helper. Each also has an always-present ordinary search field targeting that project's unique ID. Type in the Swift field in the first submenu, then let a poll hide the Swift field in the second. The ordinary searches identify the original submenus, and the recursive refresh sees one Swift field before and after in the first submenu. Its query survives even though another row lost the identical label path, a case the field documentation says clears the text.
- evidence: read
- severity: medium
- fix:
- size: design
- cause: Swift field label counts are scoped to each individual submenu
- confidence: sure

## Files read

internal/backend/swiftappkit/runtime/menu/Badge.swift
internal/backend/swiftappkit/runtime/menu/Field.swift
internal/backend/swiftappkit/runtime/menu/Look.swift
internal/backend/swiftappkit/runtime/menu/Menu.swift

<!-- done: 4 findings, files read: 4 -->
