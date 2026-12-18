## A second YAML document is silently ignored
- where: internal/spec/spec.go:97 (ParseWith)
- scenario: Append a second YAML document beginning with `---` and containing a `menu:` block to a valid app document. The single-document unmarshal reads only the first, and perch emits an app without those menu items. The build should reject the extra document because a menubar file describes one app.
- evidence: read
- severity: medium
- fix: same file
- size: function
- cause: no check for another YAML document
- confidence: sure

## Missing status artwork is reported against the expanded rule index
- where: internal/spec/icons.go:19 (Icons)
- scenario: Put a service use in the file, leave its status outlet implicit, and name a missing asset in the file's first status rule. PlaceStatus prepends the service rule. Project.checkIcons then reports the missing file at `status[1].icon`, although the author wrote it at `status[0].icon` and there may be no second rule. The enumerator should use the source path already stored on the rule, as menuIcons does for items.
- evidence: read
- severity: low
- fix: same file
- size: line
- cause: reconstructed path after template placement
- confidence: sure

## An explicit empty window size silently selects the default
- where: internal/spec/window.go:69 (parseWindow)
- scenario: Write `window: {url: "http://localhost:4747/", size: []}` while editing the dimensions. The build emits a 1024×768 window because zero decoded elements take the same path as an omitted key. An explicit size must supply exactly two positive integers.
- evidence: read
- severity: low
- fix: same file
- size: function
- cause: presence inferred from sequence length
- confidence: sure

## Fractional window dimensions are silently truncated
- where: internal/spec/window.go:40 (parseWindow)
- scenario: Write `size: [1280.5, 860]`. YAML decodes the float into an int by truncating it, and the positive-dimension check accepts the resulting 1280×860. The declared size takes two integers, so this should be a build error.
- evidence: read
- severity: low
- fix: same file
- size: function
- cause: YAML numeric coercion before validation
- confidence: sure

## Zoom bounds can make Actual Size display a scaled page
- where: internal/spec/window.go:105 (Window.validate)
- scenario: Set `zoom: {min: 1.25, max: 2.0, step: 0.1}` for a dashboard. The window starts at 1.0 outside the configured bounds, then View → Actual Size sets 1.25 because the runtime clamps the requested 1.0 to the minimum. Bounds should contain 1.0 so the startup zoom and Actual Size both obey the configured range.
- evidence: read
- severity: medium
- fix: same file
- size: line
- cause: zoom interval need not contain its reset value
- confidence: sure

## An unsupported window URL scheme builds a window that cannot load
- where: internal/spec/window.go:86 (Window.validate)
- scenario: Set `window.url: htp://localhost:4747/` by mistyping the documented dashboard URL. Go accepts its scheme and host, the backend emits the URL verbatim, and the default WKWebView sends it down the navigation-failure path. The builder should reject a scheme the generated WebView cannot load.
- evidence: read
- severity: medium
- fix: same file
- size: function
- cause: URL syntax checked without checking loadable schemes
- confidence: sure

## A run action accepts an empty executable name
- where: internal/spec/validate.go:121 (validateAction)
- scenario: Write `run: ["", "--refresh"]` in a menu item or quit button while filling in its command. The list passes the length check, Swift forwards the empty name to `/usr/bin/env`, and every activation fails. A literal empty command name should be rejected at build time. Empty arguments after the executable can still be valid.
- evidence: read
- severity: low
- fix: same file
- size: line
- cause: checks argument count without checking the executable
- confidence: sure

## A POST action accepts a literal target that cannot make an HTTP request
- where: internal/spec/validate.go:125 (validateAction)
- scenario: Write `post: {url: "localhost:4747/refresh", body: {}}` and forget the scheme. The nonempty string passes validation, but Foundation interprets `localhost` as the scheme and URLSession fails the request when the item is clicked. Build should reject the invalid static URL while still allowing CEL holes in a target that depends on poll data.
- evidence: read
- severity: medium
- fix: same file
- size: function
- cause: only URL presence is validated
- confidence: sure

## An explicit empty quit condition becomes an unconditional prompt
- where: internal/spec/validate.go:208 (validateQuit)
- scenario: Leave `when: ""` on the only quit rule after clearing its expression during an edit. The rule passes because it is last, and the Swift emitter asks its question on every user-initiated quit. The empty expression should fail the build. Omitting the key is how the schema declares an unconditional rule.
- evidence: read
- severity: low
- fix: internal/spec/menu/quit.go
- size: function
- cause: empty expression and omitted guard share a representation
- confidence: sure

## An explicit empty status condition becomes a catch-all
- where: internal/spec/validate.go:84 (validate)
- scenario: Leave `when: ""` on the last status rule with `dim: true`. Validation treats the rule as bare, and the Swift status chain dims the item for every poll that reaches it. An explicit empty CEL condition should fail the build.
- evidence: read
- severity: low
- fix: internal/spec/look/status.go
- size: function
- cause: empty expression and omitted guard share a representation
- confidence: sure

## Outlet expansion can discard a submenu before its expressions are checked
- where: internal/spec/spec.go:173 (ParseWith)
- scenario: Give a submenu `when: workre.ok` with a misspelled watch name and use a bare `outlet` as its only child. With no template filling the default outlet, PlaceMenu discards the submenu, and the backend never lowers its condition. Adding a template later exposes the error. The build should catch the invalid condition as soon as it is written.
- evidence: read
- severity: low
- fix: internal/spec/template/outlets.go, internal/backend/swiftappkit/render/menu.go
- size: design
- cause: menu nodes are pruned before semantic validation
- confidence: sure

## Files read

internal/spec/icons.go
internal/spec/spec.go
internal/spec/types.go
internal/spec/validate.go
internal/spec/window.go

<!-- done: 11 findings, files read: 5 -->
