## Build accepts an icon asset that cannot be loaded as an image
- where: internal/project/project.go:84 (checkIcons)
- scenario: After an interrupted export leaves an empty menubar/Icons/logo.png, a spec with app.icon set to {asset: logo} passes perch build. The bundler copies the empty file and the runtime's NSImage loader returns nil, leaving the status item without its image. Build should reject the unusable asset. A directory named logo.png also passes this check and fails later when the bundler tries to read it.
- evidence: read
- severity: medium
- fix:
- size: function
- cause: existence check without file or image validation
- confidence: sure

## Build accepts uppercase PNG extensions that bundling skips
- where: internal/project/project.go:84 (checkIcons)
- scenario: On a case-insensitive macOS volume, an export named logo.PNG satisfies the stat for logo.png when app.icon is {asset: logo}. The bundler's *.png glob skips the uppercase extension, so build succeeds and the app has no logo. Build should reject the missing bundle resource or bundling should include it under the expected name.
- evidence: read
- severity: medium
- fix: internal/install/bundle.go
- size: function
- cause: filesystem lookup and case-sensitive bundle file selection disagree
- confidence: sure

## Run and install treat literal project-directory names as glob patterns
- where: internal/project/project.go:113 (SwiftSources)
- scenario: In a checkout named Widget [dev], perch run -C 'Widget [dev]' successfully emits Swift into that literal directory, then searches for Swift under Widget d, Widget e or Widget v and reports that there are no sources if none exist. Source discovery should read the literal project directory. The icon bundler uses the same pattern construction and would skip assets in that checkout even after source discovery was corrected.
- evidence: read
- severity: medium
- fix: internal/install/bundle.go
- size: function
- cause: unescaped directory path embedded in a glob
- confidence: sure

## A failed generated write can leave a partial tree in place of the last build
- where: internal/project/project.go:95 (WriteGenerated)
- scenario: After a successful build, a later build runs out of disk space partway through writing its Swift files. The previous Generated directory is already gone and the replacement contains only the files written so far, possibly with one truncated file. A failed build should leave the last complete output available to the consuming repo.
- evidence: read
- severity: medium
- fix:
- size: design
- cause: previous output removed before replacement is complete
- confidence: sure

## Files read

internal/project/project.go

<!-- done: 4 findings, files read: 1 -->
