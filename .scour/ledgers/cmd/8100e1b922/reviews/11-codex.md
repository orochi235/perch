## Reinstalling under a new app.name strands the previous bundle
- where: cmd/perch/main.go:329 (runInstall)
- scenario: Install an app as Old.app, change app.name to New with the same app.id, and install again. The second install publishes New.app and replaces the plist that recorded Old.app. Uninstall then finds and removes only New.app, leaving Old.app in ~/Applications.
- evidence: read
- severity: medium
- fix:
- size: function
- cause: previous bundle path discarded when replacing the plist
- confidence: sure

## Overlapping installs can race while reloading the same LaunchAgent
- where: cmd/perch/main.go:322 (runInstall)
- scenario: Start a second install of the same project while the first install is compiling. Once the first releases the project lock, the second can reach its own Reload while the first is waiting for launchd to release the label. Both can then try to bootstrap the same label, causing an install to fail, or both can change the enabled state during the other's reload. The install operations should take turns through the LaunchAgent update.
- evidence: read
- severity: medium
- fix:
- size: line
- cause: project lock released before updating the LaunchAgent
- confidence: sure

## Uninstall can delete an unrelated directory at the expected bundle path
- where: cmd/perch/main.go:391 (runUninstall)
- scenario: With no installed agent, set app.name to Dashboard and run uninstall while ~/Applications/Dashboard.app is an ordinary directory containing files and no Contents/Info.plist. CheckOwner accepts the missing plist and RemoveAll deletes the directory. Uninstall should require positive ownership before recursively deleting an existing path.
- evidence: read
- severity: high
- fix:
- size: function
- cause: absence of an ownership record treated as permission to remove
- confidence: sure

## Uninstall discards the recorded path when ownership cannot be read
- where: cmd/perch/main.go:402 (runUninstall)
- scenario: Install Old.app, change app.name to New, and run uninstall while Old.app's Info.plist is temporarily unreadable. CheckOwner returns an error, but uninstall removes the LaunchAgent plist and reports success. After restoring access, a retry uses New.app and can no longer find Old.app. A retryable failure to inspect the recorded bundle should preserve the plist and fail the command.
- evidence: read
- severity: medium
- fix: internal/install/owner.go
- size: function
- cause: owner mismatch and ownership read failure share the same success path
- confidence: sure

## Uninstall can remove the bundle and plist while an install is loading them
- where: cmd/perch/main.go:377 (runUninstall)
- scenario: Run uninstall while an install of the same project has published its bundle and plist but has yet to bootstrap. Uninstall can unload or observe the label absent, then delete both paths before install bootstraps from the plist. If bootstrap wins that race after the unload check, uninstall can also return success with the newly loaded label still registered. The operations need to serialize their changes to this installation.
- evidence: read
- severity: medium
- fix:
- size: function
- cause: uninstall does not participate in install synchronization
- confidence: sure

## Default bundle IDs collide for unrelated non-Latin project names
- where: cmd/perch/init.go:38 (defaultID)
- scenario: Run init in directories named 天気 and 時計 and install each starter. Both receive dev.app.menubar, so the second install overwrites the first project's LaunchAgent and takes over the label. Defaults should distinguish these names so each widget can run and start at login.
- evidence: read
- severity: medium
- fix:
- size: function
- cause: names with no ASCII identifier characters share a constant fallback
- confidence: sure

## Interrupting generation can leave the staging directory behind
- where: cmd/perch/main.go:221 (emit)
- scenario: Press Ctrl-C while build, run, or install is writing the generated Swift into menubar/.perch-build-* or discarding the prior generation there. WriteGenerated relies on a defer to remove that directory, but build never registers stop handlers and run and install register them only after emit. The process exits before cleanup and leaves the staging tree in the project.
- evidence: read
- severity: low
- fix:
- size: function
- cause: signal handling begins after generation or is absent
- confidence: sure

## Stopping a foreground widget can leave its watch commands running
- where: cmd/perch/stop.go:76 (runChild)
- scenario: Start a widget with a long-running run watch and press Ctrl-C during a poll. The app and perch stop, but Watcher.run created a separate process group for the watch. Forwarding a signal only to the widget leaves the watch alive and kills the process that enforced its timeout. An in-flight watch should be cleaned up when the foreground widget stops.
- evidence: read
- severity: medium
- fix: internal/backend/swiftappkit/runtime/Runtime.swift
- size: design
- cause: stop forwarding bypasses subprocess groups owned by the app
- confidence: sure

## The install note incorrectly predicts failures for public and loopback HTTP watches
- where: cmd/perch/note.go:21 (networkNote)
- scenario: Install the first-app guide's GitHub Status widget or the server recipe's 127.0.0.1 widget. The note says those connections fail and the HTTP watch has .ok false until Local Network access is granted. Public internet and loopback requests do not require that grant, so the note sends users to the wrong setting.
- evidence: read
- severity: low
- fix:
- size: function
- cause: permission warning scopes local-network behavior to network requests generally
- confidence: sure

## Interrupting init can leave a starter that prevents retry
- where: cmd/perch/init.go:133 (writeNew)
- scenario: Interrupt init after it creates menubar.yaml but before its contents are written. The empty or incomplete file is already at the final path. Build rejects it and a second init refuses to overwrite it. A completed file should become visible only once it is ready.
- evidence: read
- severity: low
- fix:
- size: function
- cause: exclusive creation publishes the destination before the write finishes
- confidence: sure

## Shape commands can hang indefinitely while the sampled process is running
- where: cmd/perch/main.go:490 (runOnce)
- scenario: Run shape with a JSON-producing CLI that gets stuck waiting for its daemon, such as the documented onto top --once --json when its dependency stops responding. WaitDelay only starts on process exit or context cancellation, and the process is launched without a cancelable context. Shape keeps waiting indefinitely, even though the equivalent watch defaults to a one-minute timeout.
- evidence: read
- severity: medium
- fix:
- size: function
- cause: only pipe draining has a deadline
- confidence: sure

## The site server prints an invalid URL for a scoped IPv6 listener
- where: cmd/site/main.go:66 (serveDir)
- scenario: Serve the site on the Mac's link-local address with an interface scope, for example -serve '[fe80::1234%en0]:8080' when that address is assigned to en0. The listener opens, but the printed URL contains a raw %en0. A URL parser expects the percent introducing the zone to be encoded as %25, so the announced address cannot be used directly.
- evidence: read
- severity: low
- fix:
- size: line
- cause: socket address interpolated directly into URL syntax
- confidence: sure

## Files read

cmd/perch/argv.go
cmd/perch/bundle.go
cmd/perch/init.go
cmd/perch/main.go
cmd/perch/note.go
cmd/perch/stop.go
cmd/site/main.go

<!-- done: 12 findings, files read: 7 -->
