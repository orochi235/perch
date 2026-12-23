## A valid icon inherited through a YAML merge is rejected
- where: internal/spec/look/icon.go:84 (parseIconName)
- scenario: Put an anchor on `app.icon: &folder {symbol: folder}` and use `icon: {<<: *folder, bg: teal}` on a menu row. Alias resolution leaves the merge key in place and strict decoding populates Symbol, but the direct-key lookup says no symbol was given. Build rejects a valid colored folder icon.
- evidence: read
- severity: medium
- fix: internal/spec/node/value.go
- size: function
- cause: presence checks ignore merged keys
- confidence: sure

## An icon can specify both an asset and a symbol through a YAML merge
- where: internal/spec/look/icon.go:86 (parseIconName)
- scenario: Anchor `app.icon: &folder {symbol: folder}` and use `icon: {<<: *folder, asset: logo}` on a menu row. Strict decoding fills both fields, but the exclusivity check sees only the explicit asset. The symbol branch returns folder and drops logo, so even a missing logo file goes unreported rather than the build rejecting the conflicting variants.
- evidence: read
- severity: medium
- fix: internal/spec/node/value.go
- size: function
- cause: exclusivity checks ignore merged keys
- confidence: sure

## A plain badge rejects a background when its condition is a literal true hole
- where: internal/spec/look/badge.go:107 (parseBadge)
- scenario: Set `badges: [{text: Ready, plain: '{{ true }}', bg: green}]`. The schema permits a condition hole alongside a background, which Swift skips when the condition holds. The parser reduces the hole to the same string as a YAML boolean true and rejects the item before lowering.
- evidence: read
- severity: medium
- size: line
- cause: boolean and expression forms lose their distinction
- confidence: sure

## A blank plain badge flag silently becomes false
- where: internal/spec/look/badge.go:130 (parsePlain)
- scenario: Leave an explicit `plain:` blank while editing a badge with `text: Ready`. YAML decoding null into a bool succeeds without setting it, so the build emits a pill. The schema requires a boolean or a condition hole when the field is written.
- evidence: read
- severity: low
- size: line
- cause: nullable YAML decoded into a bool
- confidence: sure

## A merged blank badge expression bypasses status validation
- where: internal/spec/look/status.go:68 (ParseStatus)
- scenario: Use `status: [{<<: {badge: null}, dim: true}]`. Strict decoding leaves Badge empty and the direct-key check misses the merged badge. Swift emits a dimmed face without any badge, while the equivalent rule with a direct `badge: null` fails the build as intended.
- evidence: read
- severity: low
- fix: internal/spec/node/value.go
- size: function
- cause: blank checks ignore merged keys
- confidence: sure

## An explicit null dim flag silently leaves the status item undimmed
- where: internal/spec/look/status.go:62 (ParseStatus)
- scenario: Set `status: [{dim: null}]`, for example by clearing the value after the colon. YAML leaves the bool at false. The emitted first-match rule applies with no dimming, while the schema permits only true or false for a written dim flag.
- evidence: read
- severity: low
- size: line
- cause: nullable YAML decoded into a bool
- confidence: sure

## An explicit null menu tint flag silently leaves the dropdown untinted
- where: internal/spec/look/tint.go:105 (ParseTint)
- scenario: Set `app.tint: {color: red, menu: null}`. YAML leaves Menu at false and Swift receives `menu: false`, hiding an incomplete setting instead of rejecting the written flag under the tint schema's boolean contract.
- evidence: read
- severity: low
- size: line
- cause: nullable YAML decoded into a bool
- confidence: sure

## A merged blank tint option silently takes the default
- where: internal/spec/look/tint.go:109 (ParseTint)
- scenario: Set `app.tint: {color: teal, <<: {style: ''}}`. Strict decoding sets Style to an empty string but the blank check sees only direct keys. The generated app draws a dot, while the equivalent direct style field is rejected and asks the author to omit it to get the default.
- evidence: read
- severity: low
- fix: internal/spec/node/value.go
- size: function
- cause: blank checks ignore merged keys
- confidence: sure

## A merged non-string badge symbol bypasses validation
- where: internal/spec/look/badge.go:93 (parseBadge)
- scenario: Use `badges: [{<<: {symbol: false}}]` on a labeled row. Strict decoding turns false into the string "false", so the badge passes the content check. The symbol type check misses the merged key, and AppKit drops the badge when its symbol lookup fails. A direct `symbol: false` is correctly rejected at build time.
- evidence: read
- severity: low
- fix: internal/spec/node/value.go
- size: function
- cause: symbol type check ignores merged keys
- confidence: sure

## A status badge accepts a YAML boolean as an expression string
- where: internal/spec/look/status.go:40 (rawStatusRule)
- scenario: Write `status: [{badge: false}]` when trying to turn a badge off. yaml.v3 coerces the boolean to the string "false", which CEL lowers as a boolean and Swift renders as badge text. The reference requires a string containing an expression, so the unquoted boolean should be a build error.
- evidence: read
- severity: low
- size: line
- cause: YAML scalar coercion bypasses string type validation
- confidence: sure

## Files read

internal/spec/look/badge.go
internal/spec/look/icon.go
internal/spec/look/status.go
internal/spec/look/tint.go

<!-- done: 10 findings, files read: 4 -->
