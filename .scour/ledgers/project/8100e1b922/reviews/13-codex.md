## A later build leaves staging directories from interrupted builds behind
- where: internal/project/project.go:189 (WriteGenerated)
- scenario: Cancel a terminal `perch build` with Control-C after staging starts. The process can exit before the deferred cleanup, leaving a hidden `menubar/.perch-build-*` directory containing partial output or the previous output. A subsequent successful build creates and removes its own staging directory and never reclaims the abandoned one, so repeated interruptions accumulate generated files outside `Generated/`.
- evidence: read
- severity: low
- fix: cmd/perch/main.go
- size: design
- cause: staging cleanup tied to process exit through a defer
- confidence: sure

## Two builds on a volume without locking and exchange can collide during publication
- where: internal/project/project.go:233 (publishInTwo)
- scenario: On a volume where perch proceeds without an advisory lock and uses the two-rename fallback, start two builds of a project that already has generated Swift. A moves the old directory aside. B sees no destination to move, then publishes its own nonempty directory. A's publish and rollback both fail against B's directory. A reports a failed build and leaves a stranded old tree, despite both builds having complete staged output. If B is still compiling, another build can also replace the Swift files under it. The documented build queue should serialize publication and compilation or fail before modifying output when it cannot secure that guarantee.
- evidence: read
- severity: medium
- fix: cmd/perch/main.go, internal/files/lock_darwin.go
- size: design
- cause: unlocked fallback across two renames
- confidence: sure

## A FIFO named like icon artwork hangs the build
- where: internal/project/project.go:128 (checkReadable)
- scenario: A local project has `menubar/Icons/logo.png` as a named pipe, for example one left by an icon export script that streamed its output through `mkfifo`. With no writer running, even a spec using only SF Symbols hangs at `os.Open`, because the artwork listing admits every non-directory with a PNG suffix. A referenced FIFO takes the equivalent blocking path through `checkPNG`. The build should report that this entry cannot be bundled as artwork.
- evidence: read
- severity: low
- fix: internal/install/bundle.go
- size: function
- cause: artwork type unchecked before blocking open
- confidence: sure

## Case-distinct artwork can collapse to one file in the installed bundle
- where: internal/project/project.go:92 (CheckIcons)
- scenario: A repo on a case-sensitive APFS volume ships distinct `logo.png` and `Logo.png`, and its spec uses both asset names. Both are accepted and decoded independently. Installing into a case-insensitive home volume writes both resource names to the same file, so the installed bundle loses one image and can show the wrong art or fail to find the second asset. Build validation should catch a collision that the bundle cannot represent, or bundling should preserve both resources by assigning distinct names.
- evidence: read
- severity: low
- fix: internal/install/bundle.go
- size: function
- cause: source names validated independently of bundle filename collisions
- confidence: sure

## Cleanup failure reports a failed build after the new Swift has already replaced the old files
- where: internal/project/project.go:195 (WriteGenerated)
- scenario: Rebuild a project whose previous `Generated/` tree is readable but read-only, while `menubar/` is writable. For example, the previous tree was made read-only to prevent accidental edits. Publication can rename the tree from its writable parent, but deleting files inside the relocated read-only tree fails. The new Swift is already live when the deferred cleanup returns an error, so `perch run` and `perch install` stop before compiling it. The outcome should distinguish a completed publication with leftover files from a publication failure.
- evidence: read
- severity: low
- fix: cmd/perch/main.go
- size: function
- cause: cleanup error returned as publication failure
- confidence: sure

## Files read
internal/project/project.go

<!-- done: 5 findings, files read: 1 -->
