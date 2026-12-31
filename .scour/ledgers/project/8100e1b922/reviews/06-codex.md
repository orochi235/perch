## An in-repository menubar symlink lets build delete files outside menubar/Generated
- where: internal/project/project.go:142 (WriteGenerated)
- scenario: A repo links menubar to "." and already has a root Generated directory used by another generator. The containment check accepts the repo root, then the two renames and deferred cleanup replace and delete the other generator's files. Build should preserve the documented output boundary, including when a link stays inside the repository.
- evidence: read
- severity: medium
- fix: internal/project/project_test.go
- size: function
- cause: repository containment is weaker than output directory ownership
- confidence: sure

## Simultaneous builds can fail after another build occupies the rename gap
- where: internal/project/project.go:171 (WriteGenerated)
- scenario: An editor build renames the previous Generated directory aside, then a terminal run sees Generated absent and publishes its own nonempty directory. The editor's publish and rollback both fail because the terminal's directory is nonempty, leaving the previous build behind in a hidden temporary directory. Both operations should be serialized or use a replacement protocol that does not leave this gap.
- evidence: read
- severity: medium
- fix: internal/project/project_test.go
- size: design
- cause: unsynchronized two-rename publication
- confidence: sure

## Files read

internal/project/project.go

<!-- done: 2 findings, files read: 1 -->
