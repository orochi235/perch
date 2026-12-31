## A repeated Swift search field can keep text after its own label disappears
- where: internal/backend/swiftappkit/runtime/menu/Menu.swift:324 (Reuse.pairFields)
- scenario: An `each:` project submenu is titled with the project's stable name and contains a `swift:` field whose placeholder comes from that row, for example "Search staging". Type into it and let the poll replace the placeholder with "Search production". The renderer emits the field's own placeholder separately and puts only the enclosing project's title in `Origin.rows`. The submenu stays and the field keeps the staging query under the production label, even though the schema says a repeated Swift field clears its text when its label is gone.
- evidence: read
- severity: medium
- fix:
- size: function
- cause: opaque field matching ignores the field's own placeholder
- confidence: sure

## A newline-only pill can pass validation as the only label of an action
- where: internal/backend/swiftappkit/runtime/menu/Badge.swift:37 (Badges.shown)
- scenario: Write `menu: [{badges: [{text: "\n"}], run: [echo, hello]}]`. The literal badge passes parseBadge's nonempty-string check and Item.Shows counts the badge list. Badges.shown deliberately drops the normalized empty pill, and Draw.item still creates a live row without a title, icon, subtitle or badge. The build should reject the statically blank action while retaining the documented pill normalization.
- evidence: read
- severity: low
- fix: internal/spec/look/badge.go, internal/spec/menu/menu.go
- size: function
- cause: build visibility checks use raw badge text
- confidence: sure

## A poll can discard a query while every possible submission still runs the same command
- where: internal/backend/swiftappkit/runtime/menu/Menu.swift:333 (Reuse.pairFields)
- scenario: A repeated project field runs `[search, "{{it.useDefault ? 'all' : (query == 'all' ? 'all' : it.site)}}", "{{query}}"]`. With useDefault true, type a query and let the next poll change only site. Lowering records site as a read because it appears next to query, and pairFields replaces the field because its reads changed. The site branch is unreachable for every query in both polls, so the field should retain its text.
- evidence: read
- severity: medium
- fix: internal/celswift/reads.go, internal/backend/swiftappkit/render/menu.go
- size: design
- cause: syntactic reads include inactive branches
- confidence: sure

## A canonically equivalent placeholder update can leave the matcher using the old label
- where: internal/backend/swiftappkit/runtime/menu/Field.swift:55 (FieldItem.update)
- scenario: A repeated field has the precomposed label "Café". While it holds a query, a poll changes the label to decomposed "Café" and leaves the action unchanged. Reuse keeps the field by its action, but Swift's canonical string equality skips saving the new spelling. A later poll adds a second field with the original precomposed spelling and the same action. Reuse's byte-based exact-placeholder pass gives the existing query to the newly added row instead of the decomposed row that held it.
- evidence: read
- severity: low
- fix:
- size: line
- cause: placeholder updates and matching use different string equality
- confidence: sure

## Files read

internal/backend/swiftappkit/runtime/menu/Badge.swift
internal/backend/swiftappkit/runtime/menu/Field.swift
internal/backend/swiftappkit/runtime/menu/Look.swift
internal/backend/swiftappkit/runtime/menu/Menu.swift

<!-- done: 4 findings, files read: 4 -->
