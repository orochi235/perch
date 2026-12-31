# `menubar.yaml`

The reference for the file perch reads. It is for someone writing one; for why
the schema stops where it does, see [the design](superpowers/specs/2026-09-05-perch-design.md).

A document has seven top-level keys — `app`, `watch`, `state`, `use`, `status`,
`window` and `menu`. Only `app` is required, though an app with no `menu` shows its icon and a
menu holding only Quit.

```yaml
# yaml-language-server: $schema=./menubar.schema.json
app:
  name: onto
  id: dev.onto.menubar
  icon: rectangle.3.group
  interval: 5s

watch:
  fleet:
    run: [onto, top, --once, --json]
    json: true

status:
  - when: "!fleet.ok"
    icon: exclamationmark.triangle
  - badge: "fleet.data.jobs.size()"

menu:
  - text: "{{fleet.data.jobs.size()}} running"
```

`perch schema -o menubar.schema.json` writes the JSON Schema that header points
at, which gets you completion and inline errors in an editor.

Unknown keys are rejected everywhere, so a typo is a build error rather than a
menu item that silently never appears.

## `app`

The first four keys are required.

| Key | Takes |
|---|---|
| `name` | A string, one path component: no `/`, no NUL, no leading dot, not `.` or `..`. It names the `.app` under `~/Applications` and the executable inside it. |
| `id` | A string of letters, digits, dots, dashes and underscores, starting with a letter or digit — `dev.example.menubar`. launchd takes it as a label and `install` as a plist filename. |
| `icon` | An [SF Symbol](#sf-symbols) name, or `{asset: <name>}` where `<name>` is letters, digits, dashes and underscores. Shown when no `status:` rule overrides it. See [Icons](#icons). |
| `tint` | Optional. A color, or a mapping that picks how it is drawn, to tell this app's status item from others. See [Tint](#tint). |
| `interval` | A Go duration: a number and a unit, one or more times. The units are `ns`, `us`, `ms`, `s`, `m`, `h` — `5s`, `1m30s`. Must be positive. |
| `sign` | Optional. A string naming a code signing identity in your keychain. Omitted, the `.app` is signed ad-hoc — see [Signing](guide/install.md#signing-and-why-a-rebuild-can-lose-a-permission). |
| `hotkey` | Optional. A shortcut that opens the menu from any app, like `cmd+shift+space`. See [`hotkey`](#hotkey). |
| `gutter` | Optional. `false` drops the menu's checkmark column, so its rows sit left. See [Gutter](#gutter). |

### `quit`

What quitting asks first. An ordered list, first match wins, the last rule bare
— the idiom `status:` uses.

```yaml
app:
  name: reviewplex
  id: com.reviewplex.menubar
  icon: tray
  interval: 5s
  quit:
    - when: svc.loaded
      confirm: "Quit reviewplex?"
      detail: "Stops the menu bar item and its polling. The server is running as a launchd service."
      buttons:
        - {text: Quit Both, agent: svc.stop}
        - {text: Quit Helper Only}
    - confirm: "Quit reviewplex?"
      detail: "The menu bar item goes away. The server itself keeps running."

watch:
  svc:
    launchagent: com.reviewplex

menu:
  - {text: Quit, quit: true}
```

| Key | Takes |
|---|---|
| `when` | A string: the condition. Omit it to match always. The last rule must omit it, and no other may. |
| `confirm` | A string: the question. Required. `{{ }}` holes interpolate expressions. |
| `detail` | A string: the smaller text under it. `{{ }}` holes interpolate expressions. |
| `buttons` | A list of `{text: …}` mappings, whose `text` takes `{{ }}` holes too, each with at most one action — the same ones a menu item takes, less `quit:` and `window:`. No other menu item key works on a button. |

Buttons are offered in order, the first is the default, and Cancel is implicit
and always last. Every button listed quits, so none may be named Cancel, and
none may be blank. One whose holes give either is left out of the prompt, since
nobody could tell it from Cancel. A button's action runs before the app terminates; if it fails,
the alert names the command and the quit is canceled. With no `buttons:`, or
with all of them left out, the prompt offers one button named Quit.

This is app policy rather than something on the Quit item, because the Dock
tile's own Quit calls `terminate` directly and would skip anything wired to a
menu. Every route in goes through it: the menu item, ⌥⌘Q, the Dock tile.

Logging out, restarting and shutting down skip the prompt and quit. A helper
that cancels someone's logout is worse than one that exits without asking.

Leave the block out and the app quits without asking.

### `hotkey`

A shortcut that opens the menu from whatever app is in front, as clicking the
status item would. With a [`field`](#field) in the menu, the first one has the
keyboard as soon as it opens, so the shortcut lands you in a search box.

```yaml
app: {name: finder, id: dev.example.finder.menubar, icon: magnifyingglass, interval: 1m, hotkey: cmd+shift+space}

menu:
  - field: Search GitHub
    open: "https://github.com/search?q={{query}}"
```

Write modifiers, then one key, joined by `+` and in lowercase. The modifiers
are `cmd`, `opt`, `ctrl` and `shift`, in any order. A shortcut needs `cmd`,
`opt` or `ctrl` unless its key is a function key, because `shift+k` would take
the capital K from every app.

| Keys | Names |
|---|---|
| Letters and digits | `a` to `z`, `0` to `9` |
| Function keys | `f1` to `f20` |
| Named keys | `space`, `return`, `tab`, `escape`, `delete`, `forwarddelete`, `left`, `right`, `up`, `down`, `home`, `end`, `pageup`, `pagedown` |
| Punctuation | `-` `=` `[` `]` `;` `'` `,` `.` `/` `\` `` ` `` |

A key is named by where it sits on a US keyboard, so on another layout `cmd+z`
is whatever key is in the US Z's place.

With a [`window:`](#window), a shortcut its menus use is refused, because the
hotkey would take it even with the window in front: `cmd+q`, `cmd+opt+q`,
`cmd+w`, `cmd+r`, `cmd+m`, `cmd+h`, `cmd+opt+h`, `cmd+z`, `cmd+shift+z`,
`cmd+x`, `cmd+c`, `cmd+v` and `cmd+a`, and with `zoom:` also `cmd+0`, `cmd+-`
and `cmd+shift+=`. Those are the keys on a US keyboard, and the menus go by the
character typed, so the app checks again on the layout in use, at launch and
whenever that changes. On a German keyboard `cmd+y` types ⌘Z, which is Undo.
While the hotkey would take a menu's shortcut, the app runs without one and
writes `perch: on this keyboard layout the hotkey …` to its log.

A menu item's [`key:`](#indent-subtitle-and-key) cannot be the hotkey either: the
hotkey takes it even while the menu is open, so the item would never run. It goes
by the character typed too, so the app also checks each `key:` on the layout in
use, and runs without the hotkey while that would take one.

A menu item's [`key:`](#indent-subtitle-and-key) cannot be the hotkey either: the
hotkey takes it even while the menu is open, so the item would never run.

No Accessibility or Input Monitoring permission is needed, and the keystroke
goes to the app alone, not to the app in front as well. If another app already
holds the shortcut, the system refuses it: the app runs without one and writes
`perch: the system refused the hotkey …` to its log.

## `watch`

A mapping of names to polled sources. They run concurrently, and they all
re-poll on the [`interval`](#app) the `app:` block sets. Their results are what
every expression in the document reads.

A name is letters, digits and underscores, starting with a letter or
underscore, and not underscores alone. It cannot be `it`, `self` or `query`, which perch binds itself (`it`
in an [`each:`](#each), `self` in a [template](#use), `query` in a
[`field:`](#field)); a CEL reserved word; or `init`, `Type` or `Protocol`, which
Swift reserves after a dot. A [shape](#shape) field follows the same rule, except
that it may be `it` or `query`.

Each watch is exactly one of four kinds. The kind is the key it carries:

| Key | Takes |
|---|---|
| `run` | A list of strings: argv, the command first, or after strings like `LANG=C` that set variables for it; one with nothing ahead of its `=` names no variable, and is refused. A string that starts with `/` is the command, even with a `=` in it. Never a shell, so no pipes, no globbing, no `~`. An unquoted number or boolean is passed as written, `""` is an empty argument, and a null is refused. |
| `http` | A string: the `http://` or `https://` URL to GET. |
| `exists` | A string: a path to test for. A leading `~` is expanded. |
| `launchagent` | A string: a launchd label, written like a bundle identifier — `dev.example.worker`. |

Three more keys qualify a kind rather than choosing one:

| Key | Takes | On |
|---|---|---|
| `json` | `true` or `false`. Decodes the output and binds `.data`. | `run`, `http` |
| `shape` | What that output looks like — see [shape](#shape). Needs `json: true`. | `run`, `http` |
| `plist` | A string: where the LaunchAgent file is. Defaults to `~/Library/LaunchAgents/<label>.plist`. | `launchagent` |
| `timeout` | A duration, like `2m`: how long the command may run. Defaults to `1m`. | `run` |

A watch is polled before there are results to read, so `{{ }}` in its `run`,
`http`, `exists` or `plist` is not a hole. It is passed as written, which lets
`[docker, ps, --format, "{{json .}}"]` reach `docker` whole.

An `http` URL is written as you would in a browser: perch percent-encodes what a
URL cannot hold, such as a space or a brace, and leaves an escape already there
alone. A host outside ASCII becomes its punycode, and one no URL can name is
refused. A window's `url` and a `post:` with no holes in its `url` are read the
same way.

What a watch binds depends on its kind:

| Kind | Binds |
|---|---|
| `run` | `.ok` (exit status 0), `.code` (int), `.out`, `.err` |
| `http` | `.ok` (a 2xx), `.status` (int), `.out` |
| `exists` | `.ok` |
| `launchagent` | `.installed`, `.loaded`, `.running` (bools), `.pid` (int), `.label`, `.plist`, `.domain`, `.target` |

An `exists` watch binds only `.ok`, so `json:` on one is an error rather than a
no-op.

A key counts as written even when its value is empty, `null` or `false`.
`json: false` on an `exists` watch is still an error, and `timeout: ""` is an
empty duration rather than the default. Leave a key out to take its default.

What each `launchagent` field means, and why there is no `.ok`, is in
[LaunchAgents](#launchagents).

A `run` or `http` watch that fails sets `.ok` false and leaves `.data` empty:
null without a [shape](#shape), and with one the shape's zero values, which are
`""`, `0`, `false`, empty lists, and null for `any`. Test `.ok` to tell a failure
from an empty answer. A watch that fails never takes the app down, and the menu
still opens.

A `run` watch still going at its `timeout` is stopped, along with anything it
started: `.ok` is false, `.code` is -1, and `.err` ends with a line saying so.
Only a daemon is left, one that took a session of its own and whose parent has
exited: nothing then says which command started it.
Output past 4 MiB on either stream is dropped, and `.err` says that too. A poll
that comes due while the last one is still out is skipped, so a slow command
delays the next update instead of piling up. [Actions](#actions) have no
timeout, since `brew upgrade` can rightly take ten minutes.

An `http` watch whose body is over 4 MiB is ended there: `.ok` is false, `.out`
is empty, and `.status` is still the one it answered with.

When the app ends, by quitting or by Ctrl-C, `SIGTERM` or `SIGHUP`, it sends
`SIGTERM` to the commands its watches are still running and to what they
started, and exits without waiting. One that ignores `SIGTERM` goes on, and so
does a daemon as above. An `http` request ends with the app, and an `exists`
watch has nothing to stop. An action's command is left to finish.

### `shape`

Without a declared shape, `.data` is untyped: `fleet.data.jobs` and
`fleet.data.jbos` both compile, and the second produces a widget that silently
shows nothing.

A shape says what the command prints, which becomes the type environment the
expressions are checked against — so the misspelling is a build error instead.

```
shape:
  nodes: [{name: string, up: bool}]
  jobs:  [{id: string, node: string, cmd: string}]
```

The vocabulary is `string`, `int`, `double`, `bool`, `any`, objects, and lists
written `[T]` with exactly one element. No enums, no unions, no optionality, no
presentation. A shape needs `json: true`, since it describes decoded JSON.

Shapes are optional per watch, and writing one is a chore, so perch writes it
for you:

```
perch shape --from 'onto top --once --json'
perch shape --sample healthy.json --sample failing.json
```

Both flags repeat, and several samples merge into one shape. The samples have to
agree on what the whole document is: an object, a list, or one kind of scalar.

An inferred shape is a starting point, not an answer: it describes only the
samples it saw, and a healthy sample omits every field that appears only when
something is wrong — disproportionately the ones a widget branches on.

## `state`

An ordered list naming the conditions the widget can be in. The first whose
condition holds wins, and the last takes no condition at all — so exactly one
state holds at every poll.

Each entry is a mapping of exactly one key: the state's name, and the condition
that reaches it as a string. The last entry's value is nothing at all, which is
what makes it the fallback.

Each name is then a boolean any expression can use — every `when:`, every
`badge:`, every `{{ }}` hole.

```yaml
app: {name: worker, id: dev.example.worker.menubar, icon: gearshape, interval: 10s}

watch:
  worker:
    launchagent: dev.example.worker

state:
  - uninstalled: "!worker.installed"
  - stopped: "!worker.loaded"
  - running:

status:
  - {when: uninstalled, icon: exclamationmark.triangle}
  - {when: stopped,     dim: true}

menu:
  - {text: Not installed, when: uninstalled}
  - {text: Not loaded,    when: stopped}
  - {text: Running,       when: running}
```

A state means "the widget is in this state", not "this condition holds" — the
two differ, because a state also excludes every state declared before it.
`stopped` above is `!uninstalled && !worker.loaded`, so the ordering is what
says an agent that is not installed is not also stopped.

The block is optional, and a name follows the rule a watch name follows:
letters, digits and underscores, starting with a letter or underscore, not
underscores alone, and not one of the [reserved names](#watch). States, watches and uses are named
the same way in an expression, so a state may not take a watch's or a use's
name.

A condition names watches, and the states of a [use](#use), and nothing else.
Naming another state from this list is refused rather than resolved: a state
declared earlier is already excluded by the ordering, so naming one could only
ever be a constant, and a guard that looks like a guard while contributing
nothing is the failure this schema exists to prevent. A use's states are a list
of their own, so naming one is not a constant.

## `use`

A mapping of names to templates. A template is a set of watches, states, status
rules and menu items written once and used under any number of names. perch
ships [`service`](#service); a repo's own go in `menubar/templates/<name>.yaml`.
A link out of the repo is refused there: to share a template between repos, copy
the file.

```yaml
app: {name: wall, id: dev.example.wall.menubar, icon: rectangle.stack, interval: 5s}

use:
  daemon:
    service: {label: dev.example.wall.daemon, noun: Daemon}
  client:
    service: {label: dev.example.wall.client, noun: Client}

menu:
  - outlet
  - separator
  - outlet: controls
```

```state both running
daemon: {agent: {running: true, pid: 4821}}
client: {agent: {running: true, pid: 4822}}
```

```state client stopped
daemon: {agent: {running: true, pid: 4821}}
client: {agent: {installed: true}}
```

Each entry is a *use*: a name, and one template with its arguments. The name
reaches the use's watches and states — `daemon.agent.pid`, `client.stopped`.

### Outlets

An outlet is a place in the file where a use's status rules and menu items go.
`- outlet` in `menu:` or `status:` is the default outlet, and so is
`- outlet: default`; `- outlet: controls` is a named one. In `menu:`, an outlet
may sit inside a submenu, but not one under an `each:` item, at any depth: every
use's items would repeat once per element.

Each use's status rules and menu items land at the outlet the template names
them under, in `use:` order. Those under an outlet the file does not declare go
to the default outlet, and with no default declared, that is the end of `menu:`
and the start of `status:`. A named outlet no use fills is refused, which is
what catches `control` written for `controls`. A submenu whose outlets nothing
fills, with at most separators beside them, is left out, except that where its
[`header:`](#headers-separators-and-enabled) holds it is still that header.

### `service`

A LaunchAgent: whether it is installed, loaded and running, and the controls to
run it. It takes `label`, required, and `noun`, which defaults to `Service`.

| Part | Is |
|---|---|
| `<use>.agent` | A [`launchagent`](#launchagents) watch on `label`. |
| States | `uninstalled` (no plist), `stopped` (not loaded), `idle` (loaded, no process), `running`. |
| `- outlet` in `status:` | A warning icon while uninstalled. |
| `- outlet` in `menu:` | One line: `<noun>: running · pid 4821`, `<noun>: not loaded`, and so on. |
| `- outlet: controls` | `Start <noun>`, `Restart <noun>` and `Stop <noun>`, each shown only when it can work, and a `Start <noun> at Login` checkmark. |

To change its labels, copy [`service.yaml`](../internal/spec/template/shipped/service.yaml)
into `menubar/templates/` under another name; a repo template may not take the
name of one perch ships. `perch schema -template -o menubar/templates/schema.json`
writes the schema an editor checks it against.

### Writing a template

```yaml template
params:
  url: ~            # ~ is required
  noun: Server      # anything else is the default

watch:
  health:
    http: ${url}

state:
  - down: "!self.health.ok"
  - up:

menu:
  default:
    - {text: "${noun} is down", when: self.down}
```

| Key | Takes |
|---|---|
| `params` | A mapping of names to defaults, each a string, number or boolean. `~` makes one required. |
| `watch`, `state` | The same as in a `menubar.yaml`, but the use's own. |
| `status`, `menu` | A mapping of [outlet](#outlets) names to lists. `default` is the default outlet. |

A template cannot have its own `use:`.

`${name}` is replaced with the parameter's value when perch builds the app, and
the value stays one string even if it holds `: `. `$${` writes a literal `${`,
and any other `$` is left alone, so shell text like `$HOME` passes through; a
`${` that is not closed or does not name a parameter is a build error. Inside
`[ ]` or `{ }`, quote it: `{http: "${url}"}`. A quoted value stays a string, so
write a number or boolean parameter in block style. It is replaced in values, and
in the keys of a `post:` action's `body`, where it always gives a string; every
other key is a name the file is read by, and is left as written. `{{ }}` holes are
left for the app to fill.

Inside a template, expressions name only `self`, the use itself —
`self.health.ok`, `self.down` — never the file's own watches or states.

Every status rule in a template needs a `when:`: a rule without one would hide
every rule after it.

## Builtins

What perch does for a widget so its file does not have to spell it out.

### LaunchAgents

A `launchagent` watch reads a job launchd holds, and the `agent:` action starts,
stops or restarts it, so neither needs a hand-written `launchctl`. The label is
written once.

```yaml
app: {name: worker, id: dev.example.worker.menubar, icon: gearshape, interval: 10s}

watch:
  worker:
    launchagent: dev.example.worker

menu:
  - agent: worker.start
  - agent: worker.stop
  - agent: worker.restart
```

The plist is assumed to be `~/Library/LaunchAgents/<label>.plist`; say `plist:`
beside `launchagent:` if it is somewhere else. The watch binds:

| Field | Is |
|---|---|
| `.installed` | The plist exists. |
| `.loaded` | launchd holds the label. |
| `.running` | The job has a process. |
| `.enabled` | launchd will load it at login: no `launchctl disable` holds it off. |
| `.pid` | Its pid, or `0` when it is not running. |
| `.label` | The label. |
| `.plist` | The plist path, `~` expanded. |
| `.domain` | `gui/<your uid>`. |
| `.target` | `<domain>/<label>`, for a `launchctl` call perch does not write. |

There is no `.ok`, because loaded and running are different answers: a job that
has run and exited is loaded and not running.

`agent:` takes `<watch>.<verb>`. `worker.start` bootstraps the plist into your
GUI domain, `worker.stop` boots it out, and `worker.restart` boots it out, waits
up to two seconds for launchd to release the label, and bootstraps it again.
Two `run:` items cannot do that last one: `bootout` returns before the label is
free, and bootstrapping into that gap fails with `Input/output error`. The
domain and the plist path are worked out on the Mac the widget runs on, so the
same file works on every machine.

`worker.enable` and `worker.disable` are `launchctl enable` and `disable`:
whether launchd loads the job at login. Neither starts or stops it now.

An `agent:` item shows only when its verb can work — Start while installed and
not loaded, Stop while loaded, Restart while installed, Enable while disabled,
Disable while enabled — and only when your own `when:` holds too. With no
`text:`, it is labeled Start, Stop or Restart, or Start at Login and Don't Start
at Login. The
shipped [`service`](#service) template adds a line saying what the job is doing,
and labels the three with its noun. [Start and stop a
LaunchAgent](recipes/launchagent.md) is the whole widget.

#### Start at login

A `toggle:` item is a checkmark for one of these, and clicking it flips it:

```yaml
app: {name: worker, id: dev.example.worker.menubar, icon: gearshape, interval: 10s}

watch:
  worker:
    launchagent: dev.example.worker

menu:
  - agent: worker.stop
  - {text: Start Worker at Login, toggle: worker.enabled}
```

```state off at login
worker: {running: true, pid: 4821, enabled: false}
```

`toggle:` takes `<watch>.enabled` or `!<watch>.enabled`, which checks the item
while the job is *off* at login, for a label like "Don't Start at Login". A
click flips the same field either way. Anything richer — `worker.enabled &&
worker.running`, a comparison — is refused, because a click would have nothing
single to flip; use `when:` to decide whether the item shows. It shows only
while the plist is installed, and with no `text:` it is labeled Start at Login,
or Don't Start at Login when negated. `text: ""` on an `agent:` or `toggle:` item
keeps it unlabeled, to show only its icon and badges.

launchd refuses to bootstrap a disabled job, so Start and Restart on one enable
it, bootstrap it, and disable it again: the job runs now and still stays off at
the next login.

An `agent:` also works as a button on a [quit prompt](#quit), which is how an
app offers to stop its server on the way out. A button is always offered, so put
it under a rule whose `when:` says it can work: `svc.loaded` for a stop.

### Handled without asking

| What | Where |
|---|---|
| A separator with nothing beside it is dropped. | [`menu`](#menu) |
| Every action re-polls the watches when it finishes. | [Actions](#actions) |
| `perch shape` writes a shape from a sample. | [`shape`](#shape) |
| A window gets a main menu, and ⌘Q closes it instead of quitting. | [`window`](#window) |
| `menubar/AppIcon.png` is rendered into every size the Dock asks for. | [The Dock tile](#the-dock-tile) |
| A quit prompt stands aside for logout, restart and shutdown. | [`quit`](#quit) |
| An `agent:` item with no `text:` is labeled Start, Stop or Restart, and shows only when its verb can work. | [LaunchAgents](#launchagents) |
| Starting a job that is off at login still works, and leaves it off at login. | [LaunchAgents](#launchagents) |

## `status`

A list of rules deciding how the status item looks. **The first rule whose
`when:` holds wins.** A rule with no `when:` always matches, so it has to be
last; anything after it is refused rather than left unreachable.

| Key | Takes |
|---|---|
| `when` | A string: the condition. Omit it to match always. |
| `icon` | An [SF Symbol](#sf-symbols) name, or `{asset: <name>}`. Replaces `app.icon`. |
| `tint` | A [tint](#tint). Replaces `app.tint`. |
| `dim` | `true` or `false`. Draws the status item dimmed. |
| `badge` | A string: an expression, rendered as text beside the icon. It is drawn on one line, so a line break becomes a space. |

One rule may set several of them — an `icon:` and `dim:` together, say.

A rule can also be an [outlet](#outlets), where a use's status rules land.

## `window`

One WebKit window, opened from a menu item. One per app, matching one status
item per app — which is why nothing names it.

```yaml
app: {name: dash, id: dev.example.dash, icon: tray, interval: 5s}

window:
  url: http://localhost:4747/
  title: dash                # defaults to app.name
  size: [1280, 860]          # width, height; defaults to [1024, 768]
  zoom: {min: 0.5, max: 2.0, step: 0.1}   # omit for no zoom controls

menu:
  - {text: Open Dashboard, window: open}
```

These are fixed when perch builds, before any poll has results, so neither `url`
nor `title` takes `{{ }}` holes.

Only `url` is required. It is an `http://` or `https://` URL, whose port, if it
names one, is 1 to 65535. The window opens at a zoom of 1.0 and Actual Size
returns to it, so `min` is at most 1 and `max` at least 1. `min` must be below `max`, so they
cannot both be 1.

Declaring a window also emits a main menu — App, File, Edit, View, Window, and
the status item's own menu mirrored under **Status**. Not optional: an
`.accessory` app owns no menu bar until it is `.regular`, and without the Edit
menu ⌘C does not work inside the window at all. ⌘Q closes the window; quitting
moves to ⌥⌘Q, because for a menu-bar-first app ⌘Q otherwise costs the status
item and its polling.

The mirrored menu is rebuilt from the last poll every time it opens, and brought
up to date when a poll lands while it is open, the same way the status menu is,
so the two cannot disagree about what is possible. It
leaves out each item's [`key:`](#indent-subtitle-and-key), which works only
while the status item's own menu is open.

What the window does is fixed, because each one is a trap:

| Behavior | Why |
|---|---|
| Close hides, never destroys | Reopening keeps scroll position and whatever was expanded |
| A reopen reloads only if the last load failed | Held open across a server restart the page is dead HTML; reloading every time throws away the state the row above buys. An HTTP status outside 200–299 is a failure; a navigation that was canceled, or became a download, is not, because the page before it is still there |
| Reload fetches the page being shown; a reopen after a failure loads `url` | Reload keeps you on the link you followed, and closing and reopening gets you out of a dead one |
| A load is always fresh, never `reload()` or the cache | `reload()` does nothing when the first navigation failed and left no history entry, and the cache can hold the error being retried |
| A link for a new tab or window opens in the default browser | There is one window, and following the link in it would lose the page. Only `http`, `https` and `mailto` links open, and only on a click, so a page cannot open tabs by itself |
| Presenting deminiaturizes first | `orderOut` does not clear the miniaturized flag, so a window hidden while minimized has no tile to come back from |
| The Dock icon follows the window | Raised before activating, or the activation lands on an app with no tile |

The frame is remembered across launches. Zoom is not — it resets to 1.0.

A Dock tile wants artwork: see [The Dock tile](#the-dock-tile).

## `menu`

A list of items, rebuilt from the last poll every time the menu opens, so the
menu never offers an action that cannot work.

If no item carries `quit: true` — counting submenus, items a [template](#use)
supplies, and items guarded by `when:` — perch ends the menu with a separator
and **Quit**. A status item has no Dock icon and no ⌘Q, so without one it could
only be closed from Activity Monitor. Write your own Quit item to change its
label, icon or place.

The bare items are `separator` and [`outlet`](#outlets) (or `outlet: <name>`).
Everything else is a mapping:

| Key | Takes |
|---|---|
| `text` | A string: the label. `{{ }}` holes interpolate expressions. |
| `field` | A string: the placeholder of a search field drawn in the menu. `{{ }}` holes interpolate expressions. See [`field`](#field). |
| `toggle` | A string: what the item's checkmark shows and a click flips — `worker.enabled`, or `!worker.enabled` to show it the other way round. It takes no action and no submenu. See [Start at login](#start-at-login). |
| `icon` | An [SF Symbol](#sf-symbols) name, `{symbol: <name>, fg: <color>, bg: <color>}` for a [colored symbol](#colored-symbols), or `{asset: <name>}`, drawn beside the label — perch marks it to show on macOS 27, which otherwise hides menu item images. `{{ }}` holes interpolate expressions, so an `each:` item can take its icon from `it`. A name that resolves to no symbol or file draws no icon. See [Icons](#icons). |
| `badges` | Colored pills beside the label: a list of `{text, fg, bg, at}`, or an expression naming one. See [Badges](#badges). |
| `size`, `weight` | The label's font size in points and its weight. See [Size and weight](#size-and-weight). |
| `indent`, `subtitle`, `key` | An indent level, a smaller second line, and a shortcut. See [Indent, subtitle and key](#indent-subtitle-and-key). |
| `header`, `separator`, `enabled` | Conditions: draw the item as a section header, draw a separator line before it (the item still shows), or override whether it is live. See [Headers, separators and enabled](#headers-separators-and-enabled). |
| `gutter` | `false` drops the checkmark column of the submenu this item opens. See [Gutter](#gutter). |
| `when` | A string: a condition. The item appears only when it holds. |
| `each` | A string: an expression naming a list. The item repeats, with `it` bound to each element. |
| `menu` | A list of items, written the same way. A submenu whose items are all guarded away is drawn as a plain label, so one `each:` can mix rows that open a submenu with rows that don't. |

A key that takes a string takes only a string, so quote a number or a boolean:
`text: "2026"`. The strings of a `run` are the exception. `when`, `each`, `header`, `separator` and `enabled` written with
no value are refused; leave the key out instead.

Then at most one action, which is what activating the item does. An action key
written with no value is refused; leave the key out for a label:

| Key | Takes |
|---|---|
| `run` | A list of strings: argv, never a shell. The command comes first and cannot be empty; only strings like `LANG=C`, which set variables for it, may come before it, each with a name ahead of its `=`, and one that starts with `/` is the command. An unquoted number or boolean is passed as written, `""` is an empty argument, and a null is refused. What a hole gives is one string whatever it holds: `["{{query}}", date]` runs what was typed, even `TZ=UTC`, and never sets a variable by it. In `["TZ={{query}}", date]` the `TZ=` is written, so it sets one. |
| `open` | A string: a URL, or a path with `~` expanded. One whose holes leave it empty opens nothing, and an alert says so. |
| `post` | A mapping of `url` (an `http://` or `https://` URL) and, optionally, `body` (any YAML, sent as JSON). Without a `body` the request carries none, and no content type. A 301 or 302 answer is a failure, since following one would drop the POST; 303, 307 and 308 are followed. |
| `agent` | A string, `<watch>.<verb>`: `worker.stop`, `daemon.agent.stop`, or `self.agent.stop` in a template. The watch is a `launchagent` watch; the verb is `start`, `stop`, `restart`, `enable` or `disable`. |
| `quit` | `true`. Ends the app. |
| `swift` | A string, `<Type>.<method>`: a static method in `menubar/Sources/`. |
| `window` | `open`, `close` or `reload`. Needs a [`window:`](#window) block. |

An item with a submenu takes no action: opening the submenu supersedes it, so it
could never run.

A separator with nothing beside it is dropped — leading, trailing, and every one
after the first in a run. Which items a poll leaves out is not knowable where
they are written, so guarding each separator by hand would mean repeating the
conditions of every item around it.

### Actions

Every action re-polls the watches as soon as it finishes, which is what makes a
Start item feel like it did something. A failure raises an alert naming what was
attempted.

What the build refuses of an action written out, the app refuses of one a hole
fills in: a `run:` left with no command, a `post:` URL whose port is over 65535,
a NUL character anywhere. It does nothing, and an alert says why.

A hole can also fill in a key of a `post:` body. When that gives one object the
same key twice, nothing is sent, and the alert names the key.

`run:` is a list rather than one string because a `{{ }}` hole would otherwise
decide how many arguments it becomes: splitting `onto kill {{it.id}}` on spaces
turns an id of `j1 extra` into two arguments. As a list, `"{{it.id}}"` is one
element whatever it holds.

`agent:` is the one action perch writes the command for: see
[LaunchAgents](#launchagents).

`swift:` calls hand-written Swift. It names a static method — dotted, so your
names cannot collide with the emitted ones. The types perch makes from your
watches and uses, and those a `window:` or a `hotkey` adds, all start with
`Perch`, so give yours in `menubar/Sources/`, which perch never reads, any other
start. No type there can take the name of one every app has, such as `Draw`,
`Watcher` or `Controller`, or of a Swift, Foundation or AppKit type that perch's
own Swift uses, such as `String` or `Data`, and none can be named `Swift`, which
hides the module those come from. perch emits the call without checking the
method exists; `swiftc` does that when the app is built, in the same module as
`menubar/Sources/*.swift`. So `perch build` alone will not catch a misspelled
method, but `run` and `install` will. It re-polls afterward like every other
action, and raises no alert on failure: there is no exit status to inspect.

This is the menu-side half of [hooking the app from
Sources/](#hooking-the-app-from-sources), which is otherwise launch-only.

### `each`

`each:` names a list. The item — and its submenu — is repeated once per
element, with `it` bound to that element.

```yaml
app: {name: fleet, id: dev.example.fleet.menubar, icon: rectangle.3.group, interval: 5s}

watch:
  fleet:
    run: [onto, top, --once, --json]
    json: true
    shape: {jobs: [{id: string, node: string, cmd: string}]}

menu:
  - each: fleet.data.jobs
    text: "{{it.node}} — {{it.cmd}}"
    menu:
      - {text: Logs, run: [onto, logs, "{{it.id}}"]}
      - {text: Kill, run: [onto, kill, "{{it.id}}"]}
```

[Jobs, with a submenu each](recipes/jobs.md) is the whole widget.

### `field`

`field:` draws a search field, with its value as the placeholder, or none for
`field: ""`. The first field in a menu, or in a submenu, takes the keyboard when
that menu opens. Enter fires the item's action with what was typed bound as
`query`, then closes the menu and re-polls like any other action. Enter on an
empty field does nothing, and the text is gone the next time the menu opens.
A poll that lands while the menu is open leaves the text alone, but clears it in
a field under an `each:` when no row's action is still the one it was typed for.
An action is another one when any value it reads besides `query` is, even one that
only some text would bring in.
A `swift:` action does not say what it does, so there the row is known by its
label, and the text is cleared when that is gone or another row gains or loses it.
An [`app.hotkey`](#hotkey) opens the menu straight into the first field.

```yaml
app: {name: finder, id: dev.example.finder.menubar, icon: magnifyingglass, interval: 1m}

menu:
  - field: Search GitHub
    open: "https://github.com/search?q={{query}}"
  - field: Find a job
    run: [onto, find, "{{query}}"]
```

The action is one of `run`, `open`, `post` or `swift`, and is required. A field
also takes `when` and `each`; inside `each`, `it` and `query` are both bound.
It takes no `text` (the placeholder is its label), no `icon` (the field draws a
magnifier), no submenu, and nothing that styles a label, such as `size` or
`indent`.

| Action | What `{{query}}` becomes |
|---|---|
| `open` | In a URL, percent-encoded, so `a&b c` arrives as one parameter. In a path, such as `~/Documents/{{query}}`, or as the start of the target, the text as typed. Other holes are left as they are. |
| `run` | The text as typed, as one argument. It is never a shell. |
| `post` | The text, escaped for the JSON string it sits in — as is every hole in a body. |
| `swift` | The method is called with it: `static func find(_ query: String)`. |

## Expressions

Every `when:`, every `badge:`, and every `{{ }}` hole outside a
[`watch`](#watch) is a
[CEL](https://github.com/google/cel-spec) expression. perch parses it at build
time and lowers it to a plain Swift expression.

**Nothing evaluates CEL at runtime.** No interpreter ships in the app, and an
expression perch cannot lower is a build error rather than a widget that shows
nothing.

The supported subset is field selection and indexing, int, double, string
and bool literals, `== != < <= > >=`, `&& || !`, `in`, the ternary `? :`, and
the functions `size()`, `has()`, `string()`, `startsWith()` and `contains()`.
Anything else is refused with the offending expression quoted. perch does not
claim to implement CEL; it claims to reject what it has not implemented.

What the typing settles:

- An `int` compared against a `double` is refused rather than quietly widened.
- `< <= > >=` order numbers and strings, never bools. Two untyped values order
  only when both are numbers or both are strings; any other pair compares false.
- An untyped value is compared with a declared one or a literal by kind: numbers
  by value, never rounded, so 2.6 is less than 3; strings with strings; bools
  with bools, for `==` and `!=` only. Any other pair is unequal and has no
  order: an untyped `"3"` is not equal to 3, and `true > 0` is false for an
  untyped `true`. `null` or a missing key reads as the other side's zero value:
  0, `""` or `false`.
- Both arms of a `? :` must have the same type. Two objects match only when they
  are the same declaration: `w.data.a` and `w.data.b` differ even with the same
  fields.
- `in` against a declared list requires the element type to match. Against an
  untyped list, it looks for a single value, not an object or a list: declared as
  one, the operand is refused, and untyped, it is never found.
- Strings compare and order by Unicode code point, in `in` as well: `é` written
  as one code point differs from `e` followed by a combining accent.
- A whole `double` is written as text without a decimal point, declared or not:
  `string(2.0)` is `2`.
- `size()` of a string counts Unicode code points.
- `startsWith()` and `contains()` take strings. Any other declared type is
  refused; convert it with `string()` first. An untyped value that is not a
  string never matches, on either side.
- Indexing a declared list past its end gives the element's zero value, the
  same as a field the output left out. Every declared list is empty until the
  first poll lands. An untyped index that is not a whole number gives the zero
  value too. An untyped value takes an int or a string index.
- `has()` on a field a shape declares is a build-time constant, because the
  shape has already said the field is there. On untyped data it asks whether the
  key is present, so a key holding `null` counts.
- An untyped key matches by code point, so `é` does not find a key written `e`
  with a combining accent. One object holding both spellings keeps only one.

There is no `null` literal, and no list, map or bytes literal either. Write
membership in a fixed set as `x == 'a' || x == 'b'`.

## Files in a consuming repo

```
menubar.yaml           authored
menubar/Generated/     emitted; committed, and replaced whole on every build
menubar/Sources/       hand-written Swift; perch never reads or writes it
menubar/templates/     authored; this repo's own templates, for use:
```

The directory boundary is the whole of the drift story: nothing outside
`Generated/` is ever overwritten, and nothing inside it is ever authored.
Ejecting is moving a file across that line and deleting the YAML that made it.
`menubar/` itself must be a directory: a build refuses one that is a link, since
the `Generated/` it leads to is another directory's. To share Swift between
repos, link only `menubar/Sources`.

Every file in `Generated/` is named `Perch….swift`, except `main.swift`. swiftc
takes no two files of one name, so give yours in `Sources/` any other.

Generated Swift is committed, so the repo builds without perch installed.

Builds of one project take turns: one started while another is still compiling
says so and waits for it. Ctrl-C while `Generated/` is being replaced takes
effect once it has been, and what a build killed outright leaves in `menubar/`,
in a directory named `.perch-build-` and a number, the next one clears away. One
that holds anything a build does not put there is yours, and stays.

### Hooking the app from `Sources/`

Everything in both directories compiles into one binary, so a hand-written file
can reach the emitted app. What it reaches is `Controller`, which declares
`NSApplicationDelegate` and implements none of its lifecycle methods — so an
extension supplies the witness and AppKit calls it:

```swift
// menubar/Sources/Alerts.swift
import AppKit

extension Controller {
    func applicationDidFinishLaunching(_ notification: Notification) {
        // your own timers, observers, notification center
    }
}
```

`applicationWillFinishLaunching`, `applicationDidFinishLaunching` and
`applicationWillTerminate` are reserved for you. perch will not start
implementing one: doing so would shadow yours with no error and no warning —
your file would still compile and simply stop running — so a test refuses it.

This is how a repo keeps behavior the schema deliberately refuses. Notification
delivery is the case it exists for: banners fire on a transition rather than on
a condition holding, and the cursor that makes them fire once is state no
`when:` can name.

The status item, the menu and the polling stay perch's. An extension that
redraws either is fighting a menu rebuilt from the last poll every time it
opens.

A menu item reaches hand-written code through [`swift:`](#actions).

## Icons

Three keys take an icon: [`app.icon`](#app), a [`status:`](#status) rule's
`icon`, and a [menu item's](#menu) `icon`. Each is an SF Symbol name or
`{asset: <name>}`, a picture you drew.

### SF Symbols

A bare name is an [SF Symbol](https://developer.apple.com/sf-symbols/), one of
the thousands of icons built into macOS. Apple's free SF Symbols app lists
them all by name. macOS draws a symbol as a template, tinted for the menu bar
or the menu it sits in and highlighted along with it, so a symbol has no color
of its own.

```yaml
app: {name: backup, id: dev.example.backup.menubar, icon: externaldrive, interval: 1m}

watch:
  disk:
    exists: /Volumes/Backup

status:
  - when: "!disk.ok"
    icon: externaldrive.badge.xmark

menu:
  - text: Backup disk mounted
    icon: checkmark.circle
    when: "disk.ok"
  - text: Backup disk missing
    icon: xmark.circle
    when: "!disk.ok"
  - separator
  - {text: Open the disk, icon: folder, open: /Volumes/Backup, when: "disk.ok"}
  - {text: Quit, icon: power, quit: true}
```

```state mounted
disk: true
```

```state missing
disk: false
```

perch does not check a symbol's name. The app asks macOS for it when it draws,
and a name macOS does not know draws nothing: an empty status item, or a menu
item with no icon. Each macOS release adds symbols, so a name from a newer
release draws nothing on an older one.

SF Symbols may only be used in apps for Apple's platforms, so the previews on
this site draw a look-alike from [Lucide](https://lucide.dev), an open-source
set, in place of each one. The app draws Apple's.

A menu item's icon may hold `{{ }}` holes, so an item repeated with `each:` can
pick its icon from `it`:

```yaml
app: {name: sites, id: dev.example.sites.menubar, icon: network, interval: 1m}

watch:
  sites:
    run: [sitecheck, --json]
    json: true
    shape:
      sites: [{name: string, up: bool}]

menu:
  - each: sites.data.sites
    text: "{{it.name}}"
    icon: "{{it.up ? 'checkmark.circle' : 'xmark.circle'}}"
```

```state one down
sites:
  out:
    sites:
      - {name: example.com, up: true}
      - {name: docs.example.com, up: false}
```

The holes are compiled like every other expression; what they produce is a
name, looked up when the menu is drawn. The status item takes no holes, because
a name that resolved to nothing would leave it blank.

### Colored symbols

A menu item's symbol can carry its own colors: `fg` draws the symbol, `bg` a
rounded patch behind it. Each is `#rrggbb` or a system color, and takes `{{ }}`
holes, so an `each:` row can color itself from its element. With only `bg`, the
symbol is drawn in white or black, whichever reads on it; a color that resolves
to nothing is left out, and both left out is the usual template. The status item
takes [`tint`](#tint) instead.

```yaml
app: {name: repos, id: dev.example.repos.menubar, icon: folder, interval: 5s}

watch:
  repos:
    run: [repos, --json]
    json: true
    shape:
      repos: [{name: string, icon: string, fg: string, bg: string}]

menu:
  - each: repos.data.repos
    text: "{{it.name}}"
    icon: {symbol: "{{it.icon}}", fg: "{{it.fg}}", bg: "{{it.bg}}"}
```

```state two repos
repos:
  out:
    repos:
      - {name: perch, icon: shippingbox, fg: "", bg: teal}
      - {name: emilia, icon: terminal, fg: "#1f9e80", bg: ""}
```

### Badges

`badges:` sets small colored pills beside a menu item's label: a state, a
port, a count. Each badge is `{text, symbol, fg, bg, at, plain}`. `symbol` is an SF
Symbol drawn before the text, inside the pill, the height of its capitals.
`fg` and `bg` take colors the way a [colored symbol](#colored-symbols) does,
and with only `bg` the text and symbol are white or black, whichever reads on
it; with no `bg` the pill is an outline. A pill is one line: a line break in its
text is drawn as a space.
`at: start` puts a badge before the label, and the default, `end`, after it. A
badge with neither text nor a symbol macOS knows is not drawn, so one row can
show a port and the next, with none, does not.

`plain: true` draws a badge as part of the label's own text instead of a
pill: at the label's size and on its baseline, in `fg` or, without one, the
gray macOS gives secondary text, with digits of one width so a changing number
does not shift its row. A plain badge has no pill, so it takes no `bg`.

Written as a list, each field takes `{{ }}` holes. An `at` without one has to be
`start` or `end`, or the build fails; one that a hole or an expression fills in is
`end` when it gives neither. `plain` is `true`, `false`, or one hole holding a
condition, `plain: "{{it.compact}}"`, and may then sit beside a `bg`, which is
not drawn while the condition holds:

```yaml
app: {name: servers, id: dev.example.servers.menubar, icon: network, interval: 5s}

watch:
  servers:
    run: [servers, --json]
    json: true
    shape:
      servers: [{name: string, state: string, port: string, live: bool}]

menu:
  - each: servers.data.servers
    text: "{{it.name}}"
    badges:
      - {text: "{{it.state}}", bg: "{{it.live ? 'green' : 'red'}}"}
      - {text: "{{it.port}}", symbol: network, bg: gray}
```

```state two servers
servers:
  out:
    servers:
      - {name: web, state: running, port: ":5173", live: true}
      - {name: docs, state: exited, port: "", live: false}
```

Written as an expression, it names a list whose elements carry the same
fields, so the data decides how many badges a row gets and what they say. A
declared shape may leave out any field but `text`, which is a `string`, a number
(`int` or `double`) or `any`; `symbol`, `fg`, `bg` and `at` are each a `string`
or `any`:

```yaml
app: {name: servers, id: dev.example.servers.menubar, icon: network, interval: 5s}

watch:
  servers:
    run: [servers, --json]
    json: true
    shape:
      servers: [{name: string, badges: [{text: string, bg: string}]}]

menu:
  - each: servers.data.servers
    text: "{{it.name}}"
    badges: it.badges
```

```state from the data
servers:
  out:
    servers:
      - {name: web, badges: [{text: running, bg: green}, {text: ":5173", bg: gray}]}
      - {name: docs, badges: [{text: exited, bg: red}]}
```

The badges are drawn into the item's own title, so a badged item highlights,
opens its submenu and takes the keyboard like any other. An item may leave out
`text:` and show only its icon and badges, but one that acts has to show
something: with a blank `text:` and no icon, badges or subtitle it is refused, and
one whose holes give it nothing to show after a poll is left out of the menu until
they do. An `agent:` or `toggle:` item that leaves `text:` out has its default
label. A `field:` item takes no badges.

### Size and weight

`size:` sets an item's font size in points, from 6 to 32; the menu's own is
13. Its badges grow with it. It takes a number, or an expression giving one,
where 0 or less leaves the item at the menu's size and any other result outside
the range is brought to its nearest end. `weight:` takes `ultralight`, `thin`,
`light`, `regular`, `medium`, `semibold`, `bold`, `heavy` or `black`, with
`{{ }}` holes; a name that resolves to nothing is regular.

### Indent, subtitle and key

`indent:` is a level from 0 to 15, or an expression giving one, whose result
outside the range is brought to its nearest end. `subtitle:` is a smaller second
line under the label, with `{{ }}` holes, on macOS 14.4 and later. A label with
`badges:`, `size:` or `weight:` shows one only on macOS 15 and later. Where a
subtitle does not show, the rest of the item does.

`key:` is a shortcut while the menu is open, spelled like
[`hotkey`](#hotkey): `cmd+r`, `cmd+left`, `f1`. Its letter, digit or punctuation
mark is the character typed, as in any Mac menu, so it follows the keyboard
layout: `cmd+z` is the key that types a Z, where a `hotkey` is the key in the US
Z's place. Only an item with an action
or a `toggle:` takes one, and not an `each:` item or anything in its submenu,
where every row would share it. None may be the app's own `hotkey`, which would
take it; on a layout where the two are one key, the app runs without the hotkey. Two items of one menu cannot share a shortcut
either, a use's items included, unless one has a `when:` or `enabled:`, or is an
`agent:` or `toggle:` item, which perch shows only when it can work.

### Headers, separators and enabled

Each is a condition, or `true` or `false`, so one `each:` can make some of its
rows headers and start a group at each one:

- `header:` draws the item as a section header, macOS 14's small bold label.
  `header: true` takes no action or submenu. A condition may sit beside
  either, and on the rows where it holds the action or submenu is dropped,
  so one `each:` can draw headings and the rows under them. A header takes no
  `key:` or `toggle:`; `header: false` is no header, and sits beside either.
- `separator:` draws a separator line before its own item, which still shows
  below it: it adds a line, it does not turn the item into one. On an
  `each:`, the first row it draws takes none, so the `each:` decides only the lines between
  its rows and the separators written around it decide its edges. Like any
  separator, one at the top of a menu or next to another is dropped.
- `enabled:` says whether the item is live. Without it, an item that acts or
  opens a submenu is live and one that does neither is grayed out.

```yaml
app: {name: repos, id: dev.example.repos.menubar, icon: folder, interval: 5s}

watch:
  rows:
    run: [repos, --json]
    json: true
    shape:
      rows: [{text: string, header: bool, note: string}]

menu:
  - each: rows.data.rows
    text: "{{it.text}}"
    header: it.header
    separator: it.header
    indent: "it.header ? 0 : 1"
    subtitle: "{{it.note}}"
  - separator
  - {text: Reload, key: cmd+r, run: [repos, --reload]}
```

```state two repos
rows:
  out:
    rows:
      - {text: perch, header: true, note: ""}
      - {text: dev server, header: false, note: ":5173"}
      - {text: emilia, header: true, note: ""}
      - {text: daemon, header: false, note: "pid 4821"}
```

### Gutter

macOS keeps a column at the left of a menu for checkmarks. `gutter: false`
drops it, so the rows sit left: on `app:` for the top-level menu, or on an item
for the submenu it opens. A `toggle:` item draws its checkmark in that column,
so one in a menu without a gutter is refused. An icon has no column on macOS 27:
it moves only its own row's label over, with a gutter or without.

### Icon assets

An asset is artwork you drew. macOS does not tint it, so it keeps its colors —
which is the point when the icon says something a symbol cannot, such as how
full something is.

Put `.png` files in `menubar/Icons` beside your spec and name one without its
extension. An asset name is letters, digits, dashes and underscores:

```yaml
app: {name: onto, id: dev.onto.menubar, icon: {asset: o-0}, interval: 5s}
watch:
  fleet:
    run: [onto, top, --json]
    json: true
    shape: {nodes: [{up: bool}]}
status:
  - when: "!fleet.ok"
    icon: {asset: o-problem}
  - icon: {asset: o-4}
```

Every `.png` in that directory is copied into the bundle, and `perch build`
refuses a spec naming one that is not there or is not a PNG — otherwise the app
installs and runs with no image at all, which reads as the poller failing. A
menu item's icon with `{{ }}` holes is the exception: its name is known only
once the app has polled, so nothing checks it, and one that names no file draws
no icon. Holes are refused in `app.icon` and `status:`, where that would leave
the status item blank.

A directory there is skipped even if its name ends in `.png`, unless the spec
names it, which is refused. Whether or not the spec names them, `perch build`
also refuses a `.png` that is neither a file nor a directory, such as a pipe, and
two whose names differ only in case: most Mac volumes would keep only one of the
two in the app.

Artwork is scaled, its aspect kept, to the menu bar's thickness less 5pt (19pt
on a 24pt bar, and never under 12pt), or to 16pt beside a menu item. Ship a PNG
at least twice that tall so it stays sharp on a Retina display. Where an icon
has to read against both a light and a dark menu bar, add `<name>~dark.png`
beside `<name>.png` and the app picks by what the icon is drawn on, a dark
[tinted menu](#tint) included.

### Tint

`tint` puts a color on the status item, so that one app can be told apart from
the others in a crowded menu bar. `app.tint` sets it, and a [`status:`](#status)
rule's `tint` replaces it while the rule holds — a red dot while something is
down, say. A color by itself draws a small dot on the icon's corner:

```yaml
app: {name: wall, id: dev.example.wall.menubar, icon: rectangle.stack, interval: 5s, tint: teal}
```

A mapping picks the style:

| Key | Takes |
|---|---|
| `color` | Required. `#rrggbb`, `#rrggbbaa`, or one of macOS's system colors: `red`, `orange`, `yellow`, `green`, `mint`, `teal`, `cyan`, `blue`, `indigo`, `purple`, `pink`, `brown`, `gray`. A system color shifts to suit a light or a dark menu bar; a hex color is the same on both. |
| `style` | `dot` (the default), `glyph`, `accent`, or `chip`. |
| `size` | A dot's size: `small` (the default), `medium`, or `large`. |
| `corner` | Where a dot sits: `bottom-right` (the default), `bottom-left`, `top-right`, or `top-left`. |
| `wrap` | What a chip covers: `icon` (the default), or `all` to put the badge on the patch too. |
| `menu` | `true` tints the dropdown's glass too, submenus included, in the same color and opacity. At 60% or more the menu's text takes the chip's white or black. macOS has no API for this; perch reaches the menu's glass by a private window class name, so a macOS that changes it shows an untinted menu, not a broken one. |
| `opacity` | The color's opacity, from 0 to 1, or a CEL expression giving one — so how strong the color is can say something, as a chip that fades while nothing is waiting does. Replaces the chip's 35%. In a `glyph` or an `accent` it runs from the menu bar's text color at 0 to the color itself at 1, so a faint one still shows the icon. A `#rrggbbaa` color and `opacity` cannot both be given. |

| Style | Draws | On artwork |
|---|---|---|
| `dot` | The icon as usual, with a dot of the color on one corner. | Yes |
| `glyph` | The whole symbol in the color, its secondary parts fainter. | No |
| `accent` | The symbol's secondary part in the color, the rest as usual. A symbol drawn in one part shows no color at all. | No |
| `chip` | The icon on a rounded patch of the color, at 35% unless `opacity` or `#rrggbbaa` says otherwise. At 60% or more the patch hides the bar, so the icon and badge are drawn in white or black, whichever reads on the color, rather than in the bar's own text color. While the menu is open the patch turns clear for the pill macOS draws behind an open item, keeping the icon where it was. | Yes |

Here the color says which environment a deploy tool points at, and each
environment gets a different style:

```yaml
app:
  name: deploy
  id: dev.example.deploy.menubar
  icon: arrow.up.circle
  interval: 30s
  tint: {color: green, style: glyph}
watch:
  target:
    run: [deploy, target]
status:
  - when: "!target.ok"
    tint: {color: "#eeb48d", size: medium, corner: top-right}
  - when: 'target.out == "staging"'
    tint: {color: orange, style: accent}
  - when: 'target.out == "prod"'
    tint: {color: red, style: chip}
menu:
  - text: "Deploying to {{target.out}}"
    when: target.ok
```

```state dev
target:
  out: dev
```

```state staging
target:
  out: staging
```

```state prod
target:
  out: prod
```

```state unset
target:
  code: 1
```

Here the chip carries the count, and its opacity says whether there is one:

```yaml
app: {name: inbox, id: dev.example.inbox.menubar, icon: tray, interval: 30s}
watch:
  unread:
    run: [inbox, count]
status:
  - tint: {color: purple, style: chip, wrap: all, menu: true, opacity: 'unread.out == "0" ? 0.15 : 0.5'}
    badge: 'unread.out == "0" ? "" : unread.out'
```

```state empty
unread:
  out: "0"
```

```state waiting
unread:
  out: "4"
```

Whoever runs the app can change the color of `app.tint` without touching
menubar.yaml, by setting `tint` in the app's own preferences — the plist named
after `app.id` in `~/Library/Preferences`:

```sh
defaults write dev.example.wall.menubar tint '#5e2ca5'   # or a system color: indigo
defaults delete dev.example.wall.menubar tint             # back to menubar.yaml's
```

The running app picks it up at its next poll. It replaces the color only — the
style, opacity and the rest stay as written — and only the app's tint: a status
rule's color says something, so it still wins while its rule holds. A value
that is neither `#rrggbb` nor a system color is ignored.

A tinted icon is drawn in color rather than as a template, so macOS no longer
adapts it to the menu bar. The parts of a symbol that are not tinted are drawn
in the menu bar's text color, so they still read on a light or a dark bar.
`glyph` at full opacity keeps nothing in that color, so a pale color in that
style can all but vanish on a light bar. `glyph` and `accent` recolor a symbol's parts, which
artwork does not have, so perch refuses either one on an `{asset:}` icon.

An app whose status item is hand-written Swift can draw the same tint with
PerchKit, a Swift package library at the root of this repository built from the
same source as a generated app's icon code:

```swift
// Package.swift
.package(path: "../perch"),
.executableTarget(name: "Brent", dependencies: [.product(name: "PerchKit", package: "perch")]),
```

```swift
import PerchKit

item.button?.image = NSImage(systemSymbolName: "figure.run.square.stack", accessibilityDescription: nil)
item.perchTint(color: "#116C80", style: .chip, menu: true)
```

`perchTint` takes the options above, with the same defaults, and tints whatever
image and title the button holds, so set those first; call it again after
changing them, or with `color: nil` to clear the tint and have the button back
as you set it. A chip with `wrap: .all` draws the title on its patch and hides
the button's own. A count passed as `badge:` is shown in place of the title, and
`badge: ""` shows neither. A chip's patch turns clear while the menu is open, the
tint follows the inactive menu bar, and the `tint` preference replaces the
color, read from the app's own defaults.

### The Dock tile

`menubar/Icons` is the artwork for the status item and menu items. A [`window:`](#window) app also
takes a Dock tile while its window is open, and that wants a different file:
`menubar/AppIcon.png`, one square PNG. `perch install` renders it into the ten
sizes macOS asks for and names it in the bundle. The largest of those is
1024×1024, so that is the size to export: another square size is scaled, and a
smaller one looks softer. There is no key for it — the file being there is what
turns it on.

Without one the tile is the generic blank application icon.
