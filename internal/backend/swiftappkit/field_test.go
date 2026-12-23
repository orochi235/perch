package swiftappkit

import (
	"os/exec"
	"strings"
	"testing"
)

// fieldProbe drives a FieldItem without opening a menu: what Enter hands on,
// and what the URL encoder makes of text a person might type.
const fieldProbe = `
import AppKit

var got: [String] = []
let item = FieldItem(placeholder: "Search", id: ["search"]) { got.append($0) }
print("placeholder=\(item.field.placeholderString ?? "")")
for text in ["", "   ", "a&b c"] {
    item.field.stringValue = text
    item.enter()
}
print("submitted=\(got)")
print("encoded=\(Act.urlQuery("a&b c+d#e=é/?"))")
print("json=\(Act.jsonEscaped("say \"hi\" \\ é\n\u{1}"))")

let menu = NSMenu()
Draw.menu([.field("Find", id: ["find"], { q in .open("x:" + q) })], into: menu, repoll: {})
print("drawn=\(menu.items.first is FieldItem)")
`

func TestFieldItemHandsOnTextAndEncodesIt(t *testing.T) {
	bin := buildProbe(t, fieldProbe)
	out, err := exec.Command(bin).CombinedOutput()
	if err != nil {
		t.Fatalf("the probe died: %v\n%s", err, out)
	}
	want := "placeholder=Search\n" +
		`submitted=["a&b c"]` + "\n" +
		"encoded=a%26b%20c%2Bd%23e%3D%C3%A9%2F%3F\n" +
		`json=say \"hi\" \\ é\n\u0001` + "\n" +
		"drawn=true\n"
	if string(out) != want {
		t.Errorf("got\n%s\nwant\n%s", out, want)
	}
}

// refreshProbe redraws a menu as a poll does while it is open, with text typed
// into a field at the top and one in a submenu whose title counts something.
const refreshProbe = `
import AppKit

var ran: [String] = []
func nodes(_ poll: Int) -> [MenuNode] {
    let find = { (name: String) in
        MenuNode.field("Find", id: [name], { q in .swift({ ran.append("\(name)\(poll):\(q)") }) })
    }
    var out: [MenuNode] = [.item("poll \(poll)", nil), .field("Search", id: ["top"], { q in .swift({ ran.append("top\(poll):\(q)") }) })]
    if poll == 1 { out.append(.submenu("web", [find("web")])) }
    out.append(.submenu("docs", [.item("row \(poll)", nil), find("docs")]))
    out.append(.submenu("Jobs (\(poll))", [.field("Grep", id: ["jobs"], { q in .swift({ ran.append("jobs\(poll):\(q)") }) })]))
    out.append(.item("last \(poll)", nil))
    if poll == 2 { out.insert(.separator, at: 1) }
    return out
}
func item(_ title: String, _ menu: NSMenu) -> NSMenuItem { menu.items.first { $0.title == title }! }
func field(_ item: NSMenuItem) -> FieldItem { item.submenu!.items.compactMap { $0 as? FieldItem }[0] }

let menu = NSMenu()
Draw.menu(nodes(1), into: menu, repoll: {})
let top = item("Search", menu) as! FieldItem
let web = field(item("web", menu)), docs = field(item("docs", menu)), jobs = field(item("Jobs (1)", menu))
top.field.stringValue = "a"
web.field.stringValue = "b"
docs.field.stringValue = "c"
jobs.field.stringValue = "d"

Draw.refresh(nodes(2), into: menu, repoll: {})
print(menu.items.map { $0.isSeparatorItem ? "-" : $0.title }.joined(separator: ", "))
print(item("docs", menu).submenu!.items.map { $0.title }.joined(separator: ", "))
print("kept=\(item("Search", menu) === top) \(field(item("docs", menu)) === docs) \(field(item("Jobs (2)", menu)) === jobs)")
for f in [top, docs, jobs] { f.enter() }
print(ran.joined(separator: " "))

Draw.menu(nodes(2), into: menu, repoll: {})
print("reopened=[\((item("Search", menu) as! FieldItem).field.stringValue)]")

func claims() -> String { menu.items.map { "\($0.title):\(($0 as! FieldItem).takesFocus)" }.joined(separator: " ") }
func named(_ names: [String]) -> [MenuNode] { names.map { .field($0, id: [$0], { _ in .swift({}) }) } }
Draw.menu(named(["a", "b"]), into: menu, repoll: {})
Draw.refresh(named(["new", "a", "b"]), into: menu, repoll: {})
print(claims())
Draw.refresh(named(["new", "b"]), into: menu, repoll: {})
print(claims())
`

const identityProbe = `
import AppKit

func find(_ placeholder: String, _ id: String..., then name: String) -> MenuNode {
    .field(placeholder, id: id, { q in .swift({ print("  \(name) ran \(q)") }) })
}
func all(_ menu: NSMenu) -> [FieldItem] {
    menu.items.flatMap { ($0 as? FieldItem).map { [$0] } ?? $0.submenu.map(all) ?? [] }
}
func poll(_ what: String, _ before: [MenuNode], _ after: [MenuNode]) {
    let menu = NSMenu()
    Draw.menu(before, into: menu, repoll: {})
    for (i, item) in all(menu).enumerated() { item.field.stringValue = "text\(i)" }
    Draw.refresh(after, into: menu, repoll: {})
    print(what, all(menu).map { "\($0.title)|\($0.field.placeholderString!)" })
    all(menu).forEach { $0.enter() }
}
func both(_ what: String, _ before: [MenuNode], _ after: [MenuNode]) {
    poll(what, before, after)
    poll(what + ", in a submenu", [.submenu("More", before)], [.submenu("More", after)])
}
both("counting", [find("1 job", "a", then: "old")], [find("2 jobs", "a", then: "new")])
both("one goes", [find("Search", "a", then: "a"), find("Search", "b", then: "b")], [find("Search", "b", then: "b")])
both("one replaces", [find("Search", "a", then: "a")], [find("Search", "b", then: "b")])
func rows(_ names: String...) -> [MenuNode] { names.map { find($0, "a", $0, then: $0) } }
both("a row goes", rows("web", "docs"), rows("docs", "api"))
both("a twin goes", rows("web", "web", "docs"), rows("web", "docs"))
func menus(_ names: String...) -> [MenuNode] { names.map { .submenu($0, [find("Grep", "a", $0, then: $0)]) } }
poll("a submenu row goes", menus("web", "docs"), menus("docs", "api"))
`

// What is typed stays with the field it was typed in, whatever that field's
// placeholder says now, and never moves to another field's action.
func TestTypedTextStaysWithItsField(t *testing.T) {
	out, err := exec.Command(buildProbe(t, identityProbe)).CombinedOutput()
	if err != nil {
		t.Fatalf("the probe died: %v\n%s", err, out)
	}
	want := `counting ["2 jobs|2 jobs"]
  new ran text0
counting, in a submenu ["2 jobs|2 jobs"]
  new ran text0
one goes ["Search|Search"]
  b ran text1
one goes, in a submenu ["Search|Search"]
  b ran text1
one replaces ["Search|Search"]
one replaces, in a submenu ["Search|Search"]
a row goes ["docs|docs", "api|api"]
  docs ran text1
a row goes, in a submenu ["docs|docs", "api|api"]
  docs ran text1
a twin goes ["web|web", "docs|docs"]
  docs ran text2
a twin goes, in a submenu ["web|web", "docs|docs"]
  docs ran text2
a submenu row goes ["Grep|Grep", "Grep|Grep"]
  docs ran text1
`
	if string(out) != want {
		t.Errorf("got\n%s\nwant\n%s", out, want)
	}
}

// Rows of an each: write one field, so each row's label tells them apart.
func TestAFieldInAnEachIsKnownByItsRows(t *testing.T) {
	r := emit(t, `
app: {name: w, id: dev.example.w, icon: gear, interval: 5s}
watch: {w: {run: [x], json: true, shape: {jobs: [{name: string}], n: int}}}
menu:
  - each: w.data.jobs
    text: "{{it.name}}"
    menu: [{text: "Files ({{w.data.n}})", menu: [{field: "Search {{w.data.n}}", run: [x, "{{query}}"]}]}]
`)["PerchRender.swift"]
	if want := `id: ["query4", "\(it1.name)"], {`; !strings.Contains(r, want) {
		t.Errorf("Render.swift lacks %s\n%s", want, r)
	}
}

// One field at a time takes the keyboard, and one a poll brings does not take it
// from the field that has it.
func TestAPollLeavesTypedTextInAnOpenMenu(t *testing.T) {
	out, err := exec.Command(buildProbe(t, refreshProbe)).CombinedOutput()
	if err != nil {
		t.Fatalf("the probe died: %v\n%s", err, out)
	}
	want := `poll 2, -, Search, docs, Jobs (2), last 2
row 2, Find
kept=true true true
top2:a docs2:c jobs2:d
reopened=[]
new:false a:true b:false
new:true b:false
`
	if string(out) != want {
		t.Errorf("got\n%s\nwant\n%s", out, want)
	}
}

// fieldFocusProbe opens a real status item menu and checks the field took the
// keyboard: a field you must click first is not a search bar. A long label
// widens the menu past the field's own width, which the field should fill.
// It types no keys,
// which would need Accessibility; it asks AppKit who holds focus, then edits
// through the field editor that focus implies.
const fieldFocusProbe = `
import AppKit

let app = NSApplication.shared
app.setActivationPolicy(.accessory)
let status = NSStatusBar.system.statusItem(withLength: NSStatusItem.variableLength)
status.button?.title = "probe"
let menu = NSMenu()
Draw.menu([
    .field("Search", id: ["Search"], { q in .swift({ print("submitted=\(q)"); exit(0) }) }),
    .item("A label long enough to make the menu much wider than a search field", nil),
    .field("Second", id: ["Second"], { _ in .swift({}) }),
    .submenu("More", [.field("Inner", id: ["Inner"], { _ in .swift({}) }), .field("Inner second", id: ["Inner second"], { _ in .swift({}) })]),
], into: menu, repoll: {})
status.menu = menu

let check = Timer(timeInterval: 0.5, repeats: false) { _ in
    let field = (menu.items[0] as! FieldItem).field
    let editor = field.currentEditor()
    let inner = menu.items[3].submenu!.items
    print("claims=\(([menu.items[0], menu.items[2]] + inner).map { ($0 as! FieldItem).takesFocus })")
    print("focused=\(editor != nil && field.window?.firstResponder === editor)")
    let host = field.superview!
    print("fills=\(host.frame.width > 400 && field.frame.maxX == host.bounds.maxX - 14)")
    editor?.insertText("a&b c")
    field.sendAction(field.action, to: field.target)
}
RunLoop.main.add(check, forMode: .common)
let timeout = Timer(timeInterval: 10, repeats: false) { _ in print("timeout"); exit(1) }
RunLoop.main.add(timeout, forMode: .common)
DispatchQueue.main.async { status.button?.performClick(nil) }
app.run()
`

// With several fields, the first in the menu has the keyboard, and the first in
// a submenu takes it there.
func TestFieldTakesFocusWhenTheMenuOpens(t *testing.T) {
	requireAqua(t)
	requireScreen(t)
	bin := buildProbe(t, fieldFocusProbe)
	out, _ := exec.Command(bin).CombinedOutput()
	if want := "claims=[true, false, true, false]\nfocused=true\nfills=true\nsubmitted=a&b c\n"; string(out) != want {
		t.Errorf("got\n%s\nwant\n%s", out, want)
	}
}

const fieldDoc = `
app: {name: w, id: dev.example.w, icon: gear, interval: 5s, hotkey: cmd+shift+space}
watch:
  fleet:
    run: [onto, top, --json]
    json: true
    shape: {jobs: [{id: string, node: string}]}
menu:
  - field: Search GitHub
    open: "https://github.com/search?q={{query}}"
  - field: Find job
    run: [onto, find, "{{query}}"]
  - each: fleet.data.jobs
    field: "Grep {{it.node}}"
    post: {url: "http://localhost/{{it.id}}", body: {q: "{{query}}"}}
  - {text: Quit, quit: true}
`

func TestFieldLowersToAClosureOverTheText(t *testing.T) {
	r := emit(t, fieldDoc)["PerchRender.swift"]
	for _, want := range []string{
		`.field("Search GitHub", id: ["query1"], { query1 in .open("https://github.com/search?q=\(Act.urlQuery(query1))") })`,
		`.field("Find job", id: ["query2"], { query2 in .run(["onto", "find", "\(query2)"]) })`,
		`.field("Grep \(`,
	} {
		if !strings.Contains(r, want) {
			t.Errorf("Render.swift lacks %s\n%s", want, r)
		}
	}
}

func TestAFieldWithNoPlaceholderIsStillAField(t *testing.T) {
	r := emit(t, `
app: {name: w, id: dev.example.w, icon: gear, interval: 5s}
menu: [{field: "", run: [onto, find, "{{query}}"]}]
`)["PerchRender.swift"]
	if want := `.field("", id: ["query1"], { query1 in .run(["onto", "find", "\(query1)"]) })`; !strings.Contains(r, want) {
		t.Errorf("Render.swift lacks %s\n%s", want, r)
	}
}
