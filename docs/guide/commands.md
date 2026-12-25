# Commands

Every command takes `-C <dir>` to work somewhere other than the current
directory. `build`, `run`, `install` and `uninstall` read the `menubar.yaml` at
the root of that directory, and `init` writes it. `shape` and `schema` need no
`menubar.yaml`: they run commands and take relative paths from there.

## `perch init`

Write a starter `menubar.yaml` — an icon and one menu item, named after the
directory — and `menubar.schema.json` beside it, for your editor. It refuses
to overwrite a `menubar.yaml` that is already there.

```help init
```

## `perch run`

Build, compile and run in the foreground. This is the loop you work in: quit
the app, edit the file, run it again.

```help run
```

## `perch build`

Emit Swift into `menubar/Generated/` and stop. The directory is replaced whole,
and what it holds is meant to be committed, so the repo builds without perch
installed. The first line of `main.swift` names the perch release that emitted
it, when that perch was built as one rather than from a checkout.

```help build
```

## `perch install`

Build, compile, bundle the `.app` into `~/Applications`, write the LaunchAgent
plist, and load it. Run over a copy that is already running, it replaces and
restarts it.

```help install
```

## `perch uninstall`

Unload the agent, and remove both the plist and the app. If launchd will not
let go of the agent, or cannot be asked, nothing is removed.

```help uninstall
```

## `perch shape`

Run a command once, or read JSON files you already have, and print the `shape:`
declaration for what came back. Both flags repeat, and several samples merge
into one shape. `--from` takes quotes and backslashes the way a shell does, for
an argument with a space in it, but runs no shell: a pipe or a `$VAR` reaches the
command as written.

```help shape
```

## `perch schema`

Write the JSON Schema for `menubar.yaml`, which is what gives an editor
completion and inline errors.

```help schema
```
