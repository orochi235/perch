## Menu shortcuts follow the active keyboard layout
- where: internal/backend/swiftappkit/render/look.go:98 (keyCombo)
- scenario: With a French AZERTY layout, configure a menu action with key: cmd+a and use the physical US A key. The generated NSMenuItem matches the character a, which is on a different key, whereas the documented shortcut naming convention and the app.hotkey implementation use the US key position.
- evidence: read
- severity: medium
- fix: internal/backend/swiftappkit/runtime/menu/Menu.swift, internal/backend/swiftappkit/runtime/menu/Look.swift
- size: design
- cause: character equivalents used for physical key names
- confidence: likely

## LaunchAgent identity is empty before the first poll
- where: internal/backend/swiftappkit/render/results.go:29 (emitResultTypes)
- scenario: Configure a LaunchAgent watch and a menu label such as "{{worker.label}} status", alongside a slow run watch. The controller starts with Results() and can open the menu before the first batch returns. It displays a blank label prefix even though the configured label is already known. The same initialization loses the plist, domain and target until polling completes.
- evidence: read
- severity: low
- size: function
- cause: configured identity populated only from poll outcomes
- confidence: sure

## Quit button labels display interpolation holes literally
- where: internal/backend/swiftappkit/render/quit.go:49 (emitQuit)
- scenario: Give a quit button text: "Stop {{svc.label}}" with agent: svc.stop under a svc.loaded rule. The button uses the menu text key and its action resolves correctly, but the emitted alert displays the braces and expression literally. A misspelled watch in the label also passes the build. The documented menu text syntax should resolve the label or diagnose the bad reference.
- evidence: read
- severity: medium
- size: function
- cause: quit button text bypasses template lowering
- confidence: sure

## A generated local can shadow a Swift action's type
- where: internal/backend/swiftappkit/render/menu.go:270 (menuGen.action)
- scenario: A consuming app declares enum menu with static func reload(), and sets swift: menu.reload on a menu item. The action passes the dotted-name parser, but renderMenu declares a local menu of type [MenuNode]. Swift resolves menu.reload against that array, and run or install fails to compile the app despite the documented claim that dotted action targets avoid generated names.
- evidence: read
- severity: low
- size: design
- cause: action references emitted in a scope with generated locals
- confidence: sure

## Files read

internal/backend/swiftappkit/render/badge.go
internal/backend/swiftappkit/render/face.go
internal/backend/swiftappkit/render/look.go
internal/backend/swiftappkit/render/menu.go
internal/backend/swiftappkit/render/quit.go
internal/backend/swiftappkit/render/render.go
internal/backend/swiftappkit/render/results.go
internal/backend/swiftappkit/render/states.go

<!-- done: 4 findings, files read: 8 -->
