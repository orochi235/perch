## Concurrent installs can publish a plist that disagrees with the installed app
- where: cmd/perch/main.go:322 (runInstall)
- scenario: Start an install, then start another from the same project using a different PATH or working-directory spelling. If the first process is descheduled after releasing the project lock, the second can replace the app, publish its plist and reload it before the first resumes and overwrites that plist with its older settings. The last published plist should correspond to the build that is in place.
- evidence: read
- severity: medium
- fix: 
- size: line
- cause: project lock released before plist publication and reload
- confidence: sure

## Uninstall can remove the files a concurrent install just published
- where: cmd/perch/main.go:377 (runUninstall)
- scenario: While reinstalling a running widget from the same project, start uninstall. If uninstall boots out the old agent and pauses before removal, install can publish and bootstrap the replacement. Uninstall then removes the new app and plist while leaving the new agent loaded. The two operations should leave the state of one complete operation followed by the other.
- evidence: read
- severity: medium
- fix: internal/project/project.go
- size: design
- cause: uninstall does not participate in project locking
- confidence: sure

## Reinstalling a renamed widget leaves its previous app behind permanently
- where: cmd/perch/main.go:329 (runInstall)
- scenario: Install `OldName`, change only `app.name` to `NewName`, then install again and uninstall. The second install overwrites the plist that recorded `OldName.app`; uninstall finds and removes only `NewName.app`. Replacing the installed widget should also remove the previous bundle that belongs to the same app ID.
- evidence: read
- severity: medium
- fix: 
- size: function
- cause: plist replacement discards the previous bundle location
- confidence: sure

## Shape sampling treats a watch's environment assignment as the executable
- where: cmd/perch/main.go:481 (runOnce)
- scenario: A project uses `run: [LANG=C, ./bin/status, --json]`. Sampling the command with `perch shape --from 'LANG=C ./bin/status --json'` tries to execute a program called `LANG=C`, although the emitted watch sets LANG and executes the script. The shape helper should sample the same argv semantics as the documented watch.
- evidence: read
- severity: medium
- fix: 
- size: function
- cause: passes the first argv element directly to exec.Command
- confidence: sure

## Shape sampling cannot run executable scripts without a shebang
- where: cmd/perch/main.go:492 (runOnce)
- scenario: A project has an executable `./bin/status` containing shell commands that print JSON but no shebang. The emitted watch runs it through /bin/sh on ENOEXEC. `perch shape --from './bin/status'` reports an exec format error for that same command instead of producing its shape.
- evidence: read
- severity: low
- fix: 
- size: function
- cause: shape runner omits the watch's ENOEXEC fallback
- confidence: sure

## An install can replace the app even when publishing its plist fails
- where: cmd/perch/main.go:329 (runInstall)
- scenario: Reinstall with a changed app name and have a sync or restore operation put a directory at the plist path while Swift compiles. Staging already passed its destination check, so bundling publishes the renamed app, then the plist rename fails. The command reports failure with the new bundle already published and no plist recording it. The install should retain a consistent, recoverable state when plist publication fails.
- evidence: read
- severity: low
- fix: internal/install/bundle.go
- size: design
- cause: bundle replacement commits before the plist rename can succeed
- confidence: sure

## Shape sampling accepts JSON that the same run watch will truncate
- where: cmd/perch/main.go:492 (runOnce)
- scenario: Sample a command that returns a JSON array over 4 MiB, such as a cluster-wide resource listing. Shape inference reads the complete array and returns a declaration. The same command in a run watch loses the array's closing bracket at the 4 MiB cap, so the installed widget cannot decode it. Sampling a command should report that the output exceeds the watch's limit.
- evidence: read
- severity: medium
- fix:
- size: function
- cause: unbounded sample capture bypasses the runtime output cap
- confidence: sure

## A concurrent init can succeed with a missing editor schema
- where: cmd/perch/init.go:88 (runInit)
- scenario: Two init commands start in a directory with no schema. The first exclusively creates the schema and its write fails partway on a nearly full volume. The second sees the file during that write, assumes it is complete, and can write the much smaller menubar.yaml after the first removes the partial schema. The successful init leaves a schema header pointing to a missing file. A successful init should only reuse a schema that is already available.
- evidence: read
- severity: low
- fix:
- size: function
- cause: schema creation exposes the destination before the write succeeds
- confidence: sure

## Files read

cmd/perch/argv.go
cmd/perch/bundle.go
cmd/perch/init.go
cmd/perch/main.go
cmd/perch/note.go
cmd/perch/stop.go
cmd/site/main.go

<!-- done: 8 findings, files read: 7 -->
