package schema

import (
	"encoding/json"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"path/filepath"
	"reflect"
	"sort"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/orochi235/perch/v2/internal/spec"
)

// The schema is written by hand beside the parser, in a different notation, and
// nothing at run time makes the two agree: a key added to one and not the other
// shows as a spurious editor error or as completion for a key perch refuses.
// These are the structs decodeStrict validates against, and where the schema
// states the same key set.
var sections = map[string]string{
	"rawSpec":       "properties",
	"rawApp":        "properties.app.properties",
	"rawWatch":      "properties.watch.additionalProperties.properties",
	"rawStatusRule": "properties.status.items.oneOf.0.properties",
	"rawWindow":     "properties.window.properties",
	"rawQuitRule":   "properties.app.properties.quit.items.properties",
	"rawQuitButton": "properties.app.properties.quit.items.properties.buttons.items.properties",
	"rawZoom":       "properties.window.properties.zoom.properties",
	"itemFields":    "definitions.menu.items.oneOf.1.properties",
	"rawPost":       "definitions.menu.items.oneOf.1.properties.post.properties",
	"rawTint":       "definitions.tint.oneOf.1.properties",
	"rawBadge":      "definitions.menu.items.oneOf.1.properties.badges.oneOf.1.items.properties",
	"rawIcon":       "definitions.menu.items.oneOf.1.properties.icon.oneOf.1.properties|definitions.menu.items.oneOf.1.properties.icon.oneOf.2.properties",
}

func TestSchemaDeclaresExactlyTheKeysTheParserAccepts(t *testing.T) {
	fromGo := yamlTags(t)
	doc := decoded(t)
	for structName, path := range sections {
		want, ok := fromGo[structName]
		if !ok {
			t.Errorf("internal/spec no longer declares %s; this table is stale", structName)
			continue
		}
		got := keysAtEach(t, doc, path)
		if !reflect.DeepEqual(got, want) {
			t.Errorf("%s at %s\n schema %v\n parser %v", structName, path, got, want)
		}
	}
}

// yamlTags reads the yaml key of every field of every struct under internal/spec,
// which is the set decodeStrict accepts.
func yamlTags(t *testing.T) map[string][]string {
	t.Helper()
	var files []*ast.File
	err := filepath.WalkDir("../spec", func(path string, d fs.DirEntry, err error) error {
		if err != nil || filepath.Ext(path) != ".go" {
			return err
		}
		file, err := parser.ParseFile(token.NewFileSet(), path, nil, 0)
		files = append(files, file)
		return err
	})
	if err != nil {
		t.Fatalf("reading internal/spec: %v", err)
	}
	out := map[string][]string{}
	inlined := map[string][]string{} // struct -> the structs whose keys it takes as its own
	for _, file := range files {
		ast.Inspect(file, func(n ast.Node) bool {
			ts, ok := n.(*ast.TypeSpec)
			if !ok {
				return true
			}
			st, ok := ts.Type.(*ast.StructType)
			if !ok {
				return true
			}
			var keys []string
			for _, f := range st.Fields.List {
				if f.Tag == nil {
					continue
				}
				tag, err := strconv.Unquote(f.Tag.Value)
				if err != nil {
					continue
				}
				key := reflect.StructTag(tag).Get("yaml")
				if id, ok := f.Type.(*ast.Ident); ok && key == ",inline" {
					inlined[ts.Name.Name] = append(inlined[ts.Name.Name], id.Name)
				} else if key != "" {
					keys = append(keys, strings.Split(key, ",")[0])
				}
			}
			if len(keys) > 0 {
				sort.Strings(keys)
				out[ts.Name.Name] = keys
			}
			return true
		})
	}
	for name, from := range inlined {
		for _, f := range from {
			out[name] = append(out[name], out[f]...)
		}
		sort.Strings(out[name])
	}
	return out
}

// walk follows a dotted path; a numeric segment indexes a list.
func walk(t *testing.T, doc any, path string) any {
	t.Helper()
	node := doc
	for _, seg := range strings.Split(path, ".") {
		switch container := node.(type) {
		case map[string]any:
			next, ok := container[seg]
			if !ok {
				t.Fatalf("%s: the schema has no %q", path, seg)
			}
			node = next
		case []any:
			i, err := strconv.Atoi(seg)
			if err != nil || i < 0 || i >= len(container) {
				t.Fatalf("%s: %q does not index a list of %d", path, seg, len(container))
			}
			node = container[i]
		default:
			t.Fatalf("%s: %q has nothing under it", path, seg)
		}
	}
	return node
}

// keysAtEach is the union of keysAt over paths split on |, for a struct the
// schema states as several forms.
func keysAtEach(t *testing.T, doc map[string]any, paths string) []string {
	t.Helper()
	seen := map[string]bool{}
	for _, p := range strings.Split(paths, "|") {
		for _, k := range keysAt(t, doc, p) {
			seen[k] = true
		}
	}
	keys := make([]string, 0, len(seen))
	for k := range seen {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

// keysAt walks to a properties object and returns the keys it declares.
func keysAt(t *testing.T, doc map[string]any, path string) []string {
	t.Helper()
	m, ok := walk(t, doc, path).(map[string]any)
	if !ok {
		t.Fatalf("%s: not a properties object", path)
	}
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

// Every mapping the schema describes is closed, because perch refuses an
// unknown key everywhere and an editor that accepts one is worse than silent.
func TestSchemaClosesEveryMappingTheParserCloses(t *testing.T) {
	doc := decoded(t)
	for structName, paths := range sections {
		for _, path := range strings.Split(paths, "|") {
			parent := strings.TrimSuffix(path, ".properties")
			if parent == path {
				continue // the root, checked by TestSchemaRefusesUnknownTopLevelKeys
			}
			m, ok := walk(t, doc, parent).(map[string]any)
			if !ok {
				t.Fatalf("%s: %s is not a schema object", structName, parent)
			}
			if m["additionalProperties"] != false {
				t.Errorf("%s at %s does not set additionalProperties: false", structName, parent)
			}
		}
	}
}

// app.interval and a watch's timeout are Go durations, which the schema
// restates as patterns: one for the spelling, one for perch's rule that it is
// positive.
func TestSchemaTakesThePositiveDurationsGoParses(t *testing.T) {
	for name, path := range map[string][]string{
		"app.interval":  {"properties", "app", "properties", "interval"},
		"watch.timeout": {"properties", "watch", "additionalProperties", "properties", "timeout"},
	} {
		rule := nameRule(t, path...)
		for _, v := range []string{"5s", "1m30s", "500ms", "1.5h", "1\u00b5s", "1us", "0s", "0.0s", "0h0m", "-1s", ".5s", "5.s", "1h.5m", "+5s", "1\u03bcs", ".s", "1.2.3s", "1ns", "2h45m", "5", "s", "5 s", "", "5sec", "1d"} {
			d, err := time.ParseDuration(v)
			if want, got := err == nil && d > 0, rule(v); want != got {
				t.Errorf("%s %q: perch takes it = %v, the schema takes it = %v", name, v, want, got)
			}
		}
	}
}

// The schema's shape enum and the parser's scalar table are the same list
// written twice.
func TestSchemaShapeScalarsAgreeWithTheParser(t *testing.T) {
	var doc map[string]any
	if err := json.Unmarshal([]byte(JSON()), &doc); err != nil {
		t.Fatal(err)
	}
	one := doc["definitions"].(map[string]any)["shape"].(map[string]any)["oneOf"].([]any)[0]
	var got []string
	for _, v := range one.(map[string]any)["enum"].([]any) {
		got = append(got, v.(string))
	}
	sort.Strings(got)
	want := []string{"any", "bool", "double", "int", "string"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("schema shape scalars = %v, want %v", got, want)
	}
	for _, name := range append(append([]string{}, want...), "float", "number", "object", "list") {
		allowed := func(v string) bool {
			for _, w := range want {
				if v == w {
					return true
				}
			}
			return false
		}
		agree(t, name, allowed, `
app: {name: a, id: dev.a, icon: circle, interval: 1s}
watch: {w: {run: [x], json: true, shape: {f: `+name+`}}}
menu: [{text: Q, quit: true}]
`)
	}
}

func TestTemplateSchemaDeclaresExactlyTheKeysATemplateTakes(t *testing.T) {
	doc := templateDecoded(t)
	got := keysAt(t, doc, "properties")
	if want := yamlTags(t)["rawTemplate"]; !reflect.DeepEqual(got, want) {
		t.Errorf("template schema %v\n parser %v", got, want)
	}
	if doc["additionalProperties"] != false {
		t.Error("the template schema accepts unknown keys")
	}
}

// A fragment's own status rules cannot place another use's fragment, so the
// item is just the rule object, with when: required rather than optional.
func TestTemplateStatusItemsHaveNoOutletAndRequireWhen(t *testing.T) {
	doc := templateDecoded(t)
	items, ok := walk(t, doc, "properties.status.additionalProperties.items").(map[string]any)
	if !ok {
		t.Fatal("properties.status.additionalProperties.items is not an object")
	}
	if _, has := items["oneOf"]; has {
		t.Error("template status items still offer an outlet mark")
	}
	if req, _ := items["required"].([]any); len(req) != 1 || req[0] != "when" {
		t.Errorf("template status items required = %v, want [\"when\"]", items["required"])
	}
}

// A fragment's own menu items cannot place another use's fragment either, at
// its top level or in a submenu, so templateMenu offers separator and the item
// object, and the item's submenu is templateMenu again.
func TestTemplateMenuHasNoOutlet(t *testing.T) {
	doc := templateDecoded(t)
	oneOf, ok := walk(t, doc, "definitions.templateMenu.items.anyOf.0.oneOf").([]any)
	if !ok || len(oneOf) != 2 {
		t.Fatalf("templateMenu's items = %v, want [separator, item]", oneOf)
	}
	sep, ok := oneOf[0].(map[string]any)
	if !ok || !reflect.DeepEqual(sep["enum"], []any{"separator"}) {
		t.Errorf("templateMenu's items[0] = %v, want the separator enum", oneOf[0])
	}
	item, ok := oneOf[1].(map[string]any)
	if !ok || item["properties"] == nil {
		t.Fatalf("templateMenu's items[1] = %v, want the menu item object", oneOf[1])
	}
	for _, v := range oneOf {
		if m, ok := v.(map[string]any); ok && m["$ref"] != nil {
			t.Errorf("templateMenu's items offer %v; a fragment takes no outlet mark", m["$ref"])
		}
	}
	if ref := walk(t, item, "properties.menu.$ref"); ref != "#/definitions/templateMenu" {
		t.Errorf("a template item's submenu is %v, want #/definitions/templateMenu", ref)
	}
}

func TestTemplateParamsAllowScalarsAndNull(t *testing.T) {
	doc := templateDecoded(t)
	types, ok := walk(t, doc, "properties.params.additionalProperties.type").([]any)
	if !ok {
		t.Fatal("properties.params.additionalProperties.type is not a list")
	}
	got := make([]string, len(types))
	for i, v := range types {
		got[i] = v.(string)
	}
	sort.Strings(got)
	if want := []string{"boolean", "null", "number", "string"}; !reflect.DeepEqual(got, want) {
		t.Errorf("template params value types = %v, want %v", got, want)
	}
}

func TestTemplateOutletMapKeysArePlainNames(t *testing.T) {
	doc := templateDecoded(t)
	for _, path := range []string{"properties.status.propertyNames", "properties.menu.propertyNames"} {
		rule, ok := walk(t, doc, path).(map[string]any)
		if !ok {
			t.Fatalf("%s is not an object", path)
		}
		if rule["pattern"] != "^[A-Za-z_][A-Za-z0-9_]*$" {
			t.Errorf("%s pattern = %v", path, rule["pattern"])
		}
	}
}

func TestSchemaOffersTheSystemColorsTheParserAccepts(t *testing.T) {
	enum, _ := walk(t, decoded(t), "definitions.systemColor.enum").([]any)
	var got []string
	for _, v := range enum {
		got = append(got, v.(string))
	}
	if !reflect.DeepEqual(got, spec.SystemColors) {
		t.Errorf("tint colors\n schema %v\n parser %v", got, spec.SystemColors)
	}
}
