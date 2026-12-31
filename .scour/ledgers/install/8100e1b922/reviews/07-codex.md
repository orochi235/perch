## Concurrent installs can displace an existing bundle with a different app ID
- where: internal/install/bundle.go:174 (publish)
- scenario: Reinstall app A while installing app B from another project with the same app.name and a different app.id. If B checks and publishes while A has moved the old A bundle aside, B sees an empty destination and succeeds. A then fails to publish or restore over B's nonempty bundle and removes its backup because a destination exists. The installed A bundle is lost even though B should have been refused.
- evidence: read
- severity: medium
- size: design
- cause: destination is temporarily absent during replacement
- confidence: sure

## A replaceable LaunchAgent can fail staging because the installer cannot chmod it
- where: internal/install/agent.go:50 (StageAgent)
- scenario: A root-owned plist left by an administrator provisioning the widget sits inside the user's writable, non-sticky LaunchAgents directory. The user can replace the directory entry, but StageAgent tries to chmod the plist first. The mode change fails for a non-owner even when the mode is unchanged, so a valid reinstall is refused.
- evidence: read
- severity: low
- size: function
- cause: chmod is not a test for rename permission
- confidence: sure

## App IDs that differ only in case overwrite each other's LaunchAgent plist
- where: internal/install/agent.go:36 (StageAgent)
- scenario: Install two widgets with different app names and IDs dev.example.Worker and dev.example.worker on default case-insensitive APFS. Both IDs pass validation, but PlistPath derives the same filesystem entry. StageAgent accepts the existing regular plist without checking its Label, so the second install replaces the first widget's login configuration even though launchd addresses the two labels separately. The collision should be refused before replacing either artifact.
- evidence: read
- severity: medium
- size: function
- cause: filesystem identity is used without verifying the existing launchd label
- confidence: sure

## Installing can recursively erase a directory whose bundle identity is missing
- where: internal/install/owner.go:58 (checkOwnerAt)
- scenario: A user has a partially copied or damaged Worker.app in ~/Applications with Contents/Resources still present but no Info.plist. Installing a widget named Worker treats the existing directory as available, then publish moves it aside and deletes it recursively. The installer cannot establish that the existing directory belongs to the widget and should preserve it.
- evidence: read
- severity: medium
- fix: internal/install/bundle.go
- size: function
- cause: missing ownership metadata is treated like a missing destination
- confidence: sure

## Overlapping reloads can leave a widget stopped when it was off at login
- where: internal/install/launchctl.go:87 (bootstrap)
- scenario: Run two installs of the same widget with its label disabled at login. runInstall releases the project lock before Reload. A enables and bootstraps the label, B boots it out and reads the temporarily enabled state, then A disables the label before B bootstraps. B's bootstrap fails and the widget is stopped even though each install should start it while preserving its login setting.
- evidence: read
- severity: medium
- fix: cmd/perch/main.go
- size: design
- cause: reloads can interleave across the temporary enable and restore
- confidence: sure

## Copying icons onto a case-insensitive volume can silently substitute artwork
- where: internal/install/bundle.go:229 (copyIcons)
- scenario: A project on a case-sensitive volume supplies different Logo.png and logo.png assets and refers to both. Load validates both distinct files. Installing to ~/Applications on case-insensitive APFS writes both names to one resource entry, so at least one reference cannot display its intended artwork. The build should preserve both resources or reject the collision.
- evidence: read
- severity: low
- size: function
- cause: destination aliases are silently overwritten
- confidence: sure

## Plist rendering does not preserve all allowed app names and paths
- where: internal/install/plist.go:135 (escape)
- scenario: Set app.name to the double-quoted YAML string "Team\rStatus", or install from a directory containing a literal carriage return. The filename or working directory retains the carriage return, but the XML contains it literally, which XML line-ending normalization reads as a newline. The resulting executable or working directory path can point at a nonexistent file. Other allowed control characters such as YAML "\x01" cannot be represented in XML 1.0 and should produce a build-time error.
- evidence: read
- severity: low
- fix: internal/spec/node/name.go, cmd/perch/main.go
- size: function
- cause: escaping markup delimiters alone does not round-trip plist strings
- confidence: likely

## Files read

internal/install/agent.go
internal/install/bundle.go
internal/install/icns.go
internal/install/launchctl.go
internal/install/owner.go
internal/install/plist.go
internal/install/tool.go

<!-- done: 7 findings, files read: 7 -->
