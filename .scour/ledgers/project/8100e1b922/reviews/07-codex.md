## An in-repo menubar symlink can replace another project's generated sources
- where: internal/project/project.go:142 (WriteGenerated)
- scenario: In a monorepo, the root widget's menubar symlinks to widgets/worker/menubar to share layout files with a second widget. Building from the root passes checkInside because the target is under the repository root, then moves and deletes widgets/worker/menubar/Generated and publishes the root widget's Swift there. The documented boundary promises that a build replaces only its own Generated directory.
- evidence: read
- severity: medium
- size: design
- cause: containment check accepts an alias of a different output directory
- confidence: sure

## Adding a window can make an existing handwritten Window.swift fail compilation
- where: internal/project/project.go:203 (SwiftSources)
- scenario: An existing widget has menubar/Sources/Window.swift containing an unrelated helper. Adding the documented window block makes the backend emit menubar/Generated/Window.swift as well. SwiftSources passes both paths to the same swiftc invocation, which rejects duplicate source basenames even when the declarations are distinct. The documented Sources directory accepts handwritten Swift and the window block reserves no filenames there.
- evidence: read
- severity: medium
- fix: internal/backend/swiftappkit/emit.go, internal/install/bundle.go
- size: design
- cause: generated and handwritten sources share the compiler's basename namespace
- confidence: sure

## A build briefly removes the generated sources from concurrent compilers
- where: internal/project/project.go:171 (WriteGenerated)
- scenario: Start perch run with at least one handwritten Swift file, and run perch build in the same checkout after run emits but before it collects sources. If SwiftSources lists Generated between the two publishing renames, WithExt treats the absent directory as empty and compilation proceeds with just the handwritten files. If the compiler opens a previously listed source during the same gap, that open can fail. A rebuild should give the concurrent compiler a complete generation.
- evidence: read
- severity: medium
- fix: cmd/perch/main.go, cmd/perch/bundle.go
- size: design
- cause: two-step publication and unlocked enumeration and compilation
- confidence: sure

## Files read

internal/project/project.go

<!-- done: 3 findings, files read: 1 -->
