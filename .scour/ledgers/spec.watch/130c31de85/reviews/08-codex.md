## Run watch validation strips literal braces before identifying the command
- where: internal/spec/watch/validate.go:50 (Watch.Validate)
- scenario: A run watch with `run: ['FILTER={{name=value}}']` passes build validation as if its command were named `FILTER={{name=value}}`. The generated Swift passes the string unchanged, and Watcher.run consumes it as an environment assignment and finds no command. The build should reject the missing command. Similarly, `run: ['{{name=value}}', '']` bypasses the check for an empty command.
- evidence: read
- severity: medium
- fix: internal/spec/node/argv.go
- size: function
- cause: watch argv uses the interpolation-aware command check for actions
- confidence: sure

## HTTP watch accepts an unbracketed host with two ports
- where: internal/spec/watch/validate.go:55 (Watch.Validate)
- scenario: A user appends a port to a local service URL that already has one and writes `http://localhost:8080:9090/health`. Go's URL parser takes the last colon as the port separator, so the build sees a nonempty hostname and a valid port of 9090. The emitted Watcher.http receives the malformed URL verbatim and cannot poll the service. The build should reject the malformed authority.
- evidence: read
- severity: low
- fix: internal/spec/node/url.go
- size: function
- cause: port validation checks only the last colon suffix
- confidence: likely

## Files read

internal/spec/watch/shape.go
internal/spec/watch/validate.go
internal/spec/watch/watch.go

<!-- done: 2 findings, files read: 3 -->
