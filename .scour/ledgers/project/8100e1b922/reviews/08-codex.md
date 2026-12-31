## A menubar symlink can redirect replacement to an authored directory inside the checkout
- where: internal/project/project.go:142 (WriteGenerated)
- scenario: A checkout has a top-level Generated directory belonging to another tool, and menubar is a symlink to the checkout root. perch build passes the containment check, moves the top-level Generated directory aside, publishes Swift in its place, and deletes the previous directory. The documented replacement boundary is menubar/Generated, so the build should preserve the other tool's directory.
- evidence: read
- severity: medium
- fix: 
- size: function
- cause: containment check allows an aliased output parent
- confidence: sure

## Overlapping builds can strand the previous generated tree
- where: internal/project/project.go:171 (WriteGenerated)
- scenario: An editor-triggered perch build moves the existing Generated directory to its staging directory. A concurrent terminal perch build sees Generated absent and publishes its own nonempty directory first. The editor build can now neither publish nor restore, so it reports a failure and leaves its hidden .perch-build-* directory behind. Concurrent builds should publish complete trees without leaving a stranded backup.
- evidence: read
- severity: medium
- fix: 
- size: function
- cause: publication uses two unsynchronized renames
- confidence: sure

## Adding Sources/Actions.swift collides with an emitted Swift filename
- where: internal/project/project.go:204 (SwiftSources)
- scenario: An app author puts the static methods for their swift: actions in menubar/Sources/Actions.swift. SwiftSources passes that file and the backend's unconditional menubar/Generated/Actions.swift to the same swiftc invocation. Swift rejects duplicate source basenames in a module, so run and install fail even though the declared methods and their calls are valid.
- evidence: read
- severity: medium
- fix: internal/backend/swiftappkit/emit.go
- size: design
- cause: emitted and authored Swift share the compiler's basename namespace
- confidence: sure

## Files read

internal/project/project.go

<!-- done: 3 findings, files read: 1 -->
