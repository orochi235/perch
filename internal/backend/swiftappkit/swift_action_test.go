package swiftappkit

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/orochi235/perch/v2/internal/spec"
)

const swiftActionDoc = `
app: {name: w, id: dev.example.w, icon: gear, interval: 5s}
menu:
  - {text: Prefs, swift: Dash.showPreferences}
  - {text: Quit, quit: true}
`

func TestSwiftActionLowersToACall(t *testing.T) {
	files := emit(t, swiftActionDoc)
	for _, want := range []string{".swift(hook1)", "private let hook1: () -> Void = { Swift.MainActor.assumeIsolated { () -> Void in Dash.showPreferences() } }\n"} {
		if !strings.Contains(files["PerchRender.swift"], want) {
			t.Errorf("Render.swift lacks %q:\n%s", want, files["PerchRender.swift"])
		}
	}
}

// The point of the dotted path: perch cannot typecheck the target, swiftc can.
// This compiles the emitted call beside the file a consumer would write.
func TestSwiftActionCompilesAgainstHandWrittenSources(t *testing.T) {
	compileWithHand(t, swiftActionDoc, `import AppKit

enum Dash {
    static func showPreferences() {
        NSLog("hand-written")
    }
}
`)
}

const swiftFieldDoc = `
app: {name: w, id: dev.example.w, icon: gear, interval: 5s}
menu:
  - {field: Find, swift: Dash.find}
`

func TestSwiftActionInAFieldTakesTheText(t *testing.T) {
	r := emit(t, swiftFieldDoc)["PerchRender.swift"]
	for _, want := range []string{".swift({ hook1(query1) })", "private let hook1: (String) -> Void = { text in Swift.MainActor.assumeIsolated { () -> Void in Dash.find(text) } }\n"} {
		if !strings.Contains(r, want) {
			t.Errorf("Render.swift lacks %q:\n%s", want, r)
		}
	}
	compileWithHand(t, swiftFieldDoc, `import AppKit

enum Dash {
    static func find(_ query: String) {
        NSLog("%@", query)
    }
}
`)
}

// A watch, a shape and a use would each take the name of a type an action names,
// wherever in the file that action is.
func TestEmittedTypesLeaveAnActionsTypeAlone(t *testing.T) {
	compileWithHand(t, `
app:
  name: w
  id: dev.example.w
  icon: gear
  interval: 5s
  quit: [{confirm: Quit now, buttons: [{text: Save, swift: PerchAgentUse.save}]}]
watch:
  jobs: {run: [x], json: true, shape: {n: int}}
  w: {run: [x], json: true, shape: {String: string}}
use:
  agent: {service: {label: dev.example.agent}}
menu:
  - {text: "{{jobs.data.n}} {{w.data.String}}", swift: PerchJobsResult.show}
  - {text: More, menu: [{text: Data, swift: PerchJobsData.show}, {text: Plain, swift: PerchPlainString.show}]}
`, `
enum PerchJobsResult { static func show() {} }
enum PerchJobsData { static func show() {} }
enum PerchPlainString { static func show() {} }
enum PerchAgentUse { static func save() {} }
`)
}

// Sources/ holds more than the types actions name, and perch reads none of it.
func TestEmittedTypesLeaveOtherHandWrittenTypesAlone(t *testing.T) {
	compileWithHand(t, `
app: {name: w, id: dev.example.w, icon: gear, interval: 5s}
watch:
  jobs: {run: [x], json: true, shape: {n: int}}
  dispatch: {run: [x], json: true, shape: {n: int}}
use:
  agent: {service: {label: dev.example.agent}}
menu:
  - {text: "{{jobs.data.n}} {{dispatch.data.n}}", swift: Exporter.show}
`, `
import Dispatch

struct JobsData { var rows: [Int] = [] }
struct JobsResult { var data = JobsData() }
struct AgentUse {}
enum Exporter {
    static func show() { _ = (DispatchData.empty.count, JobsResult().data.rows) }
}
`)
}

// The functions that build the menu and the quit prompt have names of their own,
// which a type of the author's may share.
func TestAnActionsTypeMayHaveTheNameOfAnEmittedLocal(t *testing.T) {
	compileWithHand(t, `
app:
  name: w
  id: dev.example.w
  icon: gear
  interval: 5s
  quit: [{confirm: Quit now, buttons: [{text: Save, swift: results.save}, {text: Reload, swift: menu.reload}]}]
menu:
  - {text: Reload, swift: menu.reload}
  - {text: More, menu: [{text: Show, swift: sub1.show}, {text: Hook, swift: hook1.run}]}
  - {field: Find, swift: query2.find}
  - {field: Find again, swift: menu.find}
`, `
enum menu { static func reload() {}; static func find(_ text: String) {} }
enum results { static func save() {} }
enum sub1 { static func show() {} }
enum hook1 { static func run() {} }
enum query2 { static func find(_ text: String) {} }
`)
}

// A window and a hotkey each bring types of their own, and main.swift has globals,
// none of which an author can know to avoid.
func TestAnActionsTypeMayHaveTheNameOfAFeature(t *testing.T) {
	compileWithHand(t, `
app: {name: w, id: dev.example.w, icon: gear, interval: 5s, hotkey: cmd+shift+space}
window: {url: "http://localhost:4747/", zoom: {min: 0.5, max: 2, step: 0.1}}
menu:
  - {text: Reload, swift: app.reload}
  - {text: Reset, swift: controller.reset}
  - {text: Configure, swift: Hotkey.configure}
  - {text: Show, swift: WebWindow.show}
  - {text: More, swift: MainMenu.more}
`, `
enum app { static func reload() {} }
enum controller { static func reset() {} }
enum Hotkey { static func configure() {} }
enum WebWindow { static func show() {} }
enum MainMenu { static func more() {} }
struct MenuMirror {}
struct ZoomConfig {}
protocol WindowActions {}
`)
}

// Swift's own protocols are no names of perch's, so an author may take them: what
// perch means by each is Swift's, in the runtime every app has, in a window's, and
// in both kinds of shape. A field may be named Swift all the same.
func TestAnActionsTypeMayHaveTheNameOfASwiftProtocol(t *testing.T) {
	doc, hand := "app: {name: w, id: dev.example.w, icon: gear, interval: 5s}\nmenu:\n", ""
	for _, name := range []string{"Decoder", "CodingKey", "Decodable", "Equatable", "Hashable", "Error"} {
		doc += "  - {text: Show, swift: " + name + ".show}\n"
		hand += "enum " + name + " { static func show() {} }\n"
	}
	for name, more := range map[string]string{
		"plain":             "",
		"window and shapes": "window: {url: \"http://localhost:4747/\"}\nwatch: {w: {run: [x], json: true, shape: {n: int, Swift: string, empty: {}}}}\n",
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			compileWithHand(t, doc+more, hand)
		})
	}
}

// The actor each call is made on is Swift's, whatever the author's type is named.
func TestAnActionsTypeMayBeNamedMainActor(t *testing.T) {
	compileWithHand(t, `
app:
  name: w
  id: dev.example.w
  icon: gear
  interval: 5s
  quit: [{confirm: Quit now, buttons: [{text: Save, swift: MainActor.refresh}]}]
menu:
  - {text: Refresh, swift: MainActor.refresh}
  - {field: Find, swift: MainActor.find}
`, "enum MainActor { static func refresh() {}; static func find(_ query: String) {} }\n")
}

// Any static method that Type.method() calls will do: one with more parameters,
// each with a default, one on the main actor, one that returns a value nobody
// has to use, and one whose names Swift takes only in backticks.
func TestSwiftActionTakesAnyMethodACallReaches(t *testing.T) {
	compileWithHand(t, `
app:
  name: w
  id: dev.example.w
  icon: gear
  interval: 5s
  quit: [{confirm: Quit now, buttons: [{text: Save, swift: Dash.refresh}, {text: Repeat, swift: default.repeat}]}]
menu:
  - {text: Refresh, swift: Dash.refresh}
  - {text: Repeat, swift: default.repeat}
  - {text: Show, swift: Dash.show}
  - {text: Count, swift: Dash.count}
  - {field: Find, swift: Dash.find}
  - {field: In, swift: default.in}
  - {field: Text, swift: text.find}
`, `
enum Dash {
    static func refresh(force: Bool = false) {}
    @MainActor static func show() {}
    @discardableResult static func count() -> Int { 1 }
    @MainActor static func find(_ query: String, exact: Bool = false) {}
}
enum `+"`default`"+` {
    static func `+"`repeat`"+`() {}
    static func `+"`in`"+`(_ query: String) {}
}
enum text { static func find(_ query: String) {} }
`)
}

// A preview draws the menu and never clicks it, and a docs page has no Sources/
// to compile, so its Swift must not name the author's.
func TestAPreviewCompilesWithoutHandWrittenSources(t *testing.T) {
	swiftc, err := exec.LookPath("swiftc")
	if err != nil {
		t.Skip("swiftc not on PATH")
	}
	s, err := spec.Parse([]byte(`
app:
  name: w
  id: dev.example.w
  icon: gear
  interval: 5s
  quit: [{confirm: Quit now, buttons: [{text: Save, swift: Dash.save}]}]
menu:
  - {field: Find, swift: Dash.find}
  - {text: Prefs, swift: Dash.showPreferences}
  - {text: Quit, quit: true}
`))
	if err != nil {
		t.Fatal(err)
	}
	files, err := New().EmitPreview(s)
	if err != nil {
		t.Fatal(err)
	}
	typecheck(t, swiftc, files)
}

// compileWithHand typechecks what doc emits beside hand, as Dash.swift.
func compileWithHand(t *testing.T, doc, hand string) {
	t.Helper()
	swiftc, err := exec.LookPath("swiftc")
	if err != nil {
		t.Skip("swiftc not on PATH")
	}
	s, err := spec.Parse([]byte(doc))
	if err != nil {
		t.Fatalf("spec.Parse: %v", err)
	}
	files, err := New().Emit(s)
	if err != nil {
		t.Fatalf("Emit: %v", err)
	}
	dir := t.TempDir()
	var paths []string
	for _, f := range files {
		p := filepath.Join(dir, f.Name)
		if err := os.WriteFile(p, f.Body, 0o644); err != nil {
			t.Fatal(err)
		}
		paths = append(paths, p)
	}
	path := filepath.Join(dir, "Dash.swift")
	if err := os.WriteFile(path, []byte(hand), 0o644); err != nil {
		t.Fatal(err)
	}
	paths = append(paths, path)
	out, err := exec.Command(swiftc, append([]string{"-typecheck"}, paths...)...).CombinedOutput()
	if err != nil {
		t.Fatalf("emitted swift: action does not compile against a hand-written target: %v\n%s", err, out)
	}
}

const toggleDoc = `
app: {name: w, id: dev.example.w, icon: gear, interval: 5s}
watch:
  worker: {launchagent: dev.example.worker}
menu:
  - toggle: "!worker.enabled"
`

// A negated toggle draws its checkmark inverted but flips the same field, so a
// click on a checked "Don't Start at Login" enables the job.
func TestANegatedToggleShowsInvertedAndFlipsTheField(t *testing.T) {
	r := emit(t, toggleDoc)["PerchRender.swift"]
	want := `.toggle("Don't Start at Login", on: !(results.worker.enabled), .agent(label: "dev.example.worker", plist: "~/Library/LaunchAgents/dev.example.worker.plist", verb: results.worker.enabled ? .disable : .enable), origin: .once(1))`
	if !strings.Contains(r, want) {
		t.Errorf("Render.swift does not emit\n%s\n%s", want, r)
	}
	compileWithHand(t, toggleDoc, "")
}
