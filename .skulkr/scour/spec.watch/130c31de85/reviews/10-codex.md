## Literal watch argv can pass validation with no command
- where: internal/spec/watch/validate.go:50 (Watch.Validate)
- scenario: Write `run: ['{{.Name=worker}}']` as the only argv entry. Watch validation erases the braces and their contents when classifying environment assignments, so it accepts the original nonblank string as a command. The emitter passes it literally, and Watcher.run classifies the whole entry as an assignment and fails every poll with “sets variables but names no command.” The build should reject this argv.
- evidence: read
- severity: medium
- fix: internal/spec/node/argv.go
- size: function
- cause: watch validation uses an argv checker for interpolated actions
- confidence: sure

## An HTTP watch accepts an unbracketed IPv6 URL
- where: internal/spec/watch/validate.go:55 (Watch.Validate)
- scenario: Put `http: 'http://::1:8080/health'` in a watch for a local IPv6 service. The delegated Go URL check treats the last colon as the port separator, sees a nonempty hostname and an in-range port, and accepts the spec. The emitter hands the malformed authority to Foundation unchanged, so the poll cannot reach the intended IPv6 endpoint. The build should reject it and point to `http://[::1]:8080/health`.
- evidence: read
- severity: medium
- fix: internal/spec/node/url.go
- size: function
- cause: port and host presence checks omit HTTP authority syntax
- confidence: likely

## Files read

internal/spec/watch/shape.go
internal/spec/watch/validate.go
internal/spec/watch/watch.go

<!-- done: 2 findings, files read: 3 -->
