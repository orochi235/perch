## Default IDs collide for differently named widgets
- where: cmd/perch/init.go:45 (defaultID)
- scenario: Initialize one project named `Daily Report` and another named `daily-report`, then install both. Both starters use `dev.daily-report.menubar` while their bundles have distinct names. The second install takes over the first LaunchAgent and removes the first bundle as an earlier name of the same app. The default should preserve the distinction between these names.
- evidence: read
- severity: medium
- fix: 
- size: function
- cause: lossy name normalization without a discriminator for ASCII names
- confidence: sure

## Init can leave an empty spec that blocks retries after a crash
- where: cmd/perch/init.go:163 (writeNew)
- scenario: On a volume where exclusive rename is unsupported, kill perch after it creates the final `menubar.yaml` and before it finishes writing. The empty or incomplete file remains at the final path and the next `perch init` refuses to proceed. A retry should never find an incomplete spec published by the previous attempt.
- evidence: read
- severity: low
- fix: 
- size: function
- cause: fallback creates the destination before writing its contents
- confidence: sure

## A named pipe at the Dock artwork path reaches the image converter
- where: cmd/perch/bundle.go:72 (findAppIcon)
- scenario: A project stages artwork through a FIFO and leaves it at `menubar/AppIcon.png`, directly or through a link. With no writer, `perch run` or `perch install` can block in the image probe after compiling Swift. The path passes `Stat` and goes to `sips` without a deadline. A non-regular file should be rejected before rendering, as it is for the menu icon assets.
- evidence: read
- severity: low
- fix: 
- size: line
- cause: checks path existence but ignores the file type
- confidence: likely

## Reinstall after a rename discards the only record of an old app when its plist is unreadable
- where: cmd/perch/main.go:362 (runInstall)
- scenario: Install an app as `Dashboard`, remove read permission on its LaunchAgent plist while keeping its parent writable, change the name to `Local Dashboard`, and reinstall. The old plist cannot be opened, but both stage and publish accept a plist whose label cannot be read. The reinstall replaces that plist and skips deleting the old app. A later uninstall can only locate `Local Dashboard.app`. The rename should stop while the old location cannot be read, as uninstall already does.
- evidence: read
- severity: medium
- fix: 
- size: function
- cause: discards the old app lookup error before replacing the plist
- confidence: sure

## A signal after publishing a renamed install leaves launchd pointing at the removed executable
- where: cmd/perch/main.go:377 (runInstall)
- scenario: Reinstall a running app after changing `app.name`, then press Ctrl-C after the new bundle and plist are published and before `Reload` starts. The old bundle is removed, but launchd still holds the old job definition and its old program path. If that process crashes, launchd's restart cannot find the executable. Once publication succeeds, the reload should complete before returning the signal status.
- evidence: read
- severity: medium
- fix: 
- size: function
- cause: honors cancellation between publishing the replacement and updating launchd
- confidence: sure

## Uninstall can delete a regular file in place of the recorded app
- where: cmd/perch/main.go:471 (runUninstall)
- scenario: After installing a widget, move its bundle elsewhere and put a regular file at the old `~/Applications/<name>.app` path, leaving the LaunchAgent plist alone. Ownership probing gets ENOTDIR when it looks below the file and returns `ErrUnidentified`. Uninstall reclassifies that as its own partially deleted bundle and deletes the file. Recovery for a partially deleted bundle should preserve a regular file that could never be the remaining bundle directory.
- evidence: read
- severity: medium
- fix: 
- size: function
- cause: treats every unidentified object at the recorded path as a partial bundle
- confidence: sure

## Files read
cmd/perch/argv.go
cmd/perch/bundle.go
cmd/perch/init.go
cmd/perch/main.go

<!-- done: 6 findings, files read: 4 -->
