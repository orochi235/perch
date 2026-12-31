## A directory at the LaunchAgent plist path lets install replace the working bundle before failing
- where: internal/install/agent.go:20 (StageAgent)
- scenario: A user has an installed app and a directory at its expected .plist path, such as a leftover folder from restoring the LaunchAgents directory. The regular-file check skips it and staging succeeds. runInstall then publishes the rebuilt bundle before its file-to-directory rename fails. The old bundle should survive when the agent plist cannot be replaced.
- evidence: read
- severity: medium
- fix: cmd/perch/main.go
- size: function
- cause: staging checks the parent and regular-file flags but accepts a directory destination
- confidence: sure

## Concurrent installs can overwrite another app with the same name
- where: internal/install/bundle.go:76 (BuildBundle)
- scenario: Two projects have the same app.name and different app.id values. Both start installing before either bundle exists. Both pass CheckOwner, and if their publication steps run in sequence, the second sets aside and deletes the first app's bundle. Both agent plists then refer to the same executable, even though a sequential install would refuse the collision.
- evidence: read
- severity: medium
- fix: cmd/perch/main.go
- size: design
- cause: ownership check is separated from destination replacement by compilation and signing
- confidence: sure

## A locked file in the old bundle makes a successful replacement skip the agent reload
- where: internal/install/bundle.go:145 (publish)
- scenario: An existing app contains a resource locked in Finder. Moving the enclosing app directory aside and publishing the new one can succeed, but removing the locked resource from the backup fails. BuildBundle returns an error after changing the live bundle, so runInstall discards the staged plist and skips the reload. An install should either preserve the old bundle on failure or finish publishing its matching plist and report the leftover backup.
- evidence: read
- severity: medium
- fix: cmd/perch/main.go
- size: design
- cause: backup cleanup error is treated as a failed publication after the new bundle is live
- confidence: likely

## An installed widget loses the working directory its relative commands need
- where: internal/install/plist.go:74 (agentTmpl)
- scenario: From the project root, run a widget with a watch such as run: [./bin/health]. In the foreground the child's inherited directory makes the script reachable. The installed plist omits WorkingDirectory, so launchd starts the widget in / and the same script lookup fails. InstallPATH only affects bare executable names, and the Swift watcher passes ./bin/health directly through env.
- evidence: read
- severity: medium
- fix: cmd/perch/main.go
- size: function
- cause: install preserves command search paths but drops the working directory
- confidence: sure

## Permitted app names can produce plist strings that no longer name the executable
- where: internal/install/plist.go:140 (escape)
- scenario: A YAML double-quoted app.name containing an escaped carriage return passes CheckAppName and becomes a filename with a literal carriage return. Both plist renderers emit the carriage return literally, which XML line-ending normalization changes to a line feed. The launch agent then points at a different executable. XML-forbidden characters such as an escaped form feed also pass the name check and produce malformed plists instead of a build-time validation error.
- evidence: read
- severity: low
- fix: internal/spec/node/name.go
- size: function
- cause: XML escaping handles markup delimiters but ignores line normalization and forbidden characters
- confidence: sure

## Reload discards the reason launchd refused to stop the old job
- where: internal/install/launchctl.go:44 (Reload)
- scenario: Reinstall while the agent is loaded and launchctl refuses bootout, for example because it cannot stop the job in that session. Bootout already returns launchctl's diagnostic, but Reload discards it. When Loaded keeps returning true, the caller gets only the generic polling failure, with no explanation of the failed stop.
- evidence: read
- severity: low
- size: line
- cause: bootout error is ignored even when the job remains loaded
- confidence: sure

## Non-square Dock artwork is silently stretched into each icon size
- where: internal/install/icns.go:35 (BuildICNS)
- scenario: Save a 1024×768 PNG as menubar/AppIcon.png, a common export when artwork was cropped. The schema specifies a square 1024×1024 PNG, but install supplies both target dimensions to sips without checking the source. It publishes distorted renditions rather than reporting the invalid artwork.
- evidence: read
- severity: low
- size: function
- cause: conversion forces target geometry without validating source geometry
- confidence: likely

## Files read

internal/install/agent.go
internal/install/bundle.go
internal/install/icns.go
internal/install/launchctl.go
internal/install/owner.go
internal/install/plist.go

<!-- done: 7 findings, files read: 6 -->
