## Reinstalling after an app rename leaves the previously installed bundle behind
- where: cmd/perch/main.go:319 (runInstall)
- scenario: Install Foo with ID dev.example.widget, change only app.name to Bar, and install again. The second install writes Bar.app and replaces the plist that pointed to Foo.app. Uninstall now finds and removes Bar.app, leaving Foo.app in ~/Applications. Reinstall should replace the previous app even when its filename changes.
- evidence: read
- severity: medium
- fix: cmd/perch/main.go
- size: function
- cause: reinstall overwrites the only record of the previous bundle path
- confidence: sure

## Installing concurrently can leave the active app and its login configuration out of sync
- where: cmd/perch/main.go:322 (runInstall)
- scenario: Start a second install of the same project after changing app.name, while the first install is finishing. The first install releases the project lock before publishing its plist or reloading launchd. If it is paused there and the second install finishes, the first can then publish its older plist and reload the old app, undoing the second install. The same gap lets two reloads boot out or bootstrap the same label concurrently.
- evidence: read
- severity: medium
- fix: cmd/perch/main.go
- size: function
- cause: project lock ends before the install transaction ends
- confidence: sure

## Uninstall can remove the bundle and plist of a newly completed install
- where: cmd/perch/main.go:378 (runUninstall)
- scenario: Start uninstalling an installed widget. Pause uninstall after bootout returns and before it removes the bundle. A concurrent reinstall of the same project can replace the bundle and plist and bootstrap successfully. When uninstall resumes, the new bundle still matches the ID it checks, so it deletes the new bundle and plist while leaving the newly bootstrapped job loaded.
- evidence: read
- severity: medium
- fix: cmd/perch/main.go
- size: design
- cause: uninstall does not share the lock used by install
- confidence: sure

## An interrupt during Swift emission can leave a staged generated tree behind
- where: cmd/perch/main.go:221 (emit)
- scenario: Press Ctrl-C after a build has created menubar/.perch-build-* while it is replacing Generated. The default signal handling exits without running WriteGenerated's deferred cleanup. This also affects run and install, which start catching signals only after emit returns. On a volume that requires the two-rename fallback, interruption between the renames also leaves Generated missing and the previous output in the staging tree.
- evidence: read
- severity: low
- fix: cmd/perch/main.go, internal/project/project.go
- size: design
- cause: signal handling starts after generated-file publication
- confidence: sure

## Shape sampling rejects environment-prefixed commands accepted in a run watch
- where: cmd/perch/main.go:481 (runOnce)
- scenario: A JSON watch uses run: [LANG=C, onto, top, --once, --json] to get stable output. Trying to infer its shape with perch shape --from 'LANG=C onto top --once --json' looks for an executable named LANG=C. The spec parser and emitted runtime both treat that leading argument as an environment setting, so the sampling command should be able to run the watch's invocation with the same locale.
- evidence: read
- severity: low
- fix: cmd/perch/main.go
- size: function
- cause: the sampler dispatches argv directly without handling leading environment settings
- confidence: likely

## Shape and schema report success when stdout cannot accept their output
- where: cmd/perch/main.go:469 (runShape), cmd/perch/main.go:517 (runSchema)
- scenario: Redirect perch schema or perch shape --sample sample.json to a file on a volume that fills during the write. The output file can be empty or truncated and the command still exits zero. A script using the exit status then treats the incomplete result as valid.
- evidence: read
- severity: low
- fix: cmd/perch/main.go
- size: function
- cause: artifact writes discard writer errors
- confidence: sure

## Files read

cmd/perch/argv.go
cmd/perch/bundle.go
cmd/perch/init.go
cmd/perch/main.go
cmd/perch/note.go
cmd/perch/stop.go
cmd/site/main.go

<!-- done: 6 findings, files read: 7 -->
