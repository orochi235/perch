## Init can leave a starter that prevents retrying a failed init
- where: cmd/perch/init.go:75 (runInit)
- scenario: A directory or an unwritable file named menubar.schema.json blocks the schema write. Init returns an error after writing menubar.yaml, so clearing the schema obstruction and repeating init still fails because menubar.yaml now exists.
- evidence: read
- severity: medium
- fix: cmd/perch/init.go
- size: function
- cause: starter is committed before both outputs succeed
- confidence: sure

## Concurrent init can overwrite a newly created spec
- where: cmd/perch/init.go:75 (runInit)
- scenario: Two init invocations with different names target the same fresh directory. Both can pass the Stat check and then both WriteFile calls can succeed, with the later write replacing the first starter despite the documented overwrite refusal.
- evidence: read
- severity: low
- fix: cmd/perch/init.go
- size: function
- cause: existence check is separate from nonexclusive creation
- confidence: sure

## Init feeds the app name to the CEL template parser as source
- where: cmd/perch/init.go:71 (runInit)
- scenario: Run init with the valid app name `Widget {{draft}}`. YAML scalar quoting preserves the braces, and spec.Parse accepts the starter. On the next build, render/menu.go lowers text as a template, resolves draft as an undeclared CEL name, and rejects the generated starter. Init should produce a buildable starter with literal label text.
- evidence: read
- severity: low
- fix: cmd/perch/init.go
- size: function
- cause: YAML escaping does not escape CEL interpolation
- confidence: sure

## Shape and schema reject the documented -C flag
- where: cmd/perch/main.go:309 (runShape), cmd/perch/main.go:368 (runSchema)
- scenario: From a parent directory, run `perch shape -C widget --sample sample.json` or `perch schema -C widget -o menubar.schema.json`. Both fail on an unknown flag instead of using widget for relative inputs or output as promised by README.md and the command guide.
- evidence: read
- severity: medium
- fix: cmd/perch/main.go
- size: function
- cause: both commands bypass the shared project-directory flag
- confidence: sure

## Shape splits quoted arguments into multiple argv elements
- where: cmd/perch/main.go:322 (runShape)
- scenario: `perch shape --from 'cat "sample output.json"'` calls cat with two filename arguments containing literal quote characters. A caller can sample files with spaces via --sample, but cannot pass a space-containing filename to the program selected by --from.
- evidence: read
- severity: medium
- fix: cmd/perch/main.go
- size: function
- cause: whitespace splitting cannot represent arbitrary argv
- confidence: sure

## Extra positional arguments can silently hide later flags
- where: cmd/perch/main.go:123 (parse), cmd/site/main.go:17 (main)
- scenario: `perch install widget -C widget` in a directory that also has a spec installs the current project's app. Go's flag parser stops at widget and both CLI entry points ignore the unparsed tail. An accidental positional argument should fail before build, install, or uninstall acts on the default target. The site command similarly ignores flags after a positional argument.
- evidence: read
- severity: medium
- fix: cmd/perch/main.go, cmd/site/main.go
- size: function
- cause: leftover positional arguments are never checked
- confidence: sure

## Ctrl-C leaves the foreground run bundle on disk
- where: cmd/perch/main.go:192 (runRun), cmd/perch/main.go:60 (env.run)
- scenario: Start a widget with perch run and use the advertised Ctrl-C to stop. The default SIGINT handling terminates the Go process without unwinding the deferred RemoveAll, leaving a perch-run temporary directory with a compiled bundle on each interrupted run.
- evidence: read
- severity: medium
- fix: cmd/perch/main.go
- size: function
- cause: foreground interrupt bypasses deferred cleanup
- confidence: sure

## Uninstall treats every launchctl failure as an absent agent
- where: cmd/perch/main.go:289 (runUninstall)
- scenario: With an agent running, invoke uninstall from an environment whose PATH cannot resolve launchctl. Bootout returns an execution error, then uninstall prints that the agent was not loaded, removes its files, and returns success even though the running job was never unloaded.
- evidence: read
- severity: medium
- fix: internal/install/launchctl.go, cmd/perch/main.go
- size: function
- cause: bootout errors do not distinguish absence from failure
- confidence: sure

## Installing or uninstalling a second widget can remove the first widget's bundle
- where: cmd/perch/main.go:240 (runInstall), cmd/perch/main.go:292 (runUninstall)
- scenario: Two projects both use app.name Dashboard and have distinct app.id values. Both pass validation and resolve to ~/Applications/Dashboard.app. Installing the second replaces the first bundle while its LaunchAgent still points there. Even attempting to uninstall the never-installed second project removes the first bundle.
- evidence: read
- severity: medium
- fix: cmd/perch/main.go, internal/install/plist.go
- size: design
- cause: bundle mutations use a name-only path without checking bundle identity
- confidence: sure

## Install replaces the current app before checking that its LaunchAgent can be written
- where: cmd/perch/main.go:240 (runInstall)
- scenario: Reinstall a working widget after its existing plist becomes unwritable. BuildBundle publishes the new executable before the plist write fails. The command reports failure, yet the old plist still points to the changed executable and can launch it later with the old configuration.
- evidence: read
- severity: medium
- fix: cmd/perch/main.go, internal/install/bundle.go
- size: design
- cause: bundle and LaunchAgent updates commit independently
- confidence: sure

## Install's Local Network message gives the wrong failure result for HTTP watches
- where: cmd/perch/main.go:264 (runInstall)
- scenario: Install a widget with an http watch for a .local URL. The message says a blocked connection still exits 0 and leaves .ok true. An HTTP watch uses the runtime's HTTP path, which has no child exit status and sets .ok false when the request fails.
- evidence: read
- severity: low
- fix: cmd/perch/main.go
- size: line
- cause: diagnostic generalizes a command-specific failure mode to HTTP
- confidence: sure

## Subcommand help returns a usage failure
- where: cmd/perch/main.go:124 (parse), cmd/perch/main.go:107 (run)
- scenario: `perch build -h` prints the requested help and exits 2. The flag package returns flag.ErrHelp after printing, and the CLI wraps it as a bad flag. Scripts asking for help receive a failure status, whereas the top-level help route exits successfully.
- evidence: read
- severity: low
- fix: cmd/perch/main.go
- size: function
- cause: explicit help and invalid flags share the same error path
- confidence: sure

## An AppIcon path error silently produces a generic Dock tile
- where: cmd/perch/main.go:197 (runRun), cmd/perch/main.go:235 (runInstall)
- scenario: Replace menubar/AppIcon.png with a symlink that accidentally points to itself. Stat fails with a symlink-loop error, but run and install treat the artwork as omitted and bundle the app without its configured icon. They should report the invalid artwork path.
- evidence: read
- severity: low
- fix: cmd/perch/main.go
- size: function
- cause: optional file probe treats every stat error as absence
- confidence: sure

## Files read

cmd/perch/init.go
cmd/perch/main.go
cmd/site/main.go

<!-- done: 13 findings, files read: 3 -->
