## A repeated field can keep a query for a different action
- where: internal/backend/swiftappkit/runtime/menu/Menu.swift:294 (Reuse.action)
- scenario: An each field runs [search, "{{query == 'query' ? 'all' : it.id}}", "{{query}}"]. The user types "budget" for row A. The next poll replaces A with B. Both actions look like [search, all, query] during matching, so the field keeps "budget" and Enter searches B. For the actual text, no remaining row runs A's action, so the replacement field should start empty.
- evidence: read
- severity: medium
- fix: internal/backend/swiftappkit/runtime/menu/Field.swift
- size: function
- cause: action identity sampled with a fixed query
- confidence: sure

## A repeated submenu loses search text when its new title belonged to another job
- where: internal/backend/swiftappkit/runtime/menu/Menu.swift:343 (Reuse.pairSubmenus)
- scenario: An each submenu shows "Rank 1" for job A and "Rank 2" for job B, with a field in each running [logs, "{{it.id}}", "{{query}}"]. The user types in A's submenu. The next poll swaps the ranks. The submenus are paired by rank, then both fields are cleared because their actions differ inside each pair. A's action still uniquely identifies its submenu and should keep the query.
- evidence: read
- severity: medium
- fix:
- size: function
- cause: title matching takes precedence over a unique field action
- confidence: sure

## Canonically equivalent spellings can match commands with different arguments
- where: internal/backend/swiftappkit/runtime/menu/Menu.swift:327 (Reuse.pairFields)
- scenario: A JSON watch supplies remote object keys to an each field that runs [search-object, "{{it.key}}", "{{query}}"]. The next poll replaces a key containing precomposed "é" with a key containing "e" plus a combining accent. The keys can name different remote objects and reach the command as different bytes, but Swift String equality makes the action keys equal, so Enter can send the old query to the new object. The field should clear when the key changes.
- evidence: read
- severity: low
- fix:
- size: design
- cause: canonical String equality on action arguments
- confidence: sure

## A later poll can close a nested submenu because it remembers an outdated parent label
- where: internal/backend/swiftappkit/runtime/menu/Menu.swift:183 (Draw.refresh)
- scenario: An each job submenu titled "Build (1)" contains a stable job-specific search field and a nested "Artifacts (1)" submenu containing ordinary actions. One poll changes the job title to "Build (2)". The parent survives by its field action and the nested submenu survives by its unchanged title, but its origin still records "Build (1)". The next poll changes only the nested title to "Artifacts (2)". Its new origin records "Build (2)", so the fallback that should preserve a renamed nested submenu under the same row fails. The open artifacts submenu closes.
- evidence: read
- severity: medium
- fix:
- size: function
- cause: reused submenu retains its original ancestor labels
- confidence: sure

## A shared search field prevents a unique field from identifying its renamed submenu
- where: internal/backend/swiftappkit/runtime/menu/Menu.swift:406 (Reuse.sole)
- scenario: Each job submenu contains a job-specific log search and an app-wide help search with identical arguments in every job. A poll changes both job titles as their counts change. Each log search still uniquely identifies its job, but the shared help search has multiple owners and causes sole to reject the whole submenu. The open submenu is replaced and its typed log query is lost.
- evidence: read
- severity: medium
- fix:
- size: function
- cause: ambiguous shared fields veto unique matching evidence
- confidence: sure

## Files read

internal/backend/swiftappkit/runtime/menu/Badge.swift
internal/backend/swiftappkit/runtime/menu/Field.swift
internal/backend/swiftappkit/runtime/menu/Look.swift
internal/backend/swiftappkit/runtime/menu/Menu.swift

<!-- done: 5 findings, files read: 4 -->
