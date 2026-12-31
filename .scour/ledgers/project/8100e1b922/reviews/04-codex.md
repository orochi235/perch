## Concurrent builds can strand the previous generated tree
- where: internal/project/project.go:171 (WriteGenerated)
- scenario: Start a build from an editor task and another from a terminal in the same checkout. If the first moves the existing Generated directory aside and the second publishes while that path is vacant, the first cannot publish over the second's nonempty directory or restore its backup. It fails and leaves the previous tree in a hidden staging directory. Publishing should serialize or replace the tree atomically.
- evidence: read
- severity: medium
- fix: 
- size: design
- cause: two-step publication without writer coordination
- confidence: sure

## Interrupting a build can leave Generated missing
- where: internal/project/project.go:171 (WriteGenerated)
- scenario: Cancel a rebuild with Ctrl-C after the old tree is moved aside but before the new tree is renamed into place. The build command has no signal handler for this phase, and process termination skips the deferred cleanup. Generated disappears and the previous Swift files are left inside the staging directory. The checkout should retain a complete generated tree across interruption.
- evidence: read
- severity: medium
- fix: 
- size: design
- cause: publication requires two separate renames
- confidence: sure

## An in-repo menubar symlink can replace a separate Generated directory
- where: internal/project/project.go:142 (WriteGenerated)
- scenario: A checkout already has a root-level Generated directory from another tool and uses a menubar symlink to the repository root to reuse its Sources directory. The containment check accepts the symlink target because it is within the repo. Building moves the other tool's Generated directory away and deletes it after publishing perch's files. The documented overwrite boundary is the dedicated menubar/Generated directory, so the build should refuse this layout.
- evidence: read
- severity: medium
- fix: 
- size: function
- cause: repository containment is broader than the generated output boundary
- confidence: sure

## A rebuild can change the Swift files under a running compile
- where: internal/project/project.go:204 (SwiftSources)
- scenario: Run perch install for a spec with a shaped watch, then remove the shape and run perch build while the install is between collecting source paths and opening them in swiftc. SwiftSources returns live Generated paths, including Shapes.swift. The second build replaces that directory and omits Shapes.swift, so the install fails with a missing input even though both specs are valid. The compile should use the generated files from its own build.
- evidence: read
- severity: medium
- fix: cmd/perch/main.go, cmd/perch/bundle.go
- size: design
- cause: compiler inputs reference a replaceable directory
- confidence: sure

## Files read

internal/project/project.go

<!-- done: 4 findings, files read: 1 -->
