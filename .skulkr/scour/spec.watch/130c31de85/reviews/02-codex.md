## Duplicate watch names reach Swift as duplicate properties
- where: internal/spec/watch/watch.go:76 (Parse)
- scenario: Write two `health:` entries under `watch:`, one for the old endpoint and one for the new endpoint. The watch block is decoded as a YAML node, and Parse appends both entries. Validation records the names without checking whether it already saw one. The backend keys result types by watch name and emits a result property for each entry, so the generated Swift contains duplicate properties. The build should reject the repeated name, including inside a template.
- evidence: read
- severity: medium
- fix: internal/spec/watch/watch.go
- size: function
- cause: the manual mapping walk skips duplicate-key checks
- confidence: sure

## Duplicate shape fields reach Swift as duplicate properties and coding keys
- where: internal/spec/watch/shape.go:85 (parseType)
- scenario: While updating a shape, leave both `shape: {count: int, count: string}` entries in the mapping. The shape is decoded as a YAML node, and parseType appends both fields. validateType checks each independently, and emitObjects declares two properties and two coding-key cases called count. The build should identify the duplicate shape field before emitting Swift.
- evidence: read
- severity: medium
- fix: internal/spec/watch/shape.go
- size: function
- cause: the shape mapping walk skips duplicate-key checks
- confidence: sure

## An explicitly false JSON qualifier is accepted on unsupported watch kinds
- where: internal/spec/watch/validate.go:52 (Validate)
- scenario: Set `json: false` on an exists watch, for example after converting it from a command watch. The bool field makes explicit false indistinguishable from omission. The watch builds and ignores the qualifier even though the schema explicitly rejects json on exists watches and confines it to run and http. LaunchAgent watches have the same gap.
- evidence: read
- severity: low
- fix: internal/spec/watch/watch.go, internal/spec/watch/validate.go
- size: function
- cause: validation uses the decoded boolean value as a presence check
- confidence: sure

## Empty source and qualifier values disappear during watch validation
- where: internal/spec/watch/watch.go:98 (watchFromRaw)
- scenario: `{run: [echo, ready], http: ""}` builds as a command watch despite carrying two source keys. Likewise, `{run: [echo, ready], timeout: ""}` gets the one-minute default instead of a duration diagnostic, and `{exists: /tmp/ready, plist: ""}` drops an inapplicable qualifier. These configurations can arise when a template parameter expands to an empty string. Check key presence separately from the decoded value.
- evidence: read
- severity: medium
- fix: internal/spec/watch/watch.go
- size: function
- cause: zero values stand in for omitted keys
- confidence: sure

## HTTP watches accept endpoint strings that cannot be fetched
- where: internal/spec/watch/validate.go:41 (Validate)
- scenario: Set `http: localhost:8080/health` and use `health.ok` to show whether the server is up. The build passes the string straight to Watcher.http. Foundation interprets localhost as a scheme and URLSession cannot issue the intended HTTP GET, so the watch remains false even when the server is up. The build should diagnose the missing HTTP(S) scheme and host.
- evidence: read
- severity: medium
- fix: internal/spec/watch/validate.go
- size: function
- cause: no semantic URL validation
- confidence: sure

## Run watches accept an empty executable name
- where: internal/spec/watch/validate.go:49 (Validate)
- scenario: Use `run: ["", --json]`, for example after a template's executable parameter expands to an empty string. The argv-length check succeeds and the emitted Watcher.run receives an empty executable name, so the watch fails at runtime. The build should flag the empty first element while allowing empty arguments after it.
- evidence: read
- severity: medium
- fix: internal/spec/watch/validate.go
- size: line
- cause: validation checks argv length only
- confidence: sure

## Valid watch names beginning with an underscore and digit generate invalid Swift
- where: internal/spec/watch/validate.go:43 (Validate)
- scenario: Name a top-level watch `_1`, which satisfies the documented identifier rule and passes CheckName. NameStructs sends the name through Exported, which strips the underscore and uses `1Result` as the result type. The emitted Swift cannot compile. The backend should preserve a valid identifier for this documented input.
- evidence: read
- severity: medium
- fix: internal/backend/swiftappkit/swift/shapes.go
- size: function
- cause: source-name normalization can remove the leading identifier character
- confidence: sure

## YAML scalar coercion changes invalid watch inputs into argv and paths
- where: internal/spec/watch/watch.go:57 (rawWatch)
- scenario: `run: [echo, null, ready]` silently loses the null element when yaml.v3 decodes the sequence into strings. `exists: false` is accepted and polls the path `false` because yaml.v3 decodes the boolean scalar's text into the Go string. Both should fail the documented string checks during the build.
- evidence: read
- severity: low
- fix: internal/spec/watch/watch.go
- size: function
- cause: permissive Go string decoding substitutes for YAML tag validation
- confidence: sure

## Files read

internal/spec/watch/shape.go
internal/spec/watch/validate.go
internal/spec/watch/watch.go

<!-- done: 8 findings, files read: 3 -->
