package swiftappkit

import (
	"strings"
	"testing"

	"github.com/orochi235/perch/v2/internal/spec"
)

// badgesDoc writes badges every way a spec can: a literal list with holes,
// an expression over a shape that leaves fg and at out, and one over data with
// no shape at all.
const badgesDoc = `
app: {name: pills, id: dev.example.pills.menubar, icon: circle, interval: 3s}
watch:
  m:
    run: [echo, "{}"]
    json: true
    shape:
      rows: [{text: string, state: string, port: string, position: string, badges: [{text: string, symbol: string, bg: string, plain: bool}]}]
  loose:
    run: [echo, "{}"]
    json: true
menu:
  - each: m.data.rows
    text: "{{it.text}}"
    badges:
      - {text: "{{it.state}}", symbol: "{{it.state == 'up' ? 'bolt' : ''}}", bg: green}
      - {text: "{{it.port}}", plain: true}
      - {text: New, at: "{{it.position}}", plain: "{{it.state == 'up'}}", bg: green}
      - {text: ":{{it.port}}", fg: "#ffffff", bg: "{{it.state == 'up' ? 'blue' : 'gray'}}", at: start}
  - each: m.data.rows
    text: "{{it.text}}"
    size: "it.state == 'up' ? 15 : 0"
    badges: it.badges
    menu:
      - {text: Open, open: "https://example.com"}
  - {text: Loose, size: 14, badges: loose.data.badges}
  - {text: Quit, quit: true}
`

func TestBadgesLowerToMenuBadges(t *testing.T) {
	s, err := spec.Parse([]byte(badgesDoc))
	if err != nil {
		t.Fatal(err)
	}
	files, err := New().Emit(s)
	if err != nil {
		t.Fatal(err)
	}
	var render string
	for _, f := range files {
		if f.Name == "PerchRender.swift" {
			render = string(f.Body)
		}
	}
	for _, want := range []string{
		`badges: [MenuBadge(text: "\(`,
		`at: "start")]`,
		`at: "\(it1.position)", plain: (it1.state.order("up") == 0)`,
		`.badges.map { badge`,
		`in MenuBadge(text: `,
		`symbol: badge`,
		`plain: true)`,
		`plain: badge3.plain`,
		`plain: badge5["plain"]`,
		`symbol: "\(`,
		`.asArray.map { badge`,
		`size: Double(14)`,
		`size: Double(((it2.state.order("up") == 0)`,
	} {
		if !strings.Contains(render, want) {
			t.Errorf("Render.swift lacks %q\n%s", want, render)
		}
	}
}

// CEL has no unary plus, underscore or octal, and YAML does.
func TestANumberIsEmittedInAnySpellingYAMLHas(t *testing.T) {
	for src, want := range map[string]string{
		"size: +12":     "size: Double(12)",
		"size: '+12'":   "size: Double(12)",
		"size: 12.":     "size: Double(12)",
		"size: 1_2":     "size: Double(12)",
		"size: 0o14":    "size: Double(12)",
		"size: 12":      "size: Double(12)",
		"indent: +2":    "indent: Double(2)",
		"indent: 0b1_1": "indent: Double(3)",
	} {
		s, err := spec.Parse([]byte("app: {name: p, id: a.b, icon: circle, interval: 3s}\nmenu: [{text: a, " + src + "}]\n"))
		if err != nil {
			t.Errorf("%s: %v", src, err)
			continue
		}
		files, err := New().Emit(s)
		if err != nil {
			t.Errorf("%s: %v", src, err)
			continue
		}
		for _, f := range files {
			if f.Name == "Render.swift" && !strings.Contains(string(f.Body), want) {
				t.Errorf("%s: Render.swift lacks %q\n%s", src, want, f.Body)
			}
		}
	}
}

func TestBadgesRefuseAListOfTheWrongThing(t *testing.T) {
	for name, doc := range map[string]string{
		"not a list": "app: {name: p, id: a.b, icon: circle, interval: 3s}\nwatch: {w: {run: [echo], json: true, shape: {n: string}}}\nmenu: [{text: a, badges: w.data.n}]\n",
		"no text":    "app: {name: p, id: a.b, icon: circle, interval: 3s}\nwatch: {w: {run: [echo], json: true, shape: {bs: [{bg: string}]}}}\nmenu: [{text: a, badges: w.data.bs}]\n",
		"strings":    "app: {name: p, id: a.b, icon: circle, interval: 3s}\nwatch: {w: {run: [echo], json: true, shape: {bs: [string]}}}\nmenu: [{text: a, badges: w.data.bs}]\n",
	} {
		s, err := spec.Parse([]byte(doc))
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if _, err := New().Emit(s); err == nil || !strings.Contains(err.Error(), "badges") {
			t.Errorf("%s: err = %v", name, err)
		}
	}
	shaped := func(field string) string {
		return "app: {name: p, id: a.b, icon: circle, interval: 3s}\nwatch: {w: {run: [echo], json: true, shape: {bs: [{" + field + "}]}}}\nmenu: [{text: a, badges: w.data.bs}]\n"
	}
	for field, declared := range map[string]string{"symbol": "bool", "fg": "int", "bg": "double", "at": "[string]"} {
		kind := strings.Replace(declared, "[string]", "list", 1)
		want := "badge's " + field + " must be a string, and the shape declares it " + kind
		if err := emitErr(t, shaped("text: string, "+field+": "+declared)); !strings.Contains(err, want) {
			t.Errorf("%s: %s gives %q, want %q", field, declared, err, want)
		}
	}
	for declared, kind := range map[string]string{"bool": "bool", "{a: string}": "object", "[string]": "list"} {
		want := "badge's text must be a string or a number, and the shape declares it " + kind
		if err := emitErr(t, shaped("text: "+declared)); !strings.Contains(err, want) {
			t.Errorf("text: %s gives %q, want %q", declared, err, want)
		}
	}
	emit(t, shaped("text: double"))
	emit(t, shaped("text: int, symbol: any, fg: any, bg: string, at: any"))
}

func TestABadgesSideAndPlainLowerTheirHoles(t *testing.T) {
	const head = "app: {name: p, id: a.b, icon: circle, interval: 3s}\nwatch: {w: {run: [echo], json: true, shape: {side: string, compact: bool}}}\n"
	r := emit(t, head+"menu: [{text: a, badges: [{text: b, bg: teal, at: '{{w.data.side}}', plain: '{{w.data.compact}}'}]}]\n")["PerchRender.swift"]
	if want := `bg: "teal", at: "\(results.w.data.side)", plain: results.w.data.compact)`; !strings.Contains(r, want) {
		t.Errorf("Render.swift lacks %s\n%s", want, r)
	}
	s, err := spec.Parse([]byte(head + "menu: [{text: a, badges: [{text: b, plain: '{{w.data.side}}'}]}]\n"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := New().Emit(s); err == nil || !strings.Contains(err.Error(), "menu[0].badges: [0].plain") {
		t.Errorf("a string for plain: err = %v", err)
	}
}
