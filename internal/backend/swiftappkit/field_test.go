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
let item = FieldItem(placeholder: "Search", origin: .once(1), make: { q in .swift({ got.append(q) }) }, reads: nil, repoll: {})
print("placeholder=\(item.field.placeholderString ?? "")")
for text in ["", "   ", "a&b c"] {
    item.field.stringValue = text
    item.enter()
}
print("submitted=\(got)")
print("encoded=\(Act.urlQuery("a&b c+d#e=é/?"))")
for base in ["https://x/", "~/Docs/", "/a:b/", ""] { print("after \(base)=\(Act.urlQuery("a b", after: base))") }
print("json=\(Act.jsonEscaped("say \"hi\" \\ é\n\u{1}"))")

let menu = NSMenu()
Draw.menu([.field("Find", { q in .open("x:" + q) }, reads: [], origin: .once(1))], into: menu, repoll: {})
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
		"after https://x/=a%20b\nafter ~/Docs/=a b\nafter /a:b/=a b\nafter =a b\n" +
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
    let find = { (name: String, n: Int) in
        MenuNode.field("Find", { q in .swift({ ran.append("\(name)\(poll):\(q)") }) }, reads: nil, origin: .once(n))
    }
    var out: [MenuNode] = [.item("poll \(poll)", nil), .field("Search", { q in .swift({ ran.append("top\(poll):\(q)") }) }, reads: nil, origin: .once(1))]
    if poll == 1 { out.append(.submenu("web", [find("web", 3)], origin: .once(2))) }
    out.append(.submenu("docs", [.item("row \(poll)", nil), find("docs", 5)], origin: .once(4)))
    out.append(.submenu("Jobs (\(poll))", [.field("Grep", { q in .swift({ ran.append("jobs\(poll):\(q)") }) }, reads: nil, origin: .once(7))], origin: .once(6)))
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
func named(_ names: [String]) -> [MenuNode] { names.map { .field($0, { _ in .swift({}) }, reads: nil, origin: .once(Int($0.utf8.first!))) } }
Draw.menu(named(["a", "b"]), into: menu, repoll: {})
Draw.refresh(named(["new", "a", "b"]), into: menu, repoll: {})
print(claims())

func more(_ inner: [MenuNode]) -> [MenuNode] { [.submenu("More", inner, origin: .once(1))] }
var subs: [String] = []
func poll(_ inner: [MenuNode], open: Bool = false) {
    Draw.refresh(more(inner), into: menu, repoll: {})
    let sub = menu.items[0].submenu!
    if !open { sub.delegate!.menuWillOpen!(sub) }
    subs.append(sub.items.compactMap { ($0 as? FieldItem).map { "\($0.title):\($0.takesFocus)" } }.joined(separator: " "))
    if !open { sub.delegate!.menuDidClose!(sub) }
}
let deep = MenuNode.submenu("Deep", named(["z"]), origin: .once(2))
Draw.menu(more(named(["b"])), into: menu, repoll: {})
poll(named(["b"]))
poll(named(["a", "b"]))
poll(named(["c"]))
poll(named(["c"]) + [deep])
poll(named(["d"]) + [deep])
poll(named(["e", "d"]) + [deep], open: true)
print(subs.joined(separator: "\n"))
`

const identityProbe = `
import AppKit

func find(_ placeholder: String, _ origin: Origin, then name: String) -> MenuNode {
    .field(placeholder, { q in .swift({ print("  \(name) ran \(q)") }) }, reads: nil, origin: origin)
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
    poll(what + ", in a submenu", [.submenu("More", before, origin: .once(9))], [.submenu("More", after, origin: .once(9))])
}
both("counting", [find("1 job", .once(1), then: "old")], [find("2 jobs", .once(1), then: "new")])
both("one goes", [find("Search", .once(1), then: "a"), find("Search", .once(2), then: "b")], [find("Search", .once(2), then: "b")])
both("one replaces", [find("Search", .once(1), then: "a")], [find("Search", .once(2), then: "b")])
func rows(_ names: String...) -> [MenuNode] { names.map { find($0, .each(1, rows: [$0]), then: $0) } }
both("a row goes", rows("web", "docs"), rows("docs", "api"))
both("a twin goes", rows("web", "web", "docs"), rows("web", "docs"))
func menus(_ names: String...) -> [MenuNode] { menus(1, names) }
func menus(_ poll: Int, _ names: [String]) -> [MenuNode] {
    names.map { .submenu($0, [find("Grep \(poll)", .each(2, rows: [$0]), then: $0)], origin: .each(1, rows: [$0])) }
}
poll("a submenu row goes", menus("web", "docs"), menus("docs", "api"))
poll("a submenu row counts", menus(1, ["web", "docs"]), menus(2, ["docs", "web"]))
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
a submenu row goes ["Grep 1|Grep 1", "Grep 1|Grep 1"]
  docs ran text1
a submenu row counts ["Grep 2|Grep 2", "Grep 2|Grep 2"]
  docs ran text1
  web ran text0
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
	if want := `}, reads: [], origin: .each(3, rows: ["\(it1.name)"]))`; !strings.Contains(r, want) {
		t.Errorf("Render.swift lacks %s\n%s", want, r)
	}
}

// One field at a time takes the keyboard, the first there as its menu opens, and
// one a poll brings to an open menu does not take it from the field that has it.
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
b:true
a:true b:false
c:true
c:true
d:true
e:false d:false
`
	if string(out) != want {
		t.Errorf("got\n%s\nwant\n%s", out, want)
	}
}

// rowsProbe polls a menu whose rows change what they read, come, go and move,
// with text in their fields: what it prints is where the text went. The menu says
// a row is highlighted, as one is whose submenu is open, and counts the rows taken
// out of it.
const rowsProbe = `
import AppKit

final class Watched: NSMenu {
    var lit: NSMenuItem?
    var removed: [NSMenuItem] = []
    override var highlightedItem: NSMenuItem? { lit }
    override func removeItem(_ item: NSMenuItem) {
        removed.append(item)
        super.removeItem(item)
    }
}
var menu = Watched()
func draw(_ nodes: [MenuNode]) { menu = Watched(); Draw.menu(nodes, into: menu, repoll: {}) }
func poll(_ nodes: [MenuNode]) { Draw.refresh(nodes, into: menu, repoll: {}) }
func fields(_ menu: NSMenu) -> [FieldItem] {
    menu.items.flatMap { ($0 as? FieldItem).map { [$0] } ?? $0.submenu.map(fields) ?? [] }
}
func type() { for f in fields(menu) { f.field.stringValue = f.reads!.last! } }
func texts() -> String {
    menu.items.map { item in
        let held = (item as? FieldItem).map { [$0] } ?? item.submenu.map(fields) ?? []
        return "\(item.title)[\(held.map(\.field.stringValue).joined(separator: ","))]"
    }.joined(separator: " ")
}
func find(_ name: String, _ origin: Origin, _ does: String) -> MenuNode { .field(name, { q in .run(["find", q, does]) }, reads: [does], origin: origin) }
func rows(_ ids: [String]) -> [MenuNode] { ids.map { find("Filter", .each(1, rows: ["Filter"]), $0) } }
func jobs(_ named: [(String, String)]) -> [MenuNode] {
    named.map { .submenu($0.0, [find("Filter", .each(2, rows: [$0.0]), $0.1)], origin: .each(1, rows: [$0.0])) }
}

draw([find("1 job", .once(1), "a")]); type()
poll([find("2 jobs", .once(1), "b")])
print("counting:", texts(), (menu.items[0] as! FieldItem).field.placeholderString!)

func counted(_ n: Int) -> [MenuNode] {
    [.submenu("Web (\(n))", [find("Find", .once(2), "web")], origin: .once(1)),
     .submenu("Docs (\(n))", [find("Find", .once(4), "docs")], origin: .once(3))]
}
draw(counted(1)); type()
poll(Array(counted(2).reversed()))
print("titles:", texts())

draw(rows(["a", "b"])); type(); poll(rows(["new", "a", "b"])); print("arrives:", texts())
draw(rows(["a", "b"])); type(); poll(rows(["b"])); print("leaves:", texts())
draw(rows(["a"])); type(); poll(rows(["b"])); print("swapped:", texts())
draw(rows(["a", "b", "c"])); type(); poll(rows(["c", "a", "b"])); print("reordered:", texts())

draw(jobs([("web", "w"), ("docs", "d")])); type()
menu.lit = menu.items[0]
let lit = menu.items[0], open = lit.submenu!
poll(jobs([("docs", "d"), ("web", "w")]))
print("submenus:", texts(), menu.items[1] === lit && lit.submenu === open, menu.removed.contains { $0 === lit })
draw(jobs([("web 1", "w"), ("docs 1", "d")])); type(); poll(jobs([("docs 2", "d"), ("web 2", "w")])); print("retitled:", texts())
draw(jobs([("web", "w"), ("web", "x")])); type(); poll(jobs([("web", "x")])); print("alike:", texts())
draw(jobs([("web", "w")])); type(); poll(jobs([("web", "x")])); print("other job:", texts())
draw(jobs([("web", "w"), ("web", "x")])); type()
let right = menu.items[1]
poll(jobs([("web", "x"), ("web", "w")]))
print("alike swap:", texts(), menu.items[0] === right)

// Every project searches everything too, which says nothing of which it is.
func projects(_ named: [(String, String)]) -> [MenuNode] {
    named.map { .submenu($0.0, [find("All", .each(2, rows: [$0.0]), "all"), find("Here", .each(3, rows: [$0.0]), $0.1)], origin: .each(1, rows: [$0.0])) }
}
draw(projects([("web 1", "w"), ("docs 1", "d")])); type()
poll(projects([("docs 2", "d"), ("web 2", "w")]))
print("shared field:", texts())

// Two spellings of one character are two ids, and two titles.
let one = "\u{e9}", two = "e\u{301}"
func spelled() -> [Int] { menu.items.map { ($0 as! FieldItem).field.stringValue.utf8.count } }
draw(rows([one, two])); type(); poll(rows([two, one])); print("spellings swap:", spelled())
draw(rows([one, two])); type(); poll(rows([two])); print("one goes:", spelled())
draw(rows([one])); type(); poll(rows([two])); print("respelled:", spelled())

func acts(_ ids: [String]) -> [MenuNode] { ids.map { .submenu($0, [.item("Kill \($0)", .run(["kill", $0]))], origin: .each(1, rows: [$0])) } }
draw(acts(["a", "b"]))
let sub = menu.items[1].submenu!
poll(acts(["new", "a", "b"]))
print("actions:", menu.items[2].submenu === sub, sub.items.map(\.title), menu.removed.count)
draw(acts([one, two]))
let second = menu.items[1]
poll(acts([two]))
print("titles respelled:", menu.items[0] === second)
draw(acts(["a", "a"]))
let twins = menu.items
poll(acts(["a"]))
print("alike acts, one goes:", twins.contains(menu.items[0]))

func files(_ n: Int) -> [MenuNode] {
    [.submenu("web", [.submenu("Files (\(n))", [find("Find", .each(3, rows: ["web"]), "\(n)")], origin: .each(2, rows: ["web"]))],
              origin: .each(1, rows: ["web"]))]
}
draw(files(1)); type()
let inner = menu.items[0].submenu!.items[0]
poll(files(2))
print("counted inside:", texts(), menu.items[0].submenu!.items[0] === inner, inner.title)

// The project is known by its field, and what is in it by its label as of the last poll.
func project(_ title: String, _ deploys: Int) -> [MenuNode] {
    [.submenu(title, [find("Find", .each(2, rows: [title]), "p"),
                      .submenu("Deploy (\(deploys))", [.item("Go", .quit)], origin: .each(3, rows: [title]))],
              origin: .each(1, rows: [title]))]
}
draw(project("Web 1", 1))
let deploy = menu.items[0].submenu!.items[1]
poll(project("Web 2", 1))
poll(project("Web 2", 2))
print("retitled around:", menu.items[0].submenu!.items[1] === deploy, deploy.title)

// A person's place in the menu is a highlighted action, and Enter must do what it did.
func act(_ title: String, _ argv: [String], _ origin: Origin, _ look: Look = Look()) -> MenuNode { .item(title, .run(argv), look: look, origin: origin) }
func lit(_ what: String, _ before: [MenuNode], _ at: Int, _ after: [MenuNode], now: Int) {
    draw(before)
    let old = menu.items[at]
    menu.lit = old
    poll(after)
    print(what, menu.items[now] === old, menu.removed.contains { $0 === old }, menu.items[now].title)
}
let reload = Origin.once(1)
lit("lit, counted:", [act("Reload (1)", ["r"], reload)], 0, [act("Reload (2)", ["r"], reload)], now: 0)
lit("lit, below another:", [act("Reload", ["r"], reload)], 0, [act("New", ["n"], .once(2)), .separator, act("Reload", ["r"], reload)], now: 2)
func kills(_ ids: [String]) -> [MenuNode] { ids.map { act("Kill", ["kill", $0], .each(1, rows: ["Kill"])) } }
lit("lit, moved:", kills(["1", "2", "3"]), 0, kills(["3", "2", "1"]), now: 2)
lit("lit, one goes:", kills(["1", "2"]), 1, kills(["2"]), now: 0)
lit("lit, another job:", kills(["1"]), 0, kills(["2"]), now: 0)
lit("lit twin:", kills(["1", "1"]), 1, kills(["1"]), now: 0)
lit("lit, no longer acts:", [act("Go", ["g"], reload)], 0, [.item("Go", nil)], now: 0)
func hook(_ labels: [String]) -> [MenuNode] { labels.map { .item($0, .swift({}), origin: .each(1, rows: [$0])) } }
lit("lit hook:", hook(["a", "b"]), 1, hook(["b", "c"]), now: 0)
lit("lit hook's twin goes:", hook(["a", "a"]), 1, hook(["a"]), now: 0)
draw([act("Go", ["old"], reload, Look(weight: "bold", key: KeyCombo(key: "g", modifiers: [.command, .shift]))),
      .toggle("At Login", on: true, .run(["off"]), look: Look(indent: 2), origin: .once(2))])
let was = menu.items
poll([act("Go", ["false"], reload), .toggle("At Login", on: false, .run(["on"]), origin: .once(2))])
print("cleared:", menu.items == was, menu.items[0].keyEquivalent.isEmpty, menu.items[0].attributedTitle == nil, menu.items[1].indentationLevel, menu.items[1].state == .off)
Act.alert = { command, _ in print("ran", command) }
_ = menu.items[0].target!.perform(menu.items[0].action)
RunLoop.main.run(until: Date().addingTimeInterval(1))

// Text is for an action, wherever a poll puts that.
func sites(_ named: [(String, String, String?)]) -> [MenuNode] {
    named.map { title, does, also in
        .submenu(title, [find("Project", .each(2, rows: [title]), does)] + (also.map { [find("Site", .each(3, rows: [title]), $0)] } ?? []),
                 origin: .each(1, rows: [title]))
    }
}
draw([find("Web", .each(1, rows: ["Web"]), "s"), find("Docs", .each(1, rows: ["Docs"]), "s")])
let docs = menu.items[1] as! FieldItem
docs.field.stringValue = "typed"
poll([find("All", .each(1, rows: ["All"]), "s")])
print("merged:", texts(), menu.items[0] === docs)
let cafes = [one, two].map { find("Caf" + $0, .each(1, rows: ["Row"]), "s") }
draw([cafes[0]]); type(); poll([cafes[1]]); poll(cafes)
print("respelled, then a twin:", fields(menu).map(\.field.stringValue))
draw(sites([("Web", "a", "b")])); type()
poll([.submenu("X", [find("Project", .each(2, rows: ["X"]), "a")], origin: .each(1, rows: ["X"])),
      .submenu("Y", [find("Site", .each(3, rows: ["Y"]), "b")], origin: .each(1, rows: ["Y"]))])
print("split:", texts())
draw(sites([("Web", "a", "s"), ("Docs", "b", "t")])); type()
poll(sites([("Web 2", "a", "t"), ("Docs 2", "b", "s")]))
print("exchanged:", texts())
func grouped(_ named: [(String, [String])]) -> [MenuNode] {
    named.map { title, ids in
        .submenu(title, [find("Project", .each(2, rows: [title]), title)] + ids.map { find("Job", .each(3, rows: [title, $0]), $0) },
                 origin: .each(1, rows: [title]))
    }
}
draw(grouped([("A", ["41", "42"]), ("B", ["43"])])); type()
let stay = menu.items
poll(grouped([("A", ["41"]), ("B", ["42", "43"])]))
print("moved:", texts(), menu.items == stay)
draw(grouped([("A", ["41"]), ("B", ["42", "43"])])); type(); poll(grouped([("A", ["42", "41"]), ("B", ["43"])])); print("moved back:", texts())

// A closure hides what it does, so a twin that comes or goes anywhere tells.
func hooked(_ named: [(String, Bool)]) -> [MenuNode] {
    named.map { id, has in
        .submenu("Same", [find("Project", .each(2, rows: ["Same"]), id)]
            + (has ? [.field("Search", { _ in .swift({}) }, reads: nil, origin: .each(3, rows: ["Same"]))] : []), origin: .each(1, rows: ["Same"]))
    }
}
for (name, before, after) in [("goes", true, false), ("arrives", false, true), ("stays", true, true)] {
    draw(hooked([("a", true), ("b", before)]))
    (menu.items[0].submenu!.items[1] as! FieldItem).field.stringValue = "typed"
    poll(hooked([("a", true), ("b", after)]))
    print("a twin elsewhere \(name):", texts())
}
`

// A row keeps its place on screen and its typed text through a poll, whatever it
// comes to say, and no row's text ends up on another's action.
func TestAPollKeepsEachRowItsOwn(t *testing.T) {
	out, err := exec.Command(buildProbe(t, rowsProbe)).CombinedOutput()
	if err != nil {
		t.Fatalf("the probe died: %v\n%s", err, out)
	}
	want := `counting: 2 jobs[a] 2 jobs
titles: Docs (2)[docs] Web (2)[web]
arrives: Filter[] Filter[a] Filter[b]
leaves: Filter[b]
swapped: Filter[]
reordered: Filter[c] Filter[a] Filter[b]
submenus: docs[d] web[w] true false
retitled: docs 2[d] web 2[w]
alike: web[x]
other job: web[]
alike swap: web[x] web[w] true
shared field: docs 2[all,d] web 2[all,w]
spellings swap: [3, 2]
one goes: [3]
respelled: [0]
actions: true ["Kill b"] 0
titles respelled: true
alike acts, one goes: false
counted inside: web[] true Files (2)
retitled around: true Deploy (2)
lit, counted: true false Reload (2)
lit, below another: true false Reload
lit, moved: true false Kill
lit, one goes: true false Kill
lit, another job: false true Kill
lit twin: true false Kill
lit, no longer acts: false true Go
lit hook: true false b
lit hook's twin goes: false true a
cleared: true true true 0 true
ran false
merged: All[typed] true
respelled, then a twin: ["", "s"]
split: X[a] Y[b]
exchanged: Web 2[a,t] Docs 2[b,s]
moved: A[A,41] B[B,42,43] true
moved back: A[A,42,41] B[B,43]
a twin elsewhere goes: Same[,] Same[]
a twin elsewhere arrives: Same[,] Same[,]
a twin elsewhere stays: Same[,typed] Same[,]
`
	if string(out) != want {
		t.Errorf("got\n%s\nwant\n%s", out, want)
	}
}

// inUseProbe polls a menu while the field one submenu holds has the keyboard, as one
// has whose submenu is open. The window that gives it that is never shown.
const inUseProbe = `
import AppKit

NSApplication.shared.setActivationPolicy(.prohibited)
let window = NSWindow(contentRect: NSRect(x: 0, y: 0, width: 300, height: 60), styleMask: .titled, backing: .buffered, defer: false)
func find(_ name: String, _ number: Int, _ title: String, _ does: String) -> MenuNode {
    .field(name, { .run(["find", $0, does]) }, reads: [does], origin: .each(number, rows: [title]))
}
func menus(_ named: [(String, String, [String])]) -> [MenuNode] {
    named.map { title, project, ids in
        .submenu(title, [find("Project", 2, title, project)] + ids.map { find("Job", 3, title, $0) }, origin: .each(1, rows: [title]))
    }
}
func poll(_ what: String, _ before: [MenuNode], use: (Int, Int), _ after: [MenuNode], now: (Int, Int)) {
    let menu = NSMenu()
    Draw.menu(before, into: menu, repoll: {})
    let open = menu.items[use.0], item = open.submenu!.items[use.1] as! FieldItem
    window.contentView = item.view
    window.makeFirstResponder(item.field)
    item.field.currentEditor()!.insertText("typed")
    Draw.refresh(after, into: menu, repoll: {})
    let at = menu.items[now.0]
    print(what, at === open, at.submenu!.items[now.1] === item, item.field.stringValue, item.field.currentEditor() != nil, at.title)
}
poll("exchanged", menus([("Web", "a", ["s"]), ("Docs", "b", ["t"])]), use: (0, 0), menus([("Web 2", "a", ["t"]), ("Docs 2", "b", ["s"])]), now: (0, 0))
poll("moved", menus([("A", "a", ["41", "42"]), ("B", "b", ["43"])]), use: (0, 2), menus([("A", "a", ["41"]), ("B", "b", ["42", "43"])]), now: (1, 1))
poll("shared", menus([("A", "a", ["s"]), ("B", "b", ["s"])]), use: (1, 1), menus([("All", "c", ["s"])]), now: (0, 1))
`

// The submenu of the field being typed in is the one that stays open, wherever a
// poll puts that field's action.
func TestAPollKeepsTheSubmenuBeingTypedIn(t *testing.T) {
	requireAqua(t)
	out, err := exec.Command(buildProbe(t, inUseProbe)).CombinedOutput()
	if err != nil {
		t.Fatalf("the probe died: %v\n%s", err, out)
	}
	if want := "exchanged true true typed true Web 2\nmoved true true typed true B\nshared true true typed true All\n"; string(out) != want {
		t.Errorf("got\n%s\nwant\n%s", out, want)
	}
}

// inputsProbe polls one row away under a menu that repeats a field, for each
// watch the app has: the text typed for a may stay only where b does the same.
const inputsProbe = `
import AppKit

func results(_ row: String) -> Results {
    var r = Results()
    let out = RunOutcome(ok: true, code: 0, out: "{\"rows\": [\(row)]}", err: "")
    r.shaped = PerchShapedResult(out)
    r.loose = PerchLooseResult(out)
    return r
}
func texts(_ before: String, _ after: String) -> [String] {
    let menu = NSMenu()
    Draw.menu(renderMenu(results(before)), into: menu, repoll: {})
    let old = menu.items.compactMap { $0 as? FieldItem }
    for f in old { f.field.stringValue = "build" }
    Draw.refresh(renderMenu(results(after)), into: menu, repoll: {})
    return menu.items.compactMap { ($0 as? FieldItem)?.field.stringValue }
}
let a = #"{"id": "a", "n": 1, "tags": ["x"], "more": {"k": 1, "j": [true, null]}}"#
print("same", texts(a, #"{"more": {"j": [true, null], "k": 1}, "id": "a", "n": 1, "tags": ["x"], "unread": 2}"#))
print("id", texts(a, a.replacingOccurrences(of: #""a""#, with: #""b""#)))
print("n", texts(a, a.replacingOccurrences(of: #""n": 1"#, with: #""n": 2"#)))
print("tags", texts(a, a.replacingOccurrences(of: "x", with: "y")))
print("more", texts(a, a.replacingOccurrences(of: "true", with: "false")))
`

// Each action agrees for rows a and b on some text, and not on all of it.
func TestAFieldInAnEachIsKnownByAllItsActionReads(t *testing.T) {
	var menu strings.Builder
	for _, w := range []string{"shaped", "loose"} {
		for _, action := range []string{
			`run: [jobs, "{{query}}", "{{query == 'query' ? 'all' : string(it.id)}}"]`,
			`open: "https://x/{{query.size() > 5 ? string(it.n) : 'few'}}"`,
			`post: {url: "http://x/", body: {q: "{{query in it.tags}}"}}`,
			`run: [jobs, "{{query}}", "{{it.more[query]}}"]`,
		} {
			menu.WriteString("  - {each: " + w + ".data.rows, field: Find, " + action + "}\n")
		}
	}
	got := runEmitted(t, `
app: {name: w, id: dev.example.w, icon: gear, interval: 5s}
watch:
  shaped: {run: [x], json: true, shape: {rows: [{id: string, n: int, tags: [string], more: any}]}}
  loose: {run: [x], json: true}
menu:
`+menu.String(), inputsProbe)
	want := `same ["build", "build", "build", "build", "build", "build", "build", "build"]
id ["", "build", "build", "build", "", "build", "build", "build"]
n ["build", "", "build", "build", "build", "", "build", "build"]
tags ["build", "build", "", "build", "build", "build", "", "build"]
more ["build", "build", "build", "", "build", "build", "build", ""]
`
	if got != want {
		t.Errorf("got\n%s\nwant\n%s", got, want)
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
    .field("Search", { q in .swift({ print("submitted=\(q)"); exit(0) }) }, reads: nil, origin: .once(1)),
    .item("A label long enough to make the menu much wider than a search field", nil),
    .field("Second", { _ in .swift({}) }, reads: nil, origin: .once(2)),
    .submenu("More", [.field("Inner", { _ in .swift({}) }, reads: nil, origin: .once(4)), .field("Inner second", { _ in .swift({}) }, reads: nil, origin: .once(5))], origin: .once(3)),
], into: menu, repoll: {})
status.menu = menu

let check = Timer(timeInterval: 0.5, repeats: false) { _ in
    let field = (menu.items[0] as! FieldItem).field
    let editor = field.currentEditor()
    let more = menu.items[3].submenu!
    more.delegate!.menuWillOpen!(more)
    print("claims=\(([menu.items[0], menu.items[2]] + more.items).map { ($0 as! FieldItem).takesFocus })")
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

// With several fields, the first in the menu has the keyboard, its claim spent,
// and the first in a submenu takes it there.
func TestFieldTakesFocusWhenTheMenuOpens(t *testing.T) {
	requireAqua(t)
	requireScreen(t)
	bin := buildProbe(t, fieldFocusProbe)
	out, _ := exec.Command(bin).CombinedOutput()
	if want := "claims=[false, false, true, false]\nfocused=true\nfills=true\nsubmitted=a&b c\n"; string(out) != want {
		t.Errorf("got\n%s\nwant\n%s", out, want)
	}
}

// submenuFocusProbe opens a submenu of an open menu with the arrow keys, posted to
// the app itself, after a poll put a field in it ahead of the one it had. Its steps
// count from the menu opening, and it exits with menuClosed if the menu closes
// before the last of them.
const submenuFocusProbe = `
import AppKit

let app = NSApplication.shared
app.setActivationPolicy(.accessory)
let status = NSStatusBar.system.statusItem(withLength: NSStatusItem.variableLength)
status.button?.title = "probe"
let menu = NSMenu()
func field(_ name: String, _ n: Int) -> MenuNode { .field(name, { _ in .swift({}) }, reads: nil, origin: .once(n)) }
func more(_ inner: [MenuNode]) -> [MenuNode] { [.submenu("More", inner, origin: .once(1))] }
Draw.menu(more([field("Old", 2)]), into: menu, repoll: {})
status.menu = menu

func after(_ seconds: Double, _ body: @escaping () -> Void) {
    RunLoop.main.add(Timer(timeInterval: seconds, repeats: false) { _ in body() }, forMode: .common)
}
func press(_ code: UInt16, _ key: Int) {
    let text = String(UnicodeScalar(key)!)
    for type in [NSEvent.EventType.keyDown, .keyUp] {
        app.postEvent(NSEvent.keyEvent(with: type, location: .zero, modifierFlags: [.function, .numericPad],
            timestamp: ProcessInfo.processInfo.systemUptime, windowNumber: 0, context: nil, characters: text,
            charactersIgnoringModifiers: text, isARepeat: false, keyCode: code)!, atStart: false)
    }
}
func state() -> String {
    menu.items[0].submenu!.items.map { item in
        let f = (item as! FieldItem).field
        return "\(item.title):\(f.window != nil):\(f.currentEditor() != nil)"
    }.joined(separator: " ")
}
func when(_ ready: @escaping () -> Bool, _ body: @escaping () -> Void) {
    after(0.05) { if ready() { body() } else { when(ready, body) } }
}
func opened() {
    after(0.5) { Draw.refresh(more([field("New", 3), field("Old", 2)]), into: menu, repoll: {}) }
    after(1) {
        press(125, NSDownArrowFunctionKey)
        when({ menu.highlightedItem != nil }) {
            print("lit=\(menu.highlightedItem!.title)")
            // Sooner than about 0.2s after the highlight, the submenu opens without
            // its field getting the keyboard.
            after(0.5) { press(124, NSRightArrowFunctionKey) }
            when({ state().contains(":true:true") }) { after(0.5, polled) }
        }
    }
}
func polled() {
    print(state())
    let sub = menu.items[0].submenu!
    Draw.refresh(more([field("Newer", 4), field("New", 3), field("Old", 2)]) + [.item("x", nil)], into: menu, repoll: {})
    after(0.5) {
        print(state(), menu.items[0].submenu === sub)
        // AppKit says the menu closed only once it has faded.
        after(sub.items.contains { ($0 as! FieldItem).field.window != nil } ? 0 : 1) { exit(0) }
    }
}
let center = NotificationCenter.default
center.addObserver(forName: NSMenu.didBeginTrackingNotification, object: menu, queue: nil) { _ in opened() }
center.addObserver(forName: NSMenu.didEndTrackingNotification, object: menu, queue: nil) { _ in print("the menu closed"); exit(3) }
after(10) { print("timeout: lit=\(menu.highlightedItem?.title ?? "none") \(state())"); exit(1) }
DispatchQueue.main.async { status.button?.performClick(nil) }
app.run()
`

// menuClosed is submenuFocusProbe's exit code for a menu that closed under it.
const menuClosed = 3

// Anything else on the screen that takes focus closes the probe's menu, so a run
// that ends that way is tried again. One perch closes itself closes every time.
func TestASubmenusFirstFieldTakesTheKeyboard(t *testing.T) {
	requireScreen(t)
	bin := buildProbe(t, submenuFocusProbe)
	var out []byte
	for range 3 {
		cmd := exec.Command(bin)
		out, _ = cmd.CombinedOutput()
		if cmd.ProcessState.ExitCode() != menuClosed {
			break
		}
		t.Logf("the menu closed before the probe was done:\n%s", out)
	}
	if want := "lit=More\nNew:true:true Old:true:false\nNewer:true:false New:true:true Old:true:false true\n"; string(out) != want {
		t.Errorf("got\n%s\nwant\n%s", out, want)
	}
}

// litProbe opens a menu, highlights an action with the arrow keys, posted to the app
// itself, and polls twice: with the action as written, and as an item no poll knows.
const litProbe = `
import AppKit

let app = NSApplication.shared
app.setActivationPolicy(.accessory)
let status = NSStatusBar.system.statusItem(withLength: NSStatusItem.variableLength)
status.button?.title = "probe"
let menu = NSMenu()
func nodes(_ n: Int, _ origin: Origin?) -> [MenuNode] {
    (0..<n).map { .item("Row \($0)", nil) } + [.item("Reload (\(n))", .run(["true"]), look: Look(weight: n > 1 ? "bold" : ""), origin: origin), .item("Last", .quit, origin: .once(2))]
}
Draw.menu(nodes(1, .once(1)), into: menu, repoll: {})
status.menu = menu

func after(_ seconds: Double, _ body: @escaping () -> Void) {
    RunLoop.main.add(Timer(timeInterval: seconds, repeats: false) { _ in body() }, forMode: .common)
}
func down() {
    let text = String(UnicodeScalar(NSDownArrowFunctionKey)!)
    for type in [NSEvent.EventType.keyDown, .keyUp] {
        app.postEvent(NSEvent.keyEvent(with: type, location: .zero, modifierFlags: [.function, .numericPad],
            timestamp: ProcessInfo.processInfo.systemUptime, windowNumber: 0, context: nil, characters: text,
            charactersIgnoringModifiers: text, isARepeat: false, keyCode: 125)!, atStart: false)
    }
}
func lit() -> String { menu.highlightedItem?.title ?? "none" }
after(1) { down() }
after(1.5) { print("lit=\(lit())"); Draw.refresh(nodes(2, .once(1)), into: menu, repoll: {}) }
after(2) { print("polled=\(lit())"); Draw.refresh(nodes(3, nil), into: menu, repoll: {}) }
after(2.5) { print("replaced=\(lit())"); exit(0) }
after(10) { print("timeout"); exit(1) }
DispatchQueue.main.async { status.button?.performClick(nil) }
app.run()
`

// AppKit drops the highlight with the item that has it, and keeps it on one that
// changes where it is.
func TestAPollKeepsTheHighlightedAction(t *testing.T) {
	requireScreen(t)
	out, _ := exec.Command(buildProbe(t, litProbe)).CombinedOutput()
	if want := "lit=Reload (1)\npolled=Reload (2)\nreplaced=none\n"; string(out) != want {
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
		`.field("Search GitHub", { query1 in .open("https://github.com/search?q=\(Act.urlQuery(query1))") }, reads: [], origin: .once(1))`,
		`.field("Find job", { query2 in .run(["onto", "find", "\(query2)"]) }, reads: [], origin: .once(2))`,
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
	if want := `.field("", { query1 in .run(["onto", "find", "\(query1)"]) }, reads: [], origin: .once(1))`; !strings.Contains(r, want) {
		t.Errorf("Render.swift lacks %s\n%s", want, r)
	}
}

func TestAPostBodyPassesOnKeysWithAHole(t *testing.T) {
	doc := `
app: {name: w, id: dev.example.w, icon: gear, interval: 5s}
menu: [{field: Find, post: {url: "http://localhost/", body: {limit: 10, "{{query}}": 20}}}]
`
	r := emit(t, doc)["PerchRender.swift"]
	if want := `, keys: [["limit", "\(query1)"]])`; !strings.Contains(r, want) {
		t.Errorf("Render.swift lacks %s\n%s", want, r)
	}
	compileWithHand(t, doc, "")
}

const readsDoc = `
app: {name: w, id: dev.example.w, icon: gear, interval: 5s}
watch: {w: {run: [x], json: true, shape: {rows: [{name: string, site: string, any: any, local: bool, path: string}]}}}
menu:
  - each: w.data.rows
    field: "{{it.name}}"
    run: [search, "{{query == 'query' ? 'all' : it.site}}", "{{it.any[query]}}", "{{it.local ? it.path : query}}", "{{query}}"]
`

const readsProbe = `
import AppKit

let menu = NSMenu()
func rows(_ rows: String...) -> [MenuNode] {
    var results = Results()
    results.w = PerchWResult(RunOutcome(ok: true, code: 0, out: "{\"rows\":[" + rows.joined(separator: ",") + "]}", err: ""))
    return renderMenu(results)
}
// The rendered menu ends in Quit, which is no field.
func fields() -> [NSSearchField] { menu.items.compactMap { ($0 as? FieldItem)?.field } }
func poll(_ what: String, _ before: [MenuNode], _ after: [MenuNode]) {
    Draw.menu(before, into: menu, repoll: {})
    for (i, field) in fields().enumerated() { field.stringValue = "text\(i)" }
    Draw.refresh(after, into: menu, repoll: {})
    print(what, fields().map(\.stringValue))
}
let a = #"{"name":"n","site":"A","any":{"k":1,"l":[2,"x"]}}"#, b = #"{"name":"n","site":"B","any":{"k":1,"l":[2,"x"]}}"#
poll("another site", rows(a), rows(b))
poll("swapped", rows(a, b), rows(b, a))
poll("renamed", rows(a), rows(#"{"name":"m","site":"A","any":{"l":[2,"x"],"k":1}}"#))
poll("other data", rows(a), rows(#"{"name":"n","site":"A","any":{"k":2,"l":[2,"x"]}}"#))
func at(_ local: Bool, _ path: String) -> [MenuNode] { rows(#"{"name":"n","site":"A","any":{},"local":\#(local),"path":"\#(path)"}"#) }
poll("a path no text reaches", at(false, "p"), at(false, "q"))
poll("a path in use", at(true, "p"), at(true, "q"))
poll("now local", at(false, "p"), at(true, "p"))
`

// An action can use the typed text in a choice, so what it does with one text does
// not say what it does with another.
func TestTypedTextStaysWhereEveryTextWouldDoTheSame(t *testing.T) {
	want := `another site [""]
swapped ["text1", "text0"]
renamed ["text0"]
other data [""]
a path no text reaches ["text0"]
a path in use [""]
now local [""]
`
	if got := runEmitted(t, readsDoc, readsProbe); got != want {
		t.Errorf("got\n%s\nwant\n%s", got, want)
	}
}
