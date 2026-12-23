## A YAML merge can make a symbol icon panic during parsing
- where: internal/spec/node/value.go:11 (ValueAt)
- scenario: Set `app.icon: {<<: {symbol: tray}}` in an otherwise valid spec. Strict decodes the merge into raw.Symbol, but ValueAt cannot find the inherited key. parseIconName passes nil to node.String, which dereferences it. The same mismatch lets a status rule with `<<: {badge: null}` bypass the blank-badge check that would reject a directly written null. Checks of inherited values should agree with checks of directly written values.
- evidence: read
- severity: medium
- fix: internal/spec/look/icon.go, internal/spec/look/status.go
- size: function
- cause: strict struct decoding honors merges while raw key lookup skips them
- confidence: sure

## An outlet inherited through a YAML merge is rejected as unknown
- where: internal/spec/node/outlet.go:33 (OutletMark)
- scenario: Put `{<<: {outlet: controls}}` in menu with a template that supplies controls. OutletMark misses the inherited outlet, so parseItem hands it to strict decoding for normal items, which rejects the outlet key. The same effective mapping written directly places the template's items.
- evidence: read
- severity: low
- fix: internal/spec/node/value.go
- size: function
- cause: outlet detection checks raw mapping pairs before strict decoding
- confidence: likely

## An accepted numeric literal can fail when menu styling is lowered
- where: internal/spec/node/number.go:31 (Number)
- scenario: Write `size: +16` in a menu item. YAML reads a positive integer and LiteralNumber accepts 16, within the allowed range. Number returns the original spelling, so the renderer's LowerNumber gives CEL a leading plus that its grammar rejects. An equivalent tint literal such as `opacity: +0.5` works because ParseTint consumes the parsed number.
- evidence: read
- severity: medium
- fix: internal/spec/node/cel.go
- size: function
- cause: literal validation and Swift lowering consume different numeric grammars
- confidence: sure

## HTTP URL validation accepts an impossible TCP port
- where: internal/spec/node/url.go:10 (CheckHTTPURL)
- scenario: An extra digit in `http: http://localhost:47470` can produce `http: http://localhost:474700`. Go's URL parser accepts a digit-only port and hostname validation passes. The generated watcher cannot connect to that port and reports a failed poll, although the static URL is invalid and should fail the build.
- evidence: read
- severity: medium
- fix:
- size: function
- cause: URL validation checks port syntax without checking its range
- confidence: sure

## A command name containing equals is accepted as argv but interpreted by env
- where: internal/spec/node/argv.go:11 (CheckArgv)
- scenario: A watch author writes `run: [MODE=quiet, mytool]`, expecting the first element to be a command as documented. The check accepts it, but Watcher.run prepends /usr/bin/env, which consumes the first element as an environment assignment and executes mytool. A literal executable named `./tool=debug` is likewise interpreted as an assignment.
- evidence: read
- severity: medium
- fix: internal/backend/swiftappkit/runtime/Runtime.swift
- size: function
- cause: the launcher interprets command names as env operands rather than argv executable names
- confidence: sure

## Two boolean fields disagree about whether a YAML string is a boolean
- where: internal/spec/node/strict.go:115 (Strict)
- scenario: Write `status: [{dim: "on"}]` and the built app dims the icon. Strict decodes dim directly into a Go bool, triggering yaml.v3's YAML 1.1 compatibility conversion even though the quoted value is a string. A run watch with `json: "on"` goes through node.Bool and correctly fails with a type error. Both fields are documented to require true or false.
- evidence: read
- severity: low
- fix: internal/spec/look/status.go
- size: function
- cause: direct bool decoding applies legacy coercion while node.Bool requires a boolean tag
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
