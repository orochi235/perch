## Generated controllers leave their repeating timers and notification observers registered
- where: internal/backend/swiftappkit/main.go:48 (emitMain)
- scenario: A host or in-process probe uses the same typechecked Controller() initializer as the generated entry point, then releases the controller and creates another. Each instance leaves a repeating timer on the main run loop and four observer registrations behind. On supported macOS versions a menu-tinted spec also leaves the MenuGlass registrations behind. The weak captures let the controller go away, but the old callbacks and their tracking state remain registered for the life of the process. Releasing a controller should remove the registrations it owns.
- evidence: read
- severity: low
- fix:
- size: function
- cause: missing teardown of run-loop and notification registrations
- confidence: sure

## Renaming the app resets the dashboard's saved frame
- where: internal/backend/swiftappkit/window.go:30 (emitWindowMembers)
- scenario: Install the dashboard, move and resize its window, then change app.name from dash to dashboard and reinstall with the same app.id. The app keeps its bundle identifier but the generated autosave key changes from DashWindow to DashboardWindow. WebWindow creates and centers a window at the spec size, then asks AppKit to restore under the new key, so the saved frame is lost across the rebuild. The frame should follow the app's stable identity.
- evidence: read
- severity: low
- fix:
- size: line
- cause: frame autosave key derived from the display name
- confidence: likely

## Files read

internal/backend/swiftappkit/emit.go
internal/backend/swiftappkit/hotkey.go
internal/backend/swiftappkit/main.go
internal/backend/swiftappkit/preview.go
internal/backend/swiftappkit/window.go

<!-- done: 2 findings, files read: 5 -->
