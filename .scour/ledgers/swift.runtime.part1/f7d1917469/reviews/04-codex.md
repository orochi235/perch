## POST actions reject ordinary redirects after a successful 303
- where: internal/backend/swiftappkit/runtime/Actions.swift:96 (PostRedirects.urlSession)
- scenario: A form endpoint accepts a POST and returns 303 to a receipt URL. The receipt's GET returns 302 to its canonical URL, which would return 200. The delegate rejects the second redirect because the proposed request is GET, even though no POST is being dropped at that hop. The action reports failure and a quit button using it cancels the quit. The delegate should check the method before and after each redirect.
- evidence: read
- severity: medium
- fix:
- size: line
- cause: redirect policy checks only the destination method
- confidence: sure

## POST actions buffer the entire response even though they discard it
- where: internal/backend/swiftappkit/runtime/Actions.swift:124 (Act.post)
- scenario: A menu item POSTs to an export endpoint whose response is a large archive. The completion-handler data task accumulates the archive in memory until the transfer finishes. The app only needs the status and transfer error, but it may exhaust memory before reaching either the completion callback or the re-poll.
- evidence: read
- severity: medium
- fix:
- size: design
- cause: completion-handler data task buffers unused response bytes
- confidence: sure

## Interpolated quit buttons can impersonate Cancel
- where: internal/backend/swiftappkit/runtime/Actions.swift:317 (Quit.should)
- scenario: A quit button takes its label from a run watch and runs a command. When the watch returns Cancel, the prompt shows two Cancel buttons. Clicking the configured one runs the command and quits. An empty watch output can likewise produce a blank button. Validation only checks the YAML text before interpolation, so the runtime needs to enforce the label rule on the text it presents.
- evidence: read
- severity: medium
- fix:
- size: function
- cause: rendered button labels bypass quit label validation
- confidence: sure

## Preview says a POST will send a body that the runtime refuses
- where: internal/backend/swiftappkit/runtime/Preview.swift:95 (encoded(_:), MenuAction)
- scenario: A docs sample sets a watch value to name, and a POST body has both a literal name key and a key interpolated from the watch. The preview drops the key groups and the docs tooltip says the action posts the rendered body with both name keys. The app instead alerts about the duplicate and sends nothing. The preview should describe that same outcome.
- evidence: read
- severity: low
- fix: internal/backend/swiftappkit/runtime/Actions.swift, internal/preview/preview.go, internal/site/figure/figure.go
- size: design
- cause: preview discards key groups before describing POST behavior
- confidence: sure

## Files read

internal/backend/swiftappkit/runtime/Actions.swift
internal/backend/swiftappkit/runtime/Preview.swift
<!-- done: 4 findings, files read: 2 -->
