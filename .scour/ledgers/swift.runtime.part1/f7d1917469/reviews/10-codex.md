## A field preview can say an action is always refused when ordinary input works
- where: internal/backend/swiftappkit/runtime/Preview.swift:132 (encoded(_: MenuNode))
- scenario: A docs recipe uses a search field with `open: "{{query.startsWith('https://') ? query : ''}}"` to accept HTTPS links. Both built-in samples resolve to the empty string, so the preview tooltip says “opens nothing: The target is empty.” Entering `https://example.com` in the live field opens the link. The preview should describe this as input-dependent.
- evidence: read
- severity: low
- fix: internal/backend/swiftappkit/render/menu.go, internal/backend/swiftappkit/runtime/menu/Menu.swift, internal/site/figure/figure.go
- size: design
- cause: fixed sample inputs treated as proof of unconditional refusal
- confidence: sure

## Filtering all configured quit buttons creates a new way to quit without an action
- where: internal/backend/swiftappkit/runtime/Actions.swift:370 (Quit.should)
- scenario: A quit rule offers only `text: "{{svc.data.stopLabel}}"` with `agent: worker.stop`. The label is blank in the current poll, so the button is filtered. The alert then adds a default Quit button that leaves the worker running. The schema says to leave the blank button out and describes the plain Quit default for a rule with no `buttons:`. The implicit Cancel should be the only remaining choice for this rule. The existing quit probe expects the runtime fallback for an explicitly configured button that resolves to Cancel.
- evidence: read
- severity: medium
- fix: internal/backend/swiftappkit/runtime_test.go
- size: function
- cause: fallback keyed to the filtered array instead of the configured array
- confidence: sure

## A preview advertises a run action even when its command resolves to empty
- where: internal/backend/swiftappkit/runtime/Actions.swift:39 (Act.refusal)
- scenario: A menu item uses `run: ["{{tool.out}}", "--version"]` and its tool-discovery watch returns an empty string. The action typechecks, but at runtime Watcher.run cannot select a file for the empty command and alerts with exit code 127. The preview's tooltip still says the item runs its argv because the shared refusal check has no run case. It should show that the current state supplies no executable.
- evidence: read
- severity: low
- fix: internal/backend/swiftappkit/runtime/Runtime.swift, internal/site/figure/figure.go
- size: function
- cause: argv preflight unavailable to the preview
- confidence: sure

## Files read

internal/backend/swiftappkit/runtime/Actions.swift
internal/backend/swiftappkit/runtime/Preview.swift
<!-- done: 3 findings, files read: 2 -->
