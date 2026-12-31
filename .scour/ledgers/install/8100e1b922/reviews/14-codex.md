## A LaunchAgent symlink can block install or uninstall
- where: internal/install/agent.go:119 (AgentBundle)
- scenario: A LaunchAgents plist symlink points to a FIFO left by a local script. CheckAgent allows symlinks, so no file-kind check covers the target before AgentBundle opens it. With no writer, the open can wait indefinitely while install or uninstall holds the lock for all of the user's agents. Refuse nonregular targets without a blocking open.
- evidence: read
- severity: low
- fix: internal/install/owner.go
- size: function
- cause: symlink target type is unchecked
- confidence: sure

## A working edited LaunchAgent can lose the record of an app under its previous name
- where: internal/install/agent.go:140 (AgentBundle)
- scenario: On a case-insensitive Mac volume, a user edits the installed agent's executable path to spell its bundle suffix as .APP. The path still launches the widget. After app.name changes from Worker to Dashboard, install cannot recover Worker.app from the old plist and leaves it behind. Uninstall before reinstall likewise falls back to Dashboard.app, then deletes the plist that recorded Worker. Recognize the recorded path when the volume resolves it to the same bundle layout.
- evidence: read
- severity: low
- size: function
- cause: case-sensitive lexical path validation on a case-insensitive volume
- confidence: sure

## Carriage returns in valid app names change the executable path in both plists
- where: internal/install/plist.go:135 (escape)
- scenario: Set app.name to the YAML double-quoted string "Status\rBoard". Name validation accepts it and the built executable's filename contains a carriage return. Both plists embed that character literally, so XML end-of-line normalization turns it into a line feed in CFBundleExecutable and ProgramArguments. The resulting path does not identify the compiled executable. Preserve carriage returns in plist values and reject names with characters that XML cannot represent at build time.
- evidence: read
- severity: low
- fix: internal/spec/node/name.go
- size: function
- cause: XML escaping omits line-ending normalization and invalid characters
- confidence: sure

## Files read

internal/install/agent.go
internal/install/bundle.go
internal/install/icns.go
internal/install/launchctl.go
internal/install/owner.go
internal/install/plist.go
internal/install/tool.go

<!-- done: 3 findings, files read: 7 -->
