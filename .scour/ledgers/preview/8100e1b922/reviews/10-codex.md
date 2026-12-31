## HTTP previews cannot represent a poll that receives 200 headers and then fails
- where: internal/preview/preview.go:354 (sampleKeys)
- scenario: A JSON endpoint sends HTTP 200 and then drops the connection before the response body is complete. The live watcher can retain status 200 with ok false because its completion handler also checks the transport error. A state fence cannot express that pair. A sample with status 200 draws the success branch, and a sample with status 0 changes what any expression reading the status sees.
- evidence: read
- severity: medium
- fix: internal/backend/swiftappkit/runtime/Preview.swift
- size: design
- cause: HTTP sample success is inferred solely from status
- confidence: sure

## A cached preview survives a change to the selected Swift toolchain or deployment target
- where: internal/preview/preview.go:391 (Renderer.Render)
- scenario: Build the docs, switch Xcode with DEVELOPER_DIR or change MACOSX_DEPLOYMENT_TARGET, and build the same pages again. The cached binary still runs, so the build never asks the newly selected compiler and SDK to compile the source. That can hide a compile error under the new configuration or render with behavior linked against the old SDK.
- evidence: read
- severity: medium
- fix:
- size: design
- cause: cache identity includes Swift source only
- confidence: sure

## Run preview samples can describe an exit status the command watcher never emits
- where: internal/preview/preview.go:289 (parseSample)
- scenario: A recipe author writes code: 256 for a run watch and predicates a menu item on that number. The preview shows the item, but the live watcher reports only an eight-bit exit status, a signal number or -1. The preview should reject the impossible sample rather than illustrate an unreachable production state.
- evidence: read
- severity: low
- fix:
- size: line
- cause: run outcome code has no range check
- confidence: sure

## A preview describes a POST that the app refuses to send when body keys collide
- where: internal/preview/preview.go:66 (Post)
- scenario: An each row supplies the name "name" to a POST body with keys "name" and "{{it.name}}". The live action detects the repeated key, raises an alert, and sends nothing. The Swift preview driver discards the resolved key lists and the Go Post frame has no representation for this failure, so the site's action description says it posts the duplicate-key body.
- evidence: read
- severity: medium
- fix: internal/backend/swiftappkit/runtime/Preview.swift, internal/backend/swiftappkit/runtime/Actions.swift, internal/site/figure/figure.go
- size: design
- cause: POST preview omits the resolved body-key validation result
- confidence: sure

## Concurrent preview pruning can evict an entry another render just used
- where: internal/preview/preview.go:549 (Renderer.prune)
- scenario: During a docs build with concurrent preview jobs, one prune reads an expired binary's modification time. A second job touches and uses the binary for its page before the first job unlinks it using the old timestamp. The newly used entry disappears and a subsequent build needlessly recompiles it.
- evidence: read
- severity: low
- fix:
- size: design
- cause: age check and unlink race with cache touches
- confidence: sure

## Files read

internal/preview/preview.go
internal/preview/yaml.go

<!-- done: 5 findings, files read: 2 -->
