## A schema write failure leaves init unable to complete on retry
- where: cmd/perch/init.go:78 (runInit)
- scenario: If menubar.schema.json is a directory, init writes menubar.yaml and then fails to write the schema. Move the directory aside and retry, and init refuses because it already created menubar.yaml.
- evidence: read
- severity: medium
- fix:
- size: function
- cause: partial initialization with no recovery
- confidence: sure

## Init can overwrite a spec created by another init
- where: cmd/perch/init.go:75 (runInit)
- scenario: Two init invocations with different -name values can both see that menubar.yaml is absent before either writes it. Both report success and the later write silently replaces the first spec.
- evidence: read
- severity: low
- fix:
- size: line
- cause: nonexclusive creation after existence check
- confidence: sure

## Shape and schema reject the documented project directory flag
- where: cmd/perch/main.go:309 (runShape), cmd/perch/main.go:368 (runSchema)
- scenario: Run perch shape -C ./widget --sample result.json or perch schema -C ./widget -o menubar.schema.json from its parent. Both abort on the unknown -C flag even though the README and command guide promise it for every command.
- evidence: read
- severity: medium
- fix:
- size: function
- cause: commands use newFlags without registering the project directory option
- confidence: sure

## A stray positional argument silently discards later flags
- where: cmd/perch/main.go:124 (parse)
- scenario: From a project directory, perch uninstall widget -C ../widget stops parsing at widget and uninstalls the current project. No command consumes positional arguments, so this invocation should fail before doing any work.
- evidence: read
- severity: high
- fix:
- size: line
- cause: unconsumed arguments are ignored
- confidence: sure

## Subcommand help exits with a usage error
- where: cmd/perch/main.go:108 (run)
- scenario: perch install --help prints the requested help but returns status 2, while perch --help returns 0. Go's flag.ErrHelp follows the same error path as an unknown flag.
- evidence: read
- severity: low
- fix:
- size: line
- cause: successful help request treated as invalid flags
- confidence: sure

## Shape cannot pass a filename containing spaces as one argument
- where: cmd/perch/main.go:322 (runShape)
- scenario: With a JSON sample named My Sample.json, perch shape --from 'cat "My Sample.json"' passes two filenames with literal quote characters to cat. Omitting the quotes also splits the filename. There is no way to use that argument through the advertised argv interface.
- evidence: read
- severity: medium
- fix:
- size: design
- cause: whitespace splitting cannot represent arbitrary argv
- confidence: sure

## The documented Ctrl-C exit leaves the development bundle behind
- where: cmd/perch/main.go:192 (runRun)
- scenario: Follow the printed ctrl-c to stop instruction while the app is running in the foreground. SIGINT terminates perch with its default signal behavior, bypassing the deferred RemoveAll, so repeated development runs leave temporary app bundles behind.
- evidence: read
- severity: medium
- fix:
- size: function
- cause: foreground process has no interrupt handling for cleanup
- confidence: sure

## Uninstall removes files and claims success after a failed bootout
- where: cmd/perch/main.go:289 (runUninstall)
- scenario: Install the agent, then run uninstall with a PATH that omits launchctl. Bootout fails to start, but perch says the agent was not loaded, deletes its files, and exits successfully while the agent can still be running.
- evidence: read
- severity: medium
- fix: internal/install/launchctl.go
- size: function
- cause: every bootout error is treated as an absent service
- confidence: sure

## Uninstall can delete another app with the same display name
- where: cmd/perch/main.go:292 (runUninstall)
- scenario: Install an app named Dashboard with ID dev.team.dashboard. From a separate repo with name Dashboard and ID dev.personal.dashboard, uninstall succeeds even if the personal app was never installed. It removes the team app's bundle because BundlePath uses only the name, leaving the team LaunchAgent pointing to a missing executable.
- evidence: read
- severity: high
- fix:
- size: function
- cause: bundle deletion skips bundle identity verification
- confidence: sure

## Install can replace another app with the same display name
- where: cmd/perch/main.go:240 (runInstall)
- scenario: Install two valid specs named Dashboard with different IDs. The second BuildBundle replaces the first app at ~/Applications/Dashboard.app and leaves both LaunchAgent plists pointing to the same executable. Installing the second should refuse the conflicting bundle or use a distinct path.
- evidence: read
- severity: high
- fix:
- size: function
- cause: bundle replacement skips bundle identity verification
- confidence: sure

## The install message gives the wrong failure behavior for HTTP watches
- where: cmd/perch/main.go:264 (runInstall)
- scenario: Install a widget with an http watch on a local service and deny Local Network access. The install message says the command still exits 0 and .ok stays true. An HTTP watch runs no command, and its Swift runtime reports .ok false on a failed request.
- evidence: read
- severity: low
- fix:
- size: line
- cause: one command-specific diagnosis printed for all watch kinds
- confidence: sure

## The site CLI allows its output to erase the source docs
- where: cmd/site/main.go:20 (main)
- scenario: Run the site builder with -o docs from the repository root. After reading and rendering the source, site.Build calls RemoveAll on the output before writing, deleting the Markdown and any uncommitted changes. The CLI should reject an output path covering its inputs.
- evidence: read
- severity: high
- fix: internal/site/build.go
- size: function
- cause: output accepts paths overlapping the inputs of a destructive rebuild
- confidence: sure

## Install replaces the working bundle before it can write the agent plist
- where: cmd/perch/main.go:253 (runInstall)
- scenario: Reinstall an existing app after its LaunchAgents plist becomes read-only. The new bundle has already replaced the old one when the plist write fails. Install reports failure without reloading, but the existing agent now points to the replacement binary and can run it on its next launch.
- evidence: read
- severity: medium
- fix: internal/install/bundle.go
- size: design
- cause: bundle replacement commits before the rest of installation can succeed
- confidence: sure

## Files read

cmd/perch/init.go
cmd/perch/main.go
cmd/site/main.go

<!-- done: 13 findings, files read: 3 -->
