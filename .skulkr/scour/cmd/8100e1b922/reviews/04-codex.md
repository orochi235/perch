## A continued command line passes a newline to the sampled command
- where: cmd/perch/argv.go:20 (splitArgv)
- scenario: Pass a multiline --from command with a backslash immediately before the newline, as in a shell command split across lines. The newline becomes part of an argument, or a separate argument after a space, instead of being removed as a line continuation. This also happens inside double quotes, where the backslash is retained as well.
- evidence: read
- severity: low
- size: function
- cause: escaped newlines use ordinary character handling
- confidence: sure

## Init can overwrite the schema even when a spec already occupies its path
- where: cmd/perch/init.go:65 (runInit)
- scenario: In a checkout with menubar.yaml symlinked to a local config that has yet to be restored, init follows the dangling link and concludes the spec does not exist. It overwrites menubar.schema.json, then the exclusive create rejects the existing symlink and init reports that the spec already exists. The existing spec directory entry should cause refusal before the schema is written.
- evidence: read
- severity: low
- size: line
- cause: followed-link existence check disagrees with exclusive create
- confidence: sure

## A newline in the project name can break the starter YAML
- where: cmd/perch/init.go:71 (runInit)
- scenario: Run init in a directory named with two lines, for example a directory named Dashboard followed by a newline and Local. The name is escaped for app.name and menu text but interpolated raw into a single comment line, so Local starts an uncommented line and parsing rejects the starter. The app name rules allow this path component.
- evidence: read
- severity: low
- size: line
- cause: raw project name in YAML comment
- confidence: sure

## Foreground runs ignore the project directory as the app's working directory
- where: cmd/perch/main.go:64 (env.run)
- scenario: From the parent of a project, run perch run -C project with a watch that runs ./scripts/status. The spec and Swift sources are taken from project, but the app inherits the parent's working directory and its relative watch command looks there. Running the same command after entering project works. The documented working-directory option should give the same foreground behavior.
- evidence: read
- severity: medium
- size: function
- cause: project directory is dropped when starting the executable
- confidence: sure

## A blocked plist rename can leave the old installation partially replaced
- where: cmd/perch/main.go:286 (runInstall)
- scenario: If the expected plist path is a directory, StageAgent skips its regular-file check and successfully stages a sibling file. bundleApp publishes the new app and removes the old copy, then the file-over-directory rename fails. The command should report the blocked plist before replacing an existing working bundle.
- evidence: read
- severity: medium
- fix: internal/install/agent.go
- size: function
- cause: plist preflight accepts an incompatible destination type
- confidence: sure

## Interrupting install during reload can leave the app stopped or change its login setting
- where: cmd/perch/main.go:292 (runInstall)
- scenario: Press Ctrl-C after reload boots out the previous job but before bootstrap, such as while it waits for launchd to release the label. Signal handling has already been released, so perch exits and leaves the agent stopped. For a label turned off at login, termination between enable and the restoring disable can also leave it on at login. Once reload starts, the command should finish or restore the interrupted transition.
- evidence: read
- severity: medium
- size: function
- cause: signal protection ends before launchd state changes
- confidence: sure

## Uninstall recursively deletes a directory at the expected plist path
- where: cmd/perch/main.go:336 (runUninstall)
- scenario: A directory named dev.example.widget.plist exists under LaunchAgents, for example after manually moving a backup into place, and the job is unloaded. Uninstall treats the absent job as success and recursively deletes the directory and its contents, even though perch installs a regular plist file there. It should refuse the unexpected directory.
- evidence: read
- severity: medium
- size: line
- cause: recursive bundle deletion is reused for the plist path
- confidence: sure

## Relative PATH entries for shape are resolved before changing directories
- where: cmd/perch/main.go:401 (runOnce)
- scenario: A caller uses PATH=bin:/usr/bin:/bin perch shape -C project --from status, with status installed at project/bin/status only. The bare command is searched using the caller's directory before Cmd.Dir is assigned, so it is missed even though it is on PATH when running from project as documented.
- evidence: read
- severity: low
- size: function
- cause: executable lookup precedes the working-directory change
- confidence: sure

## Reading a sample can hang after its command exits
- where: cmd/perch/main.go:404 (runOnce)
- scenario: A status script starts a background helper without redirecting its output, prints valid JSON, and exits. The helper inherits the stdout and stderr pipes, and Output waits for pipe EOF even after the sampled command exits. A long-lived helper can keep shape waiting indefinitely instead of returning the completed sample or a bounded error.
- evidence: read
- severity: medium
- size: line
- cause: captured output pipes have no post-exit wait bound
- confidence: sure

## A terminal signal can be reported as an ordinary foreground failure
- where: cmd/perch/stop.go:62 (runChild)
- scenario: Press Ctrl-C in the terminal, sending SIGINT to perch and its foreground app. If the child is reaped before the parent's signal notification is delivered to the channel, caught returns nil and run reports the child's signal exit as a generic error with status 1. It should report 130, including when the child is the first to report SIGINT.
- evidence: read
- severity: low
- size: function
- cause: exit handling relies solely on asynchronous parent notification
- confidence: likely

## Serving on a dynamic port prints an address that cannot reach the site
- where: cmd/site/main.go:49 (run)
- scenario: Pass -serve 127.0.0.1:0 to let the OS pick an available port. The command announces http://127.0.0.1:0 before binding, then serves on a different port without reporting it. It should print the listener's actual address after binding.
- evidence: read
- severity: low
- size: function
- cause: advertised address is taken from flags before opening the listener
- confidence: sure

## Shape and schema resolve relative paths differently from a command started in -C
- where: cmd/perch/main.go:180 (under)
- scenario: In the project, let fixtures be a symlink to ../shared/fleet. With -C project --sample fixtures/../healthy.json, the filesystem would follow fixtures and read shared/healthy.json. filepath.Join removes fixtures/.. before the filesystem can follow the link, so shape reads project/healthy.json instead or fails if that file is absent. Schema -o uses the same helper and can write to the wrong location.
- evidence: read
- severity: low
- size: line
- cause: lexical path cleaning precedes symlink resolution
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
