## Concurrent builds can fail while publishing generated Swift
- where: internal/project/project.go:172 (WriteGenerated)
- scenario: Start two `perch build` commands in the same checkout with an existing generated tree. The first moves Generated to its private backup. The second sees no Generated and publishes its staged files. The first now fails to publish over the second's nonempty directory, then fails to restore its backup for the same reason. It reports a failed build and strands a hidden staging tree. Publishing should serialize or atomically replace the tree so overlapping builds can complete without stranding backups.
- evidence: read
- severity: medium
- size: function
- cause: unsynchronized two-rename publication and rollback
- confidence: sure

## An in-project menubar symlink can delete a separate Generated directory
- where: internal/project/project.go:142 (WriteGenerated)
- scenario: The checkout already has a top-level Generated/ directory from another tool. The user symlinks menubar to the checkout root to reuse its Sources and Icons layout. The containment check accepts the resolved root, so build moves the other tool's Generated/ to last and deletes it when staging is cleaned up. The documented output boundary is menubar/Generated/, so the build should refuse the alias before replacing that separate directory.
- evidence: read
- severity: medium
- size: function
- cause: containment check accepts aliases to unrelated in-project paths
- confidence: sure

## A relative project path beginning with a dash becomes a Swift compiler option
- where: internal/project/project.go:204 (SwiftSources)
- scenario: Run `perch run -C ./-demo` for a valid project in a directory named -demo. The layout helpers clean away the ./ prefix and SwiftSources returns paths like -demo/menubar/Generated/main.swift. SwiftC passes those paths as bare arguments, so swiftc interprets them as options and rejects the build. The project compiles with an absolute -C path to the same directory.
- evidence: read
- severity: low
- size: function
- cause: relative source paths passed without an option-safe prefix
- confidence: sure

## Build accepts unreadable artwork that bundling always copies
- where: internal/project/project.go:85 (CheckIcons)
- scenario: A repo uses an SF Symbol for app.icon and has an Icons/logo.png symlink to an artwork checkout that is missing on a new machine. Build succeeds because CheckIcons never lists the directory without a static asset reference. Run and install fail because copyIcons includes every .png and cannot read the dangling link. The build can flag the unreadable file before generating Swift, even when no static icon names it.
- evidence: read
- severity: low
- size: function
- cause: validation follows static references while bundling follows directory entries
- confidence: sure

## A shared missing icon is reported at an arbitrary occurrence
- where: internal/project/project.go:89 (CheckIcons)
- scenario: Both app.icon and a menu item's icon name logo, and logo.png has been deleted. The map iteration and immediate return can report either field on identical builds. Stable diagnostics should select the same occurrence each time so correcting successive validation errors gives reproducible output.
- evidence: read
- severity: low
- size: function
- cause: first-error validation iterates an unordered map
- confidence: sure

## Files read

internal/project/project.go

<!-- done: 5 findings, files read: 1 -->
