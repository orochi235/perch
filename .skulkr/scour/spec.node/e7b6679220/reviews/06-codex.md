## Merged blank status badges bypass the explicit-value check
- where: internal/spec/node/value.go:11 (ValueAt)
- scenario: A status rule written as `{<<: {badge: ""}, icon: tray}` passes strict decoding and builds an icon-only rule. The same rule with `badge: ""` written directly is rejected by ParseStatus. ValueAt misses the merged key, and the decoded empty string is treated as an omitted badge by the emitter.
- evidence: read
- severity: medium
- fix: internal/spec/look/status.go
- size: function
- cause: presence lookup ignores YAML merges
- confidence: sure

## YAML octal literals cannot be used for tint opacity
- where: internal/spec/node/cel.go:129 (LiteralNumber)
- scenario: With `tint: {color: teal, opacity: 0o1}`, YAML supplies the integer 1, a valid opacity. LiteralNumber fails both Go float parsing and CEL parsing and leaves the spelling for Swift lowering through LowerNumber, which rejects it as CEL syntax.
- evidence: read
- severity: low
- fix: internal/spec/look/tint.go
- size: function
- cause: YAML numeric spelling is interpreted as CEL source
- confidence: sure

## An icon whose symbol comes from a YAML merge can panic the build
- where: internal/spec/node/value.go:11 (ValueAt)
- scenario: A menu icon written as `{<<: {symbol: tray}}` is decoded by Strict into a nonempty raw.Symbol. ParseIcon then calls String with ValueAt's nil result, and String dereferences it. The equivalent direct `{symbol: tray}` builds.
- evidence: read
- severity: medium
- fix: internal/spec/look/icon.go
- size: function
- cause: presence lookup ignores YAML merges
- confidence: sure

## Strict decoding silently skips null mapping keys
- where: internal/spec/node/strict.go:109 (Strict)
- scenario: Add `null: true` to an otherwise valid menu item, for example `{text: Jobs, null: true}`. ResolveAliases keeps the key, and yaml.v3's struct decoder skips it when decoding null into its string key buffer. KnownFields never sees it, so perch emits the label without giving the required unknown-key error.
- evidence: read
- severity: low
- size: function
- cause: known-field validation runs after conversion to string keys
- confidence: sure

## HTTP URL validation accepts ports outside the transport's range
- where: internal/spec/node/url.go:10 (CheckHTTPURL)
- scenario: A watch with `http: http://localhost:65536/` builds because Go's URL parser checks the port's digits but leaves its range unchecked, and CheckHTTPURL only checks the scheme and hostname. The emitted poll passes the URL to Foundation and can never connect to the specified TCP port. An out-of-range port such as one introduced by a typing error should fail the build.
- evidence: read
- severity: medium
- size: line
- cause: port range is unchecked
- confidence: sure

## An environment assignment can pass as the entire command
- where: internal/spec/node/argv.go:11 (CheckArgv)
- scenario: A user writes `run: [LANG=C]` and forgets to add the command while configuring a watch. CheckArgv accepts it, then the runtime prepends /usr/bin/env, which prints its environment and exits successfully when given an assignment without a command. The watch reports success despite having no command to poll.
- evidence: read
- severity: medium
- fix: internal/backend/swiftappkit/runtime/Runtime.swift
- size: function
- cause: the command slot is interpreted as env syntax
- confidence: sure

## Files read

internal/spec/node/alias.go
internal/spec/node/argv.go
internal/spec/node/cel.go
internal/spec/node/condition.go
internal/spec/node/document.go
internal/spec/node/hole.go
internal/spec/node/name.go
internal/spec/node/number.go
internal/spec/node/outlet.go
internal/spec/node/strict.go
internal/spec/node/string.go
internal/spec/node/url.go
internal/spec/node/value.go

<!-- done: 6 findings, files read: 13 -->
