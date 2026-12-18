## Build accepts static icon paths that cannot supply artwork
- where: internal/project/project.go:84 (checkIcons)
- scenario: Set `app.icon: {asset: worker}` and leave a directory, or a zero-byte export, at `menubar/Icons/worker.png`. The existence check passes and `perch build` succeeds. Bundle copying fails on the directory, while it copies the empty file and the Swift runtime cannot load an image from it. Build should reject the unusable asset at `app.icon`.
- evidence: read
- severity: medium
- fix: internal/project/project.go
- size: function
- cause: file existence used as artwork validation
- confidence: sure

## Project paths containing brackets are interpreted as source globs
- where: internal/project/project.go:113 (SwiftSources)
- scenario: Run `perch run -C './Dashboard [dev]'` with a valid spec and generated Swift. Emission uses literal paths and succeeds, but discovery treats `[dev]` as a character class and misses the generated sources. An unmatched bracket instead yields a bad-pattern error. Both paths should work as literal project directory names. The same path construction in bundle icon discovery also loses artwork in such roots.
- evidence: read
- severity: medium
- fix: internal/project/project.go, internal/install/bundle.go
- size: function
- cause: literal directory passed as glob syntax
- confidence: sure

## Failed generation can erase the previous generated sources
- where: internal/project/project.go:95 (WriteGenerated)
- scenario: Rebuild an existing project with the destination volume nearly full. The previous generated directory is removed before any new files are written. If a write then returns ENOSPC, the command fails and leaves an incomplete set of Swift files where a complete set previously compiled. Prepare the replacement before removing the previous output.
- evidence: read
- severity: medium
- fix: internal/project/project.go
- size: function
- cause: old output removed before replacement is ready
- confidence: sure

## An unreadable Sources directory silently omits hand-written Swift
- where: internal/project/project.go:113 (SwiftSources)
- scenario: A project supplies the documented `Controller.applicationDidFinishLaunching` extension in `menubar/Sources/Alerts.swift`. If that directory becomes unreadable to the account running perch, `filepath.Glob` ignores the directory read error. The generated files still satisfy the nonempty check and can compile on their own, so the app runs without its launch hook. Source discovery should surface the read error.
- evidence: read
- severity: low
- fix: internal/project/project.go
- size: function
- cause: glob suppresses directory read failures
- confidence: sure

## Files read
internal/project/project.go

<!-- done: 4 findings, files read: 1 -->
