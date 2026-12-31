package swiftappkit

import (
	"os/exec"
	"testing"

	"github.com/orochi235/perch/v2/internal/backend"
)

// lookDoc wears every part of an item's look: a header and rows from one each:,
// an enabled: that overrides an action, a shortcut, and menus without a gutter.
const lookDoc = `
app: {name: looks, id: dev.example.looks.menubar, icon: circle, interval: 3s, gutter: false}
watch:
  m:
    run: [echo, "{}"]
    json: true
    shape:
      rows: [{text: string, header: bool, depth: int, note: string}]
menu:
  - each: m.data.rows
    text: "{{it.text}}"
    header: it.header
    indent: "it.header ? 0 : it.depth"
    weight: "{{it.header ? 'bold' : ''}}"
    subtitle: "{{it.note}}"
    size: "it.header ? 15 : 0"
    separator: it.header
    menu:
      - {text: Open, when: "!it.header", run: [echo, open]}
  - {text: Reload, key: cmd+r, enabled: "m.ok", run: [echo, reload]}
  - {text: Back, key: cmd+left, run: [echo, back]}
  - {text: Help, key: f1, run: [echo, help]}
  - {text: Inert but live, enabled: true}
  - text: More
    gutter: false
    menu:
      - {text: Inside, run: [echo, inside]}
  - {text: Quit, quit: true}
`

const badgeLinesProbe = `
import AppKit

for (text, plain) in [("Deploying\n2 pending", false), ("\r\nup\r\n\r\n3\r\n", false), ("\n\n", false), ("a\nb", true)] {
    let badges = [MenuBadge(text: text, plain: plain)]
    let menu = frame("s", Face(icon: .symbol("circle")), [.item("a", nil, look: Look(badges: badges))])["menu"] as! [[String: Any]]
    let preview = (menu[0]["badges"] as? [[String: Any]])?.map { $0["text"] as! String } ?? []
    print(Badges.shown(badges).map { $0.text }, preview)
}
for text in ["\n", "2\nup"] {
    let face = frame("s", Face(icon: .symbol("circle"), badge: text), [])["face"] as! [String: Any]
    print("status [\(face["badge"]!)]")
}
let count = Look(badges: [MenuBadge(text: "4", plain: true)], weight: "bold").title("")!
    .fontAttributes(in: NSRange(location: 0, length: 1))[.font] as! NSFont
print("bold count", count.fontDescriptor.symbolicTraits.contains(.bold))
`

const iconProbe = `
import AppKit

for icon in [.symbol("circle"), .symbol("unknown.example.symbol"), .colored("unknown.example.symbol", fg: "red", bg: ""),
             .colored("circle", fg: "red", bg: ""), .asset("logo"), .asset("../logo")] as [MenuIcon] {
    let out = frame("s", Face(icon: icon), [.item("a", nil, look: Look(icon: icon))])
    print((out["menu"] as! [[String: Any]])[0]["icon"] != nil, (out["face"] as! [String: Any])["icon"] != nil)
}
`

// A menu item's icon can come from a hole, and one that names nothing draws
// nothing. A status item's cannot, so a wrong one is left for the build to fail on.
func TestAPreviewLeavesOutAnIconTheMenuWouldNotDraw(t *testing.T) {
	want := "true true\nfalse true\nfalse true\ntrue true\ntrue true\nfalse true\n"
	if got := runPreviewProbe(t, iconProbe); got != want {
		t.Errorf("got\n%s\nwant\n%s", got, want)
	}
}

// A pill is one line high, so a watch's two-line status is put on one.
func TestAPillsTextIsOneLine(t *testing.T) {
	want := `["Deploying 2 pending"] ["Deploying 2 pending"]
["up 3"] ["up 3"]
[] []
["a\nb"] ["a\nb"]
status []
status [2 up]
bold count true
`
	if got := runPreviewProbe(t, badgeLinesProbe); got != want {
		t.Errorf("got\n%s\nwant\n%s", got, want)
	}
}

// runPreviewProbe runs a probe that has Preview.swift to call, and returns what it printed.
func runPreviewProbe(t *testing.T, probe string) string {
	t.Helper()
	swiftc, err := exec.LookPath("swiftc")
	if err != nil {
		t.Skip("swiftc not on PATH")
	}
	files := append(runtimeFiles(),
		backend.File{Name: "Preview.swift", Body: previewSwift},
		backend.File{Name: "main.swift", Body: []byte(probe)})
	out, err := exec.Command(compileProbe(t, swiftc, files)).CombinedOutput()
	if err != nil {
		t.Fatalf("the probe died: %v\n%s", err, out)
	}
	return string(out)
}

const refusedProbe = `
import AppKit

func refused(_ node: MenuNode) -> Any {
    let menu = frame("s", Face(icon: .symbol("circle")), [node])["menu"] as! [[String: Any]]
    return (menu[0]["action"] as! [String: Any])["refused"] ?? "sent"
}
func post(_ url: String, _ keys: [String]) -> MenuAction { .post(url: url, body: "{}", keys: [keys]) }
print(refused(.item("a", post("http://x/", ["name", "name"]))))
print(refused(.item("a", post("x", ["name"]))))
print(refused(.item("a", post("http://x/", ["name", "query"]))))
print(refused(.field("a", { post("http://x/", ["query", $0]) }, reads: [], origin: .once(1))))
// What is typed settles it, which only the running app has.
print(refused(.field("a", { post("http://localhost:" + $0 + "/", []) }, reads: [], origin: .once(1))))
print(refused(.item("a", .open("/tmp/report\0.txt"))))
print(refused(.item("a", post("http://x/a\0b", []))))
for port in ["0", "65535", "65536", "99999999999999999999"] { print(refused(.item("a", post("http://u:1@[::1]:\(port)?a:0", [])))) }
for argv in [["LANG=C"], ["LANG=C", " "], ["echo", "a\0b"], [], ["LANG=C", "no-such-command", ""]] { print(refused(.item("a", .run(argv, settings: 1)))) }
`

// What the app would alert about instead of doing, a page says too, from the same
// check.
func TestAPreviewSaysWhatTheAppRefuses(t *testing.T) {
	want := `The body names the key "name" twice in one object.
Not an http:// or https:// URL with a host.
sent
sent
sent
The target holds a NUL character, which no path or URL can.
Not an http:// or https:// URL with a host.
The URL asks for port 0, and a port is 1 to 65535.
sent
The URL asks for port 65536, and a port is 1 to 65535.
The URL asks for port 99999999999999999999, and a port is 1 to 65535.
LANG=C sets variables but names no command
the command to run is empty
argument 1 holds a NUL character, which no command can be given
there is no command to run
sent
`
	if got := runPreviewProbe(t, refusedProbe); got != want {
		t.Errorf("got\n%s\nwant\n%s", got, want)
	}
}

const computedLookProbe = `
import AppKit

let own = NSFont.menuFont(ofSize: 0).pointSize
for size in [4.0, 0, -1, 6, 40, .nan] {
    let look = Look(size: size)
    let menu = frame("s", Face(icon: .symbol("circle")), [.item("a", nil, look: look)])["menu"] as! [[String: Any]]
    let drawn = look.font.pointSize == own ? "own" : "\(Int(look.font.pointSize))"
    print("\(size) font=\(drawn) preview=\((menu[0]["size"] as? Double).map { "\(Int($0))" } ?? "own")")
}
for indent in [.nan, -1, 2.5, 20, .infinity] as [Double] {
    let look = Look(indent: indent)
    let item = NSMenuItem()
    Draw.look(look, on: item, shortcuts: true)
    let menu = frame("s", Face(icon: .symbol("circle")), [.item("a", nil, look: look)])["menu"] as! [[String: Any]]
    print("\(indent) indent=\(item.indentationLevel) preview=\(menu[0]["indent"] ?? 0)")
}
for alpha in ["inf", "-inf", "nan", "2", "0.5"] {
    let tint = Tint(color: "#ff0000", alpha: CGFloat(JSONValue(alpha).asDouble), style: .dot, size: .small, corner: .topLeft)
    let out = frame("s", Face(icon: .symbol("circle"), tint: tint), [])
    let face = out["face"] as! [String: Any], shown = (face["tint"] as! [String: Any])["alpha"] as! CGFloat
    print("\(alpha) alpha=\(tint.color.alphaComponent) preview=\(shown) json=\(JSONSerialization.isValidJSONObject(out))")
}
for at in ["start", "end", "middle"] {
    let title = Look(badges: [MenuBadge(text: "b", at: at, plain: true)]).title("label")!.string
    print("\(at): \(title)")
}
`

// A literal size: or at: is checked when the app is built. A computed one is
// known only here.
func TestAComputedLookStaysInRange(t *testing.T) {
	want := `4.0 font=6 preview=6
0.0 font=own preview=own
-1.0 font=own preview=own
6.0 font=6 preview=6
40.0 font=32 preview=32
nan font=own preview=own
nan indent=0 preview=0
-1.0 indent=0 preview=0
2.5 indent=2 preview=2
20.0 indent=15 preview=15
inf indent=15 preview=15
inf alpha=1.0 preview=1.0 json=true
-inf alpha=0.0 preview=0.0 json=true
nan alpha=0.0 preview=0.0 json=true
2 alpha=1.0 preview=1.0 json=true
0.5 alpha=0.5 preview=0.5 json=true
start: b label
end: label b
middle: label b
`
	if got := runPreviewProbe(t, computedLookProbe); got != want {
		t.Errorf("got\n%s\nwant\n%s", got, want)
	}
}
