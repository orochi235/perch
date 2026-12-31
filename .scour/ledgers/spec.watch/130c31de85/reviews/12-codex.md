## Run-watch validation strips literal braces before finding the command
- where: internal/spec/watch/validate.go:50 (Watch.Validate)
- scenario: A watch with `run: ["{{prefix}}/tmp/tool=debug"]` passes build because validation removes `{{prefix}}` and sees an absolute command path. Watch argv is emitted verbatim, so Swift sees a leading environment assignment and no command. Every poll fails with “sets variables but names no command,” which the build should have diagnosed.
- evidence: read
- severity: medium
- fix: internal/spec/node/argv.go
- size: function
- cause: interpolated action validation reused for literal watch argv
- confidence: sure

## An encoded blank path bypasses the required watch value check
- where: internal/spec/watch/watch.go:159 (text)
- scenario: `watch: {ready: {exists: !!binary IA==}}` passes the blank check on the base64 text. The YAML decoder returns a single space, which passes the NUL-only path validation and is emitted as the path to test. The same path written as `exists: " "` is rejected at build time. An explicitly supplied `plist:` has the same discrepancy.
- evidence: read
- severity: low
- fix: internal/spec/node/string.go
- size: function
- cause: blank check runs on the YAML spelling before string decoding
- confidence: sure

## Files read

internal/spec/watch/shape.go
internal/spec/watch/validate.go
internal/spec/watch/watch.go

<!-- done: 2 findings, files read: 3 -->
