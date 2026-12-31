## Run watch validation strips literal braces when looking for the command
- where: internal/spec/watch/validate.go:50 (Watch.Validate)
- scenario: A watch with `run: ["./poll{{mode=dev}}"]` builds because CheckArgv removes the brace pair and sees a command named `./poll`. The emitter passes the original argument as documented, so Watcher.run sees an equals sign and no leading slash, consumes the argument as an environment setting, and has no command. The build should reject the argv that the poller will actually receive.
- evidence: read
- severity: medium
- fix: internal/spec/node/argv.go
- size: function
- cause: interpolation-aware check reused for literal argv
- confidence: sure

## An HTTP watch accepts a host with two port suffixes
- where: internal/spec/watch/validate.go:55 (Watch.Validate)
- scenario: Copy a local health URL that already contains a port and append a second one, yielding `http://localhost:8080:8081/health`. Go's URL parser presents `localhost:8080` as the hostname and `8081` as the port. The validator checks only that the hostname is nonempty and the final port is in range, so the build emits an HTTP watch that cannot reach the intended localhost endpoint. The build should reject the malformed authority.
- evidence: read
- severity: medium
- fix: internal/spec/node/url.go
- size: function
- cause: hostname syntax unchecked after splitting the port
- confidence: sure

## A shape scalar tagged as null is accepted as a declared type
- where: internal/spec/watch/shape.go:66 (parseType)
- scenario: With `json: true`, write `shape: {count: !!null int}`. The scalar is explicitly tagged as YAML null, but parseType looks up its raw text `int` and creates an integer field. CEL then typechecks `w.data.count` and the emitter generates an Int property. The build should reject the null field declaration.
- evidence: read
- severity: low
- fix:
- size: line
- cause: scalar tag ignored
- confidence: sure

## Files read

internal/spec/watch/shape.go
internal/spec/watch/validate.go
internal/spec/watch/watch.go

<!-- done: 3 findings, files read: 3 -->
