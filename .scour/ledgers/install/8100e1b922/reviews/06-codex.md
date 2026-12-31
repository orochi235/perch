## A reinstall can lose the previous app when another project installs to the same name
- where: internal/install/bundle.go:193 (publish)
- scenario: Install app ID A, then reinstall A while a different project installs app ID B with the same app.name. If B checks ownership and publishes during the interval when A has moved its old bundle aside, B can claim the empty destination. A's publish and rollback then both fail against B's nonempty bundle, and A deletes its saved copy just because the destination exists. B should be refused while A owns that name, and a failed reinstall should preserve A's previous bundle.
- evidence: read
- severity: medium
- fix: cmd/perch/main.go
- size: design
- cause: destination ownership is checked across an unlocked rename gap
- confidence: sure

## A locked LaunchAgent symlink fails only after the app has been replaced
- where: internal/install/agent.go:50 (StageAgent)
- scenario: A user keeps the generated LaunchAgent plist in a symlink target and marks the symlink itself immutable with macOS chflags -h uchg. On reinstall, CheckAgent accepts the symlink and StageAgent skips the lock probe, so the new bundle is published. Renaming the staged plist over the locked link then fails, leaving the new bundle paired with the old plist. An irreplaceable plist should stop the install before publishing the app.
- evidence: read
- severity: low
- fix: cmd/perch/main.go
- size: function
- cause: replacement preflight only probes regular files
- confidence: sure

## Uninstall can identify the wrong app from an edited LaunchAgent
- where: internal/install/agent.go:75 (AgentBundle)
- scenario: A user edits a LaunchAgent to give the executable path in Program and a custom argv[0] in ProgramArguments, then changes app.name in the spec before uninstalling. Launchd uses Program, while AgentBundle reads argv[0], rejects the custom value as a path and leaves uninstall guessing from the new name. The old app remains even though its exact path was in the plist.
- evidence: read
- severity: low
- size: function
- cause: executable lookup ignores the Program key
- confidence: sure

## A carriage return in an install path is changed in the generated plist
- where: internal/install/plist.go:135 (escape)
- scenario: Set app.name to a double-quoted YAML string with an escaped carriage return, such as "Team\rOps". The accepted name is used literally on disk, but the XML writer inserts a literal carriage return in CFBundleExecutable and ProgramArguments, which an XML reader normalizes to a line feed. The parsed paths no longer name the compiled executable. The plist should preserve the accepted name exactly.
- evidence: read
- severity: low
- size: function
- cause: XML escaping omits carriage-return character references
- confidence: sure

## IDs that differ only in case overwrite each other's LaunchAgent plist
- where: internal/install/agent.go:37 (StageAgent)
- scenario: On a case-insensitive macOS volume, install two projects with distinct app names and IDs dev.example.Worker and dev.example.worker. Both IDs pass spec validation, but their plist paths resolve to the same file. The second install accepts and overwrites the first job's plist because staging checks its type without comparing its Label. The first job then loses its login configuration. The second install should refuse the conflicting plist before replacing anything.
- evidence: read
- severity: medium
- fix: cmd/perch/main.go
- size: function
- cause: pathname equality on disk substitutes for exact label ownership
- confidence: sure

## A replaceable plist owned by another user blocks installation
- where: internal/install/agent.go:51 (StageAgent)
- scenario: An administrator restores a user's LaunchAgent plist as a root-owned regular file inside the user's normally writable LaunchAgents directory. With no immutable flag or restrictive ACL, the user can rename a new file over the old one via directory permissions, but cannot chmod the old file. StageAgent mistakes that chmod failure for a rename prohibition and aborts a valid reinstall.
- evidence: read
- severity: low
- size: function
- cause: chmod permission is used as a proxy for rename permission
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
