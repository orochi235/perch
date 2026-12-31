## A competing install can replace an app with a different ID during a reinstall
- where: internal/install/bundle.go:174 (publish)
- scenario: Reinstall app A, then start an install of app B with the same app.name and a different ID during the gap after A moves its old bundle aside. If B publishes before A resumes, B sees no owner and succeeds. A's publish and rollback both fail against B's nonempty bundle, and the rollback branch deletes A's old copy because the destination exists. B should be refused and A should keep its bundle.
- evidence: read
- severity: medium
- fix: cmd/perch/main.go
- size: design
- cause: ownership is checked after moving the live destination without a destination lock
- confidence: sure

## Staging a plist can succeed even when the destination cannot be replaced
- where: internal/install/agent.go:50 (StageAgent)
- scenario: An existing LaunchAgent is protected by a macOS ACL that denies its deletion, with the parent also denying delete-child while allowing file creation. Setting its mode and creating the staged sibling can succeed. runInstall then replaces the working app, and only afterward does renaming the staged plist fail, leaving the old LaunchAgent configuration with the new bundle. An unreplaceable plist should fail before the app is replaced.
- evidence: read
- severity: medium
- fix: cmd/perch/main.go
- size: design
- cause: chmod and sibling creation do not check rename rights
- confidence: likely

## Uninstall can mistake a plist argument for the program it actually runs
- where: internal/install/agent.go:75 (AgentBundle)
- scenario: A user edits a LaunchAgent to specify Program explicitly and has ProgramArguments.0 point at an older copy of the app. launchd runs Program, but uninstall takes ProgramArguments.0 as the executable and can remove the older copy while leaving the actual renamed installation. The recorded bundle should come from the executable launchd uses.
- evidence: read
- severity: low
- fix: internal/install/owner.go
- size: function
- cause: ignores the Program override
- confidence: sure

## App IDs that differ only in case overwrite each other's LaunchAgent plist
- where: internal/install/agent.go:37 (StageAgent)
- scenario: On a case-insensitive macOS home volume, install app A with ID dev.example.Worker and app B with ID dev.example.worker, with different app names. The two plist paths resolve to the same file, and staging checks its type without checking its Label. The second install replaces the first job's login configuration. It should refuse a plist belonging to a different label.
- evidence: read
- severity: medium
- fix: cmd/perch/main.go, internal/install/owner.go
- size: function
- cause: plist filename aliases are treated as label equality
- confidence: sure

## Literal carriage returns in plist paths change the executable and working directory
- where: internal/install/plist.go:136 (escape)
- scenario: A valid YAML name written as "Ops\rMonitor" creates an executable with a carriage return in its filename. The generated Info.plist and LaunchAgent carry a literal carriage return, which XML normalizes to a newline. The decoded paths then name a different executable. The same happens to WorkingDirectory when installing from a directory with a carriage return in its name. Plist serialization should preserve these characters.
- evidence: read
- severity: low
- fix:
- size: line
- cause: XML line-ending normalization
- confidence: sure

## A stuck launchctl probe can keep install from finishing after Ctrl-C
- where: internal/install/launchctl.go:123 (CLI.Loaded)
- scenario: During reinstall, a launchctl print request stalls waiting for an unresponsive launchd. Reload is already inside the synchronous probe, so DefaultWait's forty sleeps cannot bound the wait, and Ctrl-C reaches perch without stopping the isolated command. The user stays stuck in loading. The CLI should bound each launchctl request, including the probes made while waiting for the label to disappear.
- evidence: read
- severity: medium
- fix: internal/install/tool.go
- size: design
- cause: retry count bounds sleeps only and launchctl calls lack deadlines
- confidence: likely

## Uninstall reports completion while launchd can still hold the job
- where: internal/install/launchctl.go:72 (Unload)
- scenario: Uninstall a running widget whose process is slow to exit after bootout. A successful bootout returns before launchd releases the label, as Reload accounts for. Unload immediately reports success, so the CLI removes the files and prints that the widget is uninstalled while it can still be running. Uninstall should confirm the label is gone before it removes the files and reports completion.
- evidence: read
- severity: low
- fix:
- size: function
- cause: bootout acceptance is treated as completed teardown
- confidence: sure

## Files read

internal/install/agent.go
internal/install/bundle.go
internal/install/icns.go
internal/install/launchctl.go
internal/install/owner.go
internal/install/plist.go
internal/install/tool.go

<!-- done: 7 findings, files read: 7 -->
