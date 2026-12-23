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

const computedLookProbe = `
import AppKit

let own = NSFont.menuFont(ofSize: 0).pointSize
for size in [4.0, 0, -1, 6, 40] {
    let look = Look(size: size)
    let menu = frame("s", Face(icon: .symbol("circle")), [.item("a", nil, look: look)])["menu"] as! [[String: Any]]
    let drawn = look.font.pointSize == own ? "own" : "\(Int(look.font.pointSize))"
    print("\(Int(size)) font=\(drawn) preview=\((menu[0]["size"] as? Double).map { "\(Int($0))" } ?? "own")")
}
for at in ["start", "end", "middle"] {
    let title = Look(badges: [MenuBadge(text: "b", at: at, plain: true)]).title("label")!.string
    print("\(at): \(title)")
}
`

// A literal size: or at: is checked when the app is built. A computed one is
// known only here.
func TestAComputedLookStaysInRange(t *testing.T) {
	swiftc, err := exec.LookPath("swiftc")
	if err != nil {
		t.Skip("swiftc not on PATH")
	}
	files := append(runtimeFiles(),
		backend.File{Name: "Preview.swift", Body: previewSwift},
		backend.File{Name: "main.swift", Body: []byte(computedLookProbe)})
	out, err := exec.Command(compileProbe(t, swiftc, files)).CombinedOutput()
	if err != nil {
		t.Fatalf("the probe died: %v\n%s", err, out)
	}
	want := `4 font=6 preview=6
0 font=own preview=own
-1 font=own preview=own
6 font=6 preview=6
40 font=32 preview=32
start: b label
end: label b
middle: label b
`
	if string(out) != want {
		t.Errorf("got\n%s\nwant\n%s", out, want)
	}
}
