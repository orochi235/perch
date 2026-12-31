## Run-watch validation strips literal braces when identifying the command
- where: internal/spec/watch/validate.go:50 (Watch.Validate)
- scenario: A watch with `run: ['{{status=ready}}']` passes validation because CheckArgv strips the braces and their contents before looking for an equals sign. Swift receives the unchanged string and classifies it as a variable assignment, so every poll fails with “sets variables but names no command.” The watch should fail at build time because watch argv never interpolates holes.
- evidence: read
- severity: medium
- fix: internal/spec/node/argv.go
- size: function
- cause: shared argv validation assumes interpolation
- confidence: sure

## HTTP watches accept an unbracketed IPv6 address
- where: internal/spec/watch/validate.go:55 (Watch.Validate)
- scenario: A local health check written as `http: http://::1:8080/health` passes the Go validator, which sees the nonempty hostname `::1` and a valid port `8080`. The emitter passes the original string to Foundation, which requires IPv6 URL hosts to be bracketed. The poll cannot make the intended request. The build should reject the address so the author can write `http://[::1]:8080/health`.
- evidence: read
- severity: medium
- fix: internal/spec/node/url.go
- size: function
- cause: host validation stops at a nonempty hostname
- confidence: likely

## Files read

internal/spec/watch/shape.go
internal/spec/watch/validate.go
internal/spec/watch/watch.go

<!-- done: 2 findings, files read: 3 -->
