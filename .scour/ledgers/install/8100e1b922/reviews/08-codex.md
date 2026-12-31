## Publishing can displace another app during concurrent installs
- where: internal/install/bundle.go:174 (publish)
- scenario: Install two projects with the same app.name and different IDs while the first project's app is already installed. The first publisher moves its old bundle aside. The second publisher sees the vacant destination and puts its bundle there. The first publisher cannot rename its staged bundle over the second app's nonempty directory or restore its backup, so it deletes its old bundle and leaves its existing LaunchAgent pointing at the second app's executable. The first installed app should keep its destination and the conflicting install should fail.
- evidence: read
- severity: medium
- size: design
- cause: destination is vacant between moving the old bundle and publishing the new bundle
- confidence: sure

## Publishing can delete ordinary files or folders named like the app
- where: internal/install/owner.go:17 (owner)
- scenario: A user keeps a backup folder called Work.app in ~/Applications, with no Contents/Info.plist, then installs a widget named Work. The ownership check accepts the folder, publish moves it aside and recursively deletes it. Uninstall also accepts such a folder at its fallback path, even before the widget has ever been installed. A destination holding unrelated data should be left in place.
- evidence: read
- severity: medium
- fix: internal/install/bundle.go, cmd/perch/main.go
- size: function
- cause: missing Info.plist is treated like an absent destination
- confidence: sure

## Staging refuses a replaceable plist owned by another account
- where: internal/install/agent.go:51 (StageAgent)
- scenario: A user updating a LaunchAgent has a root-owned, unlocked plist from previous setup in their own writable ~/Library/LaunchAgents. Replacing the directory entry is allowed, but the same-mode chmod requires ownership of the file and fails with EPERM. The installer should be able to replace the plist.
- evidence: read
- severity: low
- size: function
- cause: chmod is used as a proxy for rename permission
- confidence: sure

## IDs that differ only in case can overwrite each other's LaunchAgent plist
- where: internal/install/agent.go:36 (StageAgent)
- scenario: On a default case-insensitive macOS volume, install Alpha with id dev.example.Alpha, then Beta with id dev.example.alpha and a different app.name. Both IDs pass validation. The plist paths address the same file, and staging accepts the existing regular file without checking Label. Publishing Beta overwrites Alpha's login entry even though their app bundles do not conflict. The second install should refuse the collision and preserve Alpha's plist.
- evidence: read
- severity: medium
- fix: cmd/perch/main.go
- size: function
- cause: the plist filename is treated as proof of label identity
- confidence: sure

## Plist rendering changes carriage returns in executable and working-directory paths
- where: internal/install/plist.go:135 (escape)
- scenario: A quoted YAML app.name contains a carriage return, or the project directory contains one. The name validator allows it and the file system preserves it. The plist writer puts a literal carriage return into CFBundleExecutable, ProgramArguments or WorkingDirectory, where XML end-of-line normalization turns it into a line feed. The parsed path can then name a missing file or directory. Rendering should preserve the original path with an XML character reference.
- evidence: read
- severity: low
- size: line
- cause: XML escaping omits carriage returns
- confidence: sure

## Uninstall can report completion while launchd still holds the old label
- where: internal/install/launchctl.go:71 (Unload)
- scenario: Uninstall a running widget when bootout returns before launchd releases the label, the same sequence Reload explicitly handles. Unload reports success immediately, so the CLI removes the app and plist and announces completion while launchd can still report the agent as loaded. Unload should wait for confirmed release before the caller removes the files and reports success.
- evidence: read
- severity: low
- size: function
- cause: successful bootout is treated as confirmed disappearance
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
