## Duplicate non-identity app keys block uninstall
- where: internal/spec/spec.go:90 (ParseIdentity)
- scenario: Install an app, then accidentally paste a second interval line into its app block. Uninstall fails on the duplicate interval because YAML struct decoding checks every key in the mapping before selecting fields. It should still read the unchanged, unambiguous name and id and remove the install.
- evidence: read
- severity: medium
- fix: 
- size: function
- cause: identity parser decodes the whole app mapping
- confidence: sure

## Interpolated quit button labels can impersonate Cancel or be blank
- where: internal/spec/validate.go:242 (validateQuit)
- scenario: Give a quit button the label "{{label.out}}" and an action. When the label watch prints Cancel, the prompt shows two Cancel buttons and the author's button runs its action and quits. Empty output gives an unlabeled button that still quits. The schema prohibits both labels, but validation checks the template source and Quit.should passes the rendered text directly to NSAlert.
- evidence: read
- severity: medium
- fix: internal/backend/swiftappkit/runtime/Actions.swift
- size: function
- cause: label constraints checked before interpolation only
- confidence: sure

## POST URLs reject an interpolated port suffix after an IPv6 host
- where: internal/spec/validate.go:152 (validateAction)
- scenario: Set post.url to 'http://[::1]{{port.out}}/reload' and have the port watch print ':8080' for a custom port or an empty string for the default. Both results are valid URLs, but build rejects the template. CheckHTTPURLHoles tries a bare digit after the closing bracket, then tries the unexpanded hole. Neither represents a suffix that supplies its own colon.
- evidence: read
- severity: low
- fix: internal/spec/node/url.go
- size: function
- cause: hole probes cannot supply URL delimiters
- confidence: sure

## The global app hotkey can shadow a menu item's shortcut
- where: internal/spec/validate.go:105 (validateItems)
- scenario: Set app.hotkey to cmd+r and give a Reload action key: cmd+r. The app builds, but the Carbon registration consumes the shortcut to click the status item, so the menu's AppKit key equivalent cannot reload. The window's shortcuts are checked for this same conflict, but menu item shortcuts are only checked against other items.
- evidence: read
- severity: medium
- fix: 
- size: function
- cause: menu shortcuts are validated without comparing the global hotkey
- confidence: likely

## Files read

internal/spec/icons.go
internal/spec/spec.go
internal/spec/types.go
internal/spec/validate.go
internal/spec/window.go
<!-- done: 4 findings, files read: 5 -->
