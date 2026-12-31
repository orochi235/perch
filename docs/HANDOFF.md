# Handoff

Branch `main`. Open work is in [TODO.md](TODO.md).

## Scour rulings

- A `fix` ruling also queues its area for a fix run. `skulkr fix ls --tenant perch` shows the queue. A drain spends
  money, so starting one waits for the maintainer to ask.
- `schema` D16 must land with or after `spec` D5 (zoom must include 1.0), or the editor refuses what the build accepts.
- A ruling `filed` in "scour <area> <id>" is a duplicate. If that other defect's fix fails or is dropped, the duplicate
  is open again too.

## Decisions not in the design docs

- **No opt-out of the default Quit item** (v2.4.0): none has been asked for, and adding one later breaks
  nobody. If one is added, it is not `quit: never` — the Dock tile, logout and
  `kill` still end the app — but a key naming the item, refused beside any
  `quit: true`.
- **No JSON Schema validator dependency.** The template schema is checked by
  structural tests and one test tying `service.yaml` to its `launchagent`
  pattern.
- **perch is in its own tap, not homebrew-core**, which would refuse it until it has
  75 stars, 30 forks or 30 watchers (three times that if self-submitted). A release bumps `url` and
  `sha256` in `Formula/perch.rb` in `~/src/homebrew-tap`.

## What the docs tests do and don't prove

Every `yaml` fence in `docs/guide`, `docs/recipes`, `docs/schema.md` and the
README parses, emits and passes `swiftc -typecheck`, the site build compiles and
runs that Swift against each page's `state` fences, and every SF Symbol named
resolves against the running macOS. **Nothing runs the commands the recipes
poll**: their `shape:` declarations and stated outputs are hand-written, so a
recipe can be green while `brew outdated --json=v2` prints something else.
Checked by hand on 2026-09-15: brew, `onto top --once --json` and the `gh run
list` fields all match. The `http:` recipes name example URLs nothing serves.

## Traps

- **The perch on PATH is brew's** (`/opt/homebrew/bin/perch`, 2.6.0), not
  this checkout. Run a local build by path.
- **macOS 27 needed the Xcode license re-accepted** before `swiftc` would run;
  every Swift-compiling test fails with exit 69 until it is.
- **30 stale Local Network rules** named `dev.perch.smoke.<pid>` remain in
  `/Library/Preferences/com.apple.networkextension.plist`. The smoke test now uses
  one fixed id, so no more accrue; removing the old ones needs root and has no
  supported tool.
