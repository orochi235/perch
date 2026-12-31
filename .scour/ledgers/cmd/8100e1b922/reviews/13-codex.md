## Install releases its lock before publishing the plist and reloading the agent
- where: cmd/perch/main.go:322 (runInstall)
- scenario: Start an install, edit the spec to rename the app while keeping its ID, and start another install for the same project. If the first pauses after unlocking, the second can finish before the first resumes. The first then overwrites the second's plist and loads the old name. Overlapping reloads can also interleave their bootout, bootstrap and restoration of the start-at-login setting. Install should serialize those steps along with bundle publication for the same project.
- evidence: read
- severity: medium
- fix: cmd/perch/main.go
- size: line
- cause: lock released before install completes
- confidence: sure

## Repeated app renames leave bundles that uninstall can no longer find
- where: cmd/perch/main.go:329 (runInstall)
- scenario: Install with app.name Alpha, change it to Beta without changing app.id, and install again. Uninstall from the Beta spec removes Beta.app, since both the spec and the overwritten plist point there, and leaves Alpha.app behind. The reinstall should preserve a way to clean up the prior bundle owned by that ID.
- evidence: read
- severity: medium
- fix: cmd/perch/main.go
- size: function
- cause: previous bundle path discarded on reinstall
- confidence: sure

## Uninstall can unload an agent and remove its plist while its bundle is still being installed
- where: cmd/perch/main.go:360 (runUninstall)
- scenario: Reinstall an existing widget, then uninstall from another terminal while Swift is still compiling. Uninstall returns success after deleting the old artifacts. The in-flight install holds a staged plist and can still publish a new bundle, rename the plist into place and load the agent. Uninstall should take the same lock before inspecting or changing the installed state.
- evidence: read
- severity: medium
- fix: cmd/perch/main.go
- size: function
- cause: uninstall bypasses the project lock
- confidence: sure

## Shape cannot sample a watch command with leading environment assignments
- where: cmd/perch/main.go:481 (runOnce)
- scenario: A run watch uses [LANG=C, mytool, --json]. Sampling it with perch shape --from 'LANG=C mytool --json' tries to execute LANG=C. The watch itself strips the assignment and runs mytool with LANG set. Shape should accept the same argv prefix when sampling that watch, including a PATH override used for executable lookup.
- evidence: read
- severity: medium
- fix: cmd/perch/main.go
- size: function
- cause: direct exec skips watch argv environment handling
- confidence: sure

## Shape rejects executable shell scripts the app can run
- where: cmd/perch/main.go:492 (runOnce)
- scenario: An executable ./status script contains shell commands that print JSON but has no shebang. A run watch uses its /bin/sh fallback after ENOEXEC and reads the JSON. The same command passed to shape --from returns an exec format error. Sampling should follow the watch's executable script fallback.
- evidence: read
- severity: low
- fix: cmd/perch/main.go
- size: function
- cause: direct exec has no ENOEXEC fallback
- confidence: sure

## Shape buffers unlimited command output and accepts JSON beyond the watch's capture limit
- where: cmd/perch/main.go:490 (runOnce)
- scenario: A repository status command prints a 6 MiB JSON array. Shape reads the whole array and produces a declaration, but the app retains only the first 4 MiB, so it cannot decode that array. Shape also buffers all stderr, even when the command succeeds, so a noisy command can exhaust memory. Command sampling should use the watch's output bounds and explain when they cut off the sample.
- evidence: read
- severity: medium
- fix: cmd/perch/main.go
- size: function
- cause: unbounded command capture
- confidence: sure

## An interrupted build can leave generated Swift staging directories behind
- where: cmd/perch/main.go:221 (emit)
- scenario: Press Ctrl-C while perch build, perch run or perch install is writing menubar/.perch-build-*/next. Build installs no signal handler, and run and install register theirs only after emit. The process exits without running WriteGenerated's deferred cleanup. The partially written or already exchanged staging directory stays behind on later builds.
- evidence: read
- severity: low
- fix: cmd/perch/main.go, internal/project/project.go
- size: function
- cause: signal handling starts after generated-file staging
- confidence: sure

## A failed plist rename can leave the new bundle paired with the old agent configuration
- where: cmd/perch/main.go:329 (runInstall)
- scenario: Give a reinstall a changed PATH, then lock the existing plist in Finder while Swift is compiling. StageAgent has already checked the old plist, so bundleApp replaces the app before the final rename fails. Launchd keeps the old configuration, which can start the new binary with the old PATH. A failed plist commit should preserve the prior matching bundle and plist.
- evidence: read
- severity: medium
- fix: cmd/perch/main.go, internal/install/bundle.go
- size: design
- cause: bundle committed before the fallible plist replacement
- confidence: sure

## Uninstall discards the recorded bundle path after an ownership read error
- where: cmd/perch/main.go:391 (runUninstall)
- scenario: Install Alpha.app, edit app.name to Beta, and temporarily make Alpha.app's Info.plist unreadable. CheckOwner propagates the plutil failure, but uninstall reports success and deletes the agent plist. Restoring access and retrying cannot recover Alpha.app's name from the spec or the deleted plist. An ownership check that could not finish should leave the recorded path available for retry.
- evidence: read
- severity: low
- fix: cmd/perch/main.go, internal/install/owner.go
- size: function
- cause: ownership read failure treated as a definitive mismatch
- confidence: sure

## Stopping a foreground widget can leave an active watch running
- where: cmd/perch/stop.go:76 (runChild)
- scenario: Run a widget with a slow run watch such as a status command waiting on its server, then press Ctrl-C while that command is running. The widget receives the signal, but Watcher.run starts the watch in a separate process group. The CLI forwards only to the widget and returns as soon as it exits. The watch survives, and its timeout loop is gone along with the widget. Stopping the foreground session should terminate its active watch processes too.
- evidence: read
- severity: medium
- fix: cmd/perch/stop.go, internal/backend/swiftappkit/runtime/Runtime.swift
- size: design
- cause: stop does not reach the watch process groups
- confidence: sure

## An interrupted init can leave an empty spec that blocks retry
- where: cmd/perch/init.go:133 (writeNew)
- scenario: Interrupt init after it creates menubar.yaml but before it finishes writing. The default signal action exits the process without running the error cleanup, leaving an empty or partial file. The next init reports that the spec already exists, while build rejects it. A new spec should become visible only after it has been written completely, while still refusing to overwrite an existing one.
- evidence: read
- severity: low
- fix: cmd/perch/init.go
- size: function
- cause: exclusive creation publishes the file before writing
- confidence: sure

## Files read
cmd/perch/argv.go
cmd/perch/bundle.go
cmd/perch/init.go
cmd/perch/main.go
cmd/perch/note.go
cmd/perch/stop.go
cmd/site/main.go

<!-- done: 11 findings, files read: 7 -->
