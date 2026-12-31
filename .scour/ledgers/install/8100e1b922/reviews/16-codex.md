## A LaunchAgent symlink to a FIFO can block install and uninstall
- where: internal/install/agent.go:51 (CheckAgent)
- scenario: A LaunchAgents plist symlink points at a FIFO, for example after its target is replaced by a process's named pipe. The mode check admits the symlink and plutil follows it with no deadline. With no writer, install or uninstall can wait indefinitely. The ownership check should reject the special target or handle the link without opening it.
- evidence: read
- severity: low
- fix: internal/install/owner.go
- size: function
- cause: The mode check inspects the link while the plist reader opens its target
- confidence: likely

## A special Info.plist can stall install and uninstall during the bundle ownership check
- where: internal/install/owner.go:45 (checkOwnerAt)
- scenario: A partially assembled app at the configured install path contains a FIFO at Contents/Info.plist, directly or through a symlink. Stat succeeds and the ownership check invokes plutil with no deadline. It can block waiting for a writer, including while the caller holds the LaunchAgents lock. The ownership check should refuse a nonregular Info.plist and return control.
- evidence: read
- severity: low
- fix:
- size: function
- cause: The ownership check ignores the file type before an unbounded read
- confidence: likely

## An install can lose its reload to a simultaneous Start action
- where: internal/install/launchctl.go:117 (bootstrap)
- scenario: Reinstall a worker that is off at login while a second perch app starts that worker from its menu. After the installer unloads it, the menu action can temporarily enable and bootstrap it. The installer can observe that temporary enabled setting and take its ordinary bootstrap path, then report failure because the menu action has already loaded the label. Reload needs to coordinate with the runtime action across the unload and bootstrap sequence.
- evidence: read
- severity: low
- fix: internal/backend/swiftappkit/runtime/Actions.swift, cmd/perch/main.go
- size: design
- cause: The runtime's agent actions bypass the installer lock
- confidence: sure

## Plist rendering changes paths that contain carriage returns
- where: internal/install/plist.go:135 (escape)
- scenario: Install from a checkout whose directory name includes a carriage return, or set app.name to a quoted YAML string containing a carriage return. Go uses the original bytes to locate the directory or write the binary. The XML templates write the carriage return literally, so an XML reader normalizes it to a newline. WorkingDirectory, ProgramArguments or CFBundleExecutable then point at a different name. The renderer should preserve the path through XML decoding.
- evidence: read
- severity: low
- fix:
- size: line
- cause: The XML escape function leaves carriage returns literal
- confidence: sure

## An accepted app name can make the emitted Info.plist invalid XML
- where: internal/install/plist.go:135 (escape)
- scenario: A YAML double-quoted app.name contains an escaped form feed. The app name validator accepts it as one path component and the plist renderer writes the literal control character into XML 1.0. The bundle then fails signing or has unusable metadata. A name the plist cannot represent should fail validation before the build emits files.
- evidence: read
- severity: low
- fix: internal/spec/node/name.go
- size: function
- cause: App name validation does not account for the XML string repertoire
- confidence: sure

## Publishing a plist can discard a different agent's concurrent replacement
- where: internal/install/agent.go:93 (StagedAgent.Publish)
- scenario: On a case-insensitive volume, another installer that does not use perch's lock publishes a differently cased label at the plist path just after CheckAgent reads the previous label. The exchange succeeds, then Discard deletes the displaced plist without checking its label. The displaced plist should be verified before it is discarded, as bundle publication does for a changed destination.
- evidence: read
- severity: low
- fix:
- size: function
- cause: The ownership check and replacement are separated by a race window with no post-exchange verification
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
