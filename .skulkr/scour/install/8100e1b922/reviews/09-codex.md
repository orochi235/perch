## Publishing can delete the only working bundle after a failed replacement
- where: internal/install/bundle.go:196 (publish)
- scenario: Two projects publish to the same app name. One moves the working app aside, then the other moves its own staged app into place. The first publish fails and its rollback also fails. Seeing that dest exists, it deletes the backup and returns an error even if the other app has a different ID. The first app's unchanged LaunchAgent now points at the other app's bundle.
- evidence: read
- severity: medium
- fix: cmd/perch/main.go
- size: design
- cause: destination existence is treated as proof that the displaced app is obsolete
- confidence: sure

## The Dock artwork reference gives a stricter size than perch requires
- where: internal/install/icns.go:28 (BuildICNS)
- scenario: A window app ships a 256×256 logo as menubar/AppIcon.png. The schema says the source is 1024×1024, but perch accepts and upscales square artwork at other sizes. The bundle tests explicitly expect a 512×512 source to work, so users following the reference can needlessly re-export working artwork.
- evidence: read
- severity: low
- fix: docs/schema.md
- size: line
- cause: the reference presents the recommended source size as the accepted size
- confidence: sure

## Staging rejects a replaceable plist owned by another user
- where: internal/install/agent.go:51 (StageAgent)
- scenario: A previous sudo install or manual administrative repair leaves a root-owned regular plist in the user's writable LaunchAgents directory. The user can replace the directory entry when it is unlocked and has no blocking ACL, but the preliminary chmod requires file ownership and rejects the reinstall.
- evidence: read
- severity: medium
- fix:
- size: function
- cause: chmod tests permission to modify the file rather than replace its directory entry
- confidence: sure

## A temporary enable during install can make another reload fail
- where: internal/install/launchctl.go:88 (bootstrap)
- scenario: Two installs reload the same label, which is off at login. The first enables it temporarily and the second sees it as enabled. If the first restores the disabled setting before the second bootstraps, launchd refuses the second bootstrap. The project build lock is released before Reload, so this can happen even when both installs use the same project.
- evidence: read
- severity: medium
- fix: cmd/perch/main.go
- size: design
- cause: the temporary enable and restore sequence is unsynchronized for a label
- confidence: sure

## Uninstall can pick the wrong bundle from an edited LaunchAgent
- where: internal/install/agent.go:75 (AgentBundle)
- scenario: A user moves their installed widget to New.app, updates the plist with Program pointing at New.app's executable, and keeps the old argv[0] in ProgramArguments. launchd executes Program, but uninstall uses the old argument to find the app and leaves New.app installed.
- evidence: read
- severity: low
- fix:
- size: function
- cause: assumes argv[0] is the executable when Program overrides it
- confidence: sure

## A carriage return in a valid app name changes the executable path in the plists
- where: internal/install/plist.go:135 (escape)
- scenario: A quoted app.name containing an escaped carriage return passes name validation and is used verbatim for the bundle and executable paths. The XML writer inserts a literal CR, which XML normalizes to LF. Info.plist and the launchd ProgramArguments then name a different executable from the one on disk. A quoted XML-forbidden control such as U+0007 also passes validation and can produce a malformed plist.
- evidence: read
- severity: low
- fix: internal/spec/node/name.go
- size: function
- cause: XML markup escaping does not preserve or validate filename characters
- confidence: sure

## Files read

internal/install/agent.go
internal/install/bundle.go
internal/install/icns.go
internal/install/launchctl.go
internal/install/owner.go
internal/install/plist.go
internal/install/tool.go

<!-- done: 6 findings, files read: 7 -->
