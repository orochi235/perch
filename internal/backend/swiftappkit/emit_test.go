package swiftappkit

import (
	"strings"
	"testing"

	"github.com/orochi235/perch/v2/internal/backend"
	"github.com/orochi235/perch/v2/internal/spec"
)

func emit(t *testing.T, doc string) map[string]string {
	t.Helper()
	s, err := spec.Parse([]byte(doc))
	if err != nil {
		t.Fatalf("spec.Parse: %v", err)
	}
	files, err := New().Emit(s)
	if err != nil {
		t.Fatalf("Emit: %v", err)
	}
	out := map[string]string{}
	for _, f := range files {
		out[f.Name] = string(f.Body)
	}
	return out
}

const minimal = `
app: {name: tiny, id: dev.tiny.menubar, icon: circle, interval: 3s}
menu: [{text: Quit, quit: true}]
`

func TestEmitProducesRuntimeAndApp(t *testing.T) {
	files := emit(t, minimal)
	for _, want := range []string{"PerchRuntime.swift", "PerchRender.swift", "main.swift"} {
		if _, ok := files[want]; !ok {
			t.Errorf("no %s emitted; got %v", want, keys(files))
		}
	}
}

func TestEmitOmitsShapesWhenNoWatchDeclaresOne(t *testing.T) {
	if _, ok := emit(t, minimal)["PerchShapes.swift"]; ok {
		t.Error("Shapes.swift emitted for a spec with no shapes")
	}
}

func TestEmitEveryFileSaysRegeneratingOverwrites(t *testing.T) {
	for name, body := range emit(t, minimal) {
		if !strings.Contains(body, "Regenerating overwrites this file") {
			t.Errorf("%s has no generated-file header", name)
		}
	}
}

// menubar/Sources/ is compiled with the emitted files, and swiftc refuses two of
// one name, so a file the author wrote must be free to be called Window.swift.
func TestEmittedFilesCarryPerchsPrefix(t *testing.T) {
	files := emit(t, windowDoc)
	for name := range emit(t, fieldDoc) { // an app.hotkey, and a shape
		files[name] = ""
	}
	for name := range files {
		if name != "main.swift" && !strings.HasPrefix(name, "Perch") {
			t.Errorf("%s is a name an author might give a file in menubar/Sources/", name)
		}
	}
	for _, want := range []string{"PerchWindow.swift", "PerchHotkey.swift", "PerchShapes.swift"} {
		if _, ok := files[want]; !ok {
			t.Errorf("no %s emitted; got %v", want, keys(files))
		}
	}
}

// The icon is decided in Render.swift and the cadence is the app's, so the two
// halves of the split each carry one.
func TestEmitCarriesAppIdentityAndInterval(t *testing.T) {
	files := emit(t, minimal)
	if !strings.Contains(files["PerchRender.swift"], `"circle"`) {
		t.Error("Render.swift does not name the app's icon")
	}
	if !strings.Contains(files["main.swift"], "3.0") {
		t.Error("main.swift does not carry the poll interval")
	}
}

// A watch reads no results, so braces in its argv belong to the command.
func TestEmitPassesAWatchsBracesToItsCommand(t *testing.T) {
	files := emit(t, `
app: {name: tiny, id: dev.tiny.menubar, icon: circle, interval: 3s}
watch: {ps: {run: [docker, ps, --format, "{{json .}}"]}}
`)
	if !strings.Contains(files["main.swift"], `["docker", "ps", "--format", "{{json .}}"]`) {
		t.Errorf("main.swift does not run the argv as written:\n%s", files["main.swift"])
	}
}

func TestEmitCountsTheStringsWrittenToSetVariables(t *testing.T) {
	for argv, want := range map[string]string{
		`["{{w.out}}", date]`:                   `.run(["\(results.w.out)", "date"])`,
		`[LANG=C, "{{w.out}}", a=b]`:            `, "a=b"], settings: 1)`,
		`["{{w.out}}=C", tool]`:                 `=C", "tool"], settings: 1)`,
		`["{{w.ok == true ? 'a=b' : 'c'}}", x]`: `, "x"])`,
		`["{{ 'LANG=C' }}", tool]`:              `, "tool"], settings: 1)`,
		`[/opt/a=b, x]`:                         `.run(["/opt/a=b", "x"])`,
	} {
		r := emit(t, `
app: {name: w, id: dev.example.w, icon: gear, interval: 5s}
watch: {w: {run: [x]}}
menu: [{text: go, run: `+argv+`}]
`)["PerchRender.swift"]
		if !strings.Contains(r, want) {
			t.Errorf("%s: Render.swift lacks %s\n%s", argv, want, r)
		}
	}
}

func TestBackendName(t *testing.T) {
	var b backend.Backend = New()
	if b.Name() != "swift-appkit" {
		t.Errorf("Name = %q", b.Name())
	}
}

// tryEmit is emit without the fatal, for the refusals.
func tryEmit(t *testing.T, doc string) (map[string]string, error) {
	t.Helper()
	sp, err := spec.Parse([]byte(doc))
	if err != nil {
		t.Fatalf("spec.Parse: %v", err)
	}
	files, err := New().Emit(sp)
	if err != nil {
		return nil, err
	}
	out := map[string]string{}
	for _, f := range files {
		out[f.Name] = string(f.Body)
	}
	return out, nil
}

func keys(m map[string]string) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	return out
}

// collidingNames is the spec that broke the old path-concatenated naming: field
// a_b and field b under a both flattened to FleetDataAB, and so did watches a_b
// and aB.
const collidingNames = `
app: {name: clash, id: dev.clash.menubar, icon: circle, interval: 3s}
watch:
  a_b: {run: [echo, x]}
  aB:
    run: [echo, y]
    json: true
    shape:
      a_b: {x: int}
      a: {b: {x: int}}
menu: [{text: "{{aB.data.a_b.x}}"}]
`

func TestEmitGivesEveryGeneratedStructItsOwnName(t *testing.T) {
	files := emit(t, collidingNames)
	seen := map[string]bool{}
	for _, body := range []string{files["PerchShapes.swift"], files["main.swift"]} {
		for _, line := range strings.Split(body, "\n") {
			line = strings.TrimSpace(line)
			if !strings.HasPrefix(line, "struct ") {
				continue
			}
			name := strings.Fields(line)[1]
			name = strings.TrimSuffix(name, ":")
			if seen[name] {
				t.Errorf("struct %s declared twice", name)
			}
			seen[name] = true
		}
	}
}

func TestEmitLowersAnAgentWhenWithATrailingComment(t *testing.T) {
	files := emit(t, `
app: {name: w, id: dev.example.w, icon: circle, interval: 10s}
watch:
  worker: {launchagent: dev.example.worker}
menu:
  - {agent: worker.stop, when: "worker.running // up"}
`)
	if !strings.Contains(files["PerchRender.swift"], "results.worker.loaded") {
		t.Errorf("Render.swift has no guard for the stop item:\n%s", files["PerchRender.swift"])
	}
}

// Render.swift names a tint's color as menubar.yaml does, and Icon.swift is
// what turns the name into a color: a name it lacks would draw as plain text
// color, with nothing at build to say so.
func TestIconSwiftDrawsEverySystemColor(t *testing.T) {
	for _, name := range spec.SystemColors {
		if !strings.Contains(string(iconSwift), `case "`+name+`": return .system`) {
			t.Errorf("Icon.swift has no case for %q", name)
		}
	}
}
