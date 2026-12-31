package schema

import (
	"encoding/json"
	"strconv"
	"strings"
	"testing"

	"github.com/orochi235/perch/v2/internal/spec"
	"github.com/orochi235/perch/v2/internal/spec/template/shipped"
	"gopkg.in/yaml.v3"
)

func decoded(t *testing.T) map[string]any {
	t.Helper()
	var m map[string]any
	if err := json.Unmarshal([]byte(JSON()), &m); err != nil {
		t.Fatalf("emitted schema is not valid JSON: %v", err)
	}
	return m
}

func templateDecoded(t *testing.T) map[string]any {
	t.Helper()
	var m map[string]any
	if err := json.Unmarshal([]byte(TemplateJSON()), &m); err != nil {
		t.Fatalf("TemplateJSON is not valid JSON: %v", err)
	}
	return m
}

func TestSchemaIsValidJSON(t *testing.T) { decoded(t) }

func TestSchemaCoversEveryTopLevelKey(t *testing.T) {
	props, ok := decoded(t)["properties"].(map[string]any)
	if !ok {
		t.Fatal("schema has no properties")
	}
	for _, key := range []string{"app", "watch", "status", "menu"} {
		if _, ok := props[key]; !ok {
			t.Errorf("schema does not describe %q", key)
		}
	}
}

func TestSchemaRefusesUnknownTopLevelKeys(t *testing.T) {
	if decoded(t)["additionalProperties"] != false {
		t.Error("schema allows unknown top-level keys; perch itself rejects them")
	}
}

// nameRule is the part of the schema at path, as a check on a string.
func nameRule(t *testing.T, path ...string) func(string) bool {
	t.Helper()
	doc := decoded(t)
	sub := walk(t, doc, strings.Join(path, "."))
	return func(v string) bool { return takes(t, doc, sub, v) }
}

// The schema exists so an editor refuses what perch would. Names are where the
// two drift, because each states the rule in its own notation.
func TestSchemaPatternsAgreeWithTheParser(t *testing.T) {
	appName := nameRule(t, "properties", "app", "properties", "name")
	for _, name := range []string{"onto", "my app", "../x", ".hidden", "a/b", `Team\Ops`, "a\x00b"} {
		agree(t, name, appName, `
app: {name: `+strconv.Quote(name)+`, id: dev.a, icon: circle, interval: 1s}
menu: [{text: Q, quit: true}]
`)
	}

	appID := nameRule(t, "properties", "app", "properties", "id")
	for _, id := range []string{"dev.onto.menubar", "dev_a-b", "../evil", "dev/a", ".x"} {
		agree(t, id, appID, `
app: {name: a, id: `+strconv.Quote(id)+`, icon: circle, interval: 1s}
menu: [{text: Q, quit: true}]
`)
	}

	hotkey := nameRule(t, "properties", "app", "properties", "hotkey")
	itemKey := nameRule(t, "definitions", "menu", "items", "oneOf", "1", "properties", "key")
	for _, key := range []string{"cmd+shift+space", "ctrl+opt+k", "cmd+`", "cmd+\\", "cmd+]", "f13", "shift+f20", "f21", "f", "k", "shift+k", "cmd+shift", "Cmd+K", "cmd+enter", "cmd+cmd+r", "shift+cmd+shift+r", "opt+shift+opt+f5", "ctrl+opt+shift+cmd+k", "", " "} {
		agree(t, key, hotkey, `
app: {name: a, id: dev.a, icon: circle, interval: 1s, hotkey: `+strconv.Quote(key)+`}
menu: [{text: Q, quit: true}]
`)
		agree(t, key, itemKey, `
app: {name: a, id: dev.a, icon: circle, interval: 1s}
menu: [{text: Q, quit: true, key: `+strconv.Quote(key)+`}]
`)
	}

	watchURL := nameRule(t, "properties", "watch", "additionalProperties", "properties", "http")
	windowURL := nameRule(t, "properties", "window", "properties", "url")
	for _, u := range []string{"http://localhost:4747", "https://example.com/a?b#c", "http://me@host/", "http://[::1]:80/", "localhost:4747", "example.com", "/index.html", "file:///tmp/a.html", "htp://localhost:4747/", "file://localhost/a.html", "HTTPS://example.com", "http://:80/", "http://", "http:///x", "http://localhost:65535/", "http://localhost:65536/", "http://localhost:0", "http://localhost:70000?q", "http://localhost:/", "http://localhost:00080", "http://me:99999@host/", "http://[::1]:65536", "", "http://localhost:74747/", "http://localhost:65535", "http://localhost:65536?a", "http://localhost:abcd/", "http://[::1", "http://[fe80::1%25en0]/", "http://[1.2.3.4]/", "http://a b/", "http://{{w.host}}/", "http://a%20b/", "http://\u00e9.example/", "http://a b@host/", "http://localhost:0/", "http://localhost:000", "http://localhost:080/", "http://[::1]:99999", "http://u:99999@host/", "http://host/:99999", "http://localhost:123456", "http://localhost:4747/{{w.page}}", "http://localhost:4747/{a}",
		"https://example.com/report%2", "https://example.com/report%", "https://example.com/%zz", "https://example.com/%2F?q=%2", "https://example.com/?q=%zz#a", "https://example.com/#%2", "https://example.com/#%20?#", "https://example.com#%", "https://example.com/a b", "https://example.com/a\nb", "https://example.com/?a\tb", "https://example.com/#a\x7f", "http://me@/", "http://?q", "http://#f", "http://me@:80/", "http://[fe80::1%25{]/",
		"http://<host>/", "http://a]b/", "http://a\"b/", "http://host/a b?c={d}|[e]#f#g"} {
		agree(t, u, windowURL, `
app: {name: a, id: dev.a, icon: circle, interval: 1s}
window: {url: `+strconv.Quote(u)+`}
menu: [{text: Q, quit: true}]
`)
		agree(t, u, watchURL, `
app: {name: a, id: dev.a, icon: circle, interval: 1s}
watch: {w: {http: `+strconv.Quote(u)+`}}
menu: [{text: Q, quit: true}]
`)
	}

	appIcon := nameRule(t, "properties", "app", "properties", "icon")
	statusIcon := nameRule(t, "properties", "status", "items", "oneOf", "0", "properties", "icon")
	for _, icon := range []string{"circle", "{{it.ok ? 'circle' : 'xmark'}}", "circle.{{it.fill}}", "", " "} {
		agree(t, icon, appIcon, `
app: {name: a, id: dev.a, icon: `+strconv.Quote(icon)+`, interval: 1s}
menu: [{text: Q, quit: true}]
`)
		agree(t, icon, statusIcon, `
app: {name: a, id: dev.a, icon: circle, interval: 1s}
status: [{icon: `+strconv.Quote(icon)+`}]
menu: [{text: Q, quit: true}]
`)
	}

	for _, key := range []string{"when", "badge"} {
		rule := nameRule(t, "properties", "status", "items", "oneOf", "0", "properties", key)
		for _, expr := range []string{"w.ok", `""`, "", " "} {
			agree(t, expr, rule, `
app: {name: a, id: dev.a, icon: circle, interval: 1s}
status: [{`+key+`: `+strconv.Quote(expr)+`}]
menu: [{text: Q, quit: true}]
`)
		}
	}

	watchName := nameRule(t, "properties", "watch", "propertyNames")
	for _, name := range []string{"fleet", "my_fleet", "_", "__", "_24h", "__x", "my-fleet", "9x", "it", "self", "package", "size", "init", "Type", "Protocol"} {
		agree(t, name, watchName, `
app: {name: a, id: dev.a, icon: circle, interval: 1s}
watch: {`+strconv.Quote(name)+`: {run: [x]}}
menu: [{text: Q, quit: true}]
`)
	}

	useName := nameRule(t, "properties", "use", "propertyNames")
	for _, name := range []string{"daemon", "my-daemon", "_", "__", "_24h", "it", "self", "package", "init", "Type", "Protocol"} {
		agree(t, name, useName, `
app: {name: a, id: dev.a, icon: circle, interval: 1s}
use: {`+strconv.Quote(name)+`: {service: {label: dev.a.x}}}
menu: [{text: Q, quit: true}]
`)
	}

	for _, use := range []string{`service: {label: dev.a.x}`, `my-service: {label: dev.a.x}`, `../service: {label: dev.a.x}`, `9x: {}`, `"": {}`, `service: {label: dev.a.x, my-label: x}`} {
		agreeOnFile(t, use, `
app: {name: a, id: dev.a, icon: circle, interval: 1s}
use: {worker: {`+use+`}}
`)
	}

	stateName := nameRule(t, "properties", "state", "items", "propertyNames")
	for _, name := range []string{"init", "Type", "Protocol", "self", "package", "in", "widget", "_", "__", "_24h"} {
		agree(t, name, stateName, `
app: {name: a, id: dev.a, icon: circle, interval: 1s}
state: [{`+strconv.Quote(name)+`: null}]
menu: [{text: Q, quit: true}]
`)
	}

	fieldName := nameRule(t, "definitions", "shape", "oneOf", "2", "propertyNames")
	for _, name := range []string{"init", "Type", "Protocol", "self", "package", "in", "it", "count", "_", "__", "_24h"} {
		agree(t, name, fieldName, `
app: {name: a, id: dev.a, icon: circle, interval: 1s}
watch: {w: {run: [x], json: true, shape: {`+strconv.Quote(name)+`: string}}}
menu: [{text: Q, quit: true}]
`)
	}
}

func TestSchemaAgreesWithTheParserOnItems(t *testing.T) {
	for _, item := range []string{
		`{text: a, icon: {symbol: folder, fg: "", bg: teal}}`,
		`{text: a, icon: {symbol: folder, fg: plaid}}`,
		`{text: a, icon: ""}`,
		`{text: a, icon: }`,
		`{text: a, icon: {symbol: " "}}`,
		`{text: a, icon: {symbol: folder, asset: ""}}`,
		`{text: a, icon: {asset: folder, symbol: ""}}`,
		`{text: a, icon: {asset: folder, fg: ""}}`,
		`{text: a, icon: {symbol: folder, fg: "{{\n  worker.ok ? 'green' : 'red' }}"}}`,
		`{text: a, icon: {asset: "o-{{ worker.ok ? '}}' : 'b' }}"}}`,
		`{text: a, weight: "{{worker.ok\n  ? 'bold' : 'regular'}}"}`,
		`{text: a, weight: ""}`,
		`{text: a, weight: " "}`,
		`{text: a, weight: chunky}`,
		`{text: a, badges: [{text: b, bg: "{{worker.ok\n  ? 'green' : 'red'}}"}]}`,
		`{text: a, badges: [{text: b, fg: "", bg: "#ff0000"}]}`,
		`{text: a, badges: [{text: "\n"}]}`,
		`{text: a, badges: [{text: "\r\n\n"}]}`,
		`{text: a, badges: [{text: "\v\f\u0085\u2028\u2029"}]}`,
		`{text: a, badges: [{text: "\n", plain: true}]}`,
		`{text: a, badges: [{text: "\n", symbol: bolt}]}`,
		`{text: a, badges: [{text: "a\n"}]}`,
		`{text: a, badges: [{text: " "}]}`,
		`{text: a, badges: [{text: "{{worker.label}}\n"}]}`,
		`{text: a, badges: [{text: b, plain: true, bg: teal}]}`,
		`{text: a, badges: [{text: b, plain: true, bg: ""}]}`,
		`{text: a, badges: [{text: b, plain: "{{ true }}", bg: teal}]}`,
		`{text: a, badges: [{text: b, plain: "{{ true }}", bg: ""}]}`,
		`{text: a, badges: [{text: b, plain: "{{ false }}", bg: teal}]}`,
		`{text: a, badges: [{text: b, plain: "{{ }}"}]}`,
		`{text: a, badges: [{text: b, plain: true, fg: teal}]}`,
		`{text: a, badges: [{text: b, plain: false, bg: teal}]}`,
		`{text: a, badges: [{text: b, at: "{{worker.ok ? 'start' : 'end'}}", plain: "{{worker.ok}}", bg: teal}]}`,
		`{text: a, badges: [{text: b, at: middle}]}`,
		`{text: a, badges: [{text: b, plain: yes please}]}`,
		`{text: a, badges: [{text: b, plain: "is {{worker.ok}}"}]}`,
		`{text: a, badges: [{text: ""}]}`,
		`{text: a, badges: [{text: "\v\f\N\L\P"}]}`,
		`{text: a, badges: [{text: "", symbol: bolt}]}`,
		`{text: a, badges: [{symbol: ""}]}`,
		`{text: a, badges: [{text: b, at: ""}]}`,
		`{text: a, badges: [{text: b, at: middle}]}`,
		`{text: a, badges: [{text: b, at: "{{worker.ok ? 'start' : 'end'}}"}]}`,
		`{text: a, badges: [{text: b, plain: "{{worker.ok}}", bg: teal}]}`,
		`{text: a, badges: [{text: b, plain: worker.ok}]}`,
		`{text: a, badges: [{text: b, plain: "{{worker.ok}} x"}]}`,
		`{text: a, badges: [{text: b, plain: "{{worker.ok}}{{worker.ok}}"}]}`,
		`{text: a, badges: ""}`,
		`{text: a, badges: "{{it.badges}}"}`,
		`{text: a, badges: "it.ok ? 'a' : {{it.badges}}"}`,
		`{text: a, badges: "source.data['{{']"}`,
		`{text: a, badges: "source.data['it\\'s {{']"}`,
		`{text: a, badges: "it.badges // use the list directly, without {{ }}"}`,
		`{text: a, badges: "it.badges // the list\n"}`,
		`{text: a, badges: "it.badges // the author's\n + {{it.more}}"}`,
		`{text: a, badges: "// {{\nit.badges"}`,
		`{text: a, badges: "it.a / it.b[{{it.c}}]"}`,
		`{text: a, badges: "it.a[4 / 2] // {{"}`,
		`{text: a, badges: "source.data['''it's {{''']"}`,
		`{text: a, badges: "source.data[r'C:\\'].rows['{{']"}`,
		`{text: a, badges: "it.name == '' ? it.a : it['{{']"}`,
		`{text: a, badges: "it.name == '' ? it.a : {{it.b}}"}`,
		`{text: a, badges: "it.other / {{it.rate}}"}`,
		`{text: a, badges: "it.url == 'http://x' ? it.a : {{it.b}}"}`,
		`{text: a, when: " "}`,
		`{text: a, header: ""}`,
		`{text: a, header: " "}`,
		`{text: a, header: ~}`,
		`{text: a, enabled: ""}`,
		`{text: a, enabled: " "}`,
		`{text: a, enabled: ~}`,
		`{text: a, enabled: false}`,
		`{text: a, separator: ""}`,
		`{text: a, separator: " "}`,
		`{text: a, separator: ~}`,
		`{text: a, separator: true}`,
		`{text: a, each: ""}`,
		`{text: a, each: " "}`,
		`{text: a, each: ~}`,
		`{text: a, each: worker.rows}`,
		`{text: a, header: true}`,
		`{text: a, header: true, run: [x]}`,
		`{text: a, header: "true", open: "http://x"}`,
		`{text: a, header: true, post: {url: "http://x"}}`,
		`{text: a, header: " true ", run: [x]}`,
		`{text: a, header: "( (true))", run: [x]}`,
		`{text: a, header: "(true)", menu: [{text: b}]}`,
		`{text: a, header: "true // always a heading", run: [x]}`,
		`{text: a, header: "// always a heading\n( // open\ntrue // close\n)", run: [x]}`,
		`{text: a, header: "true // a heading", menu: [{text: b}]}`,
		`{text: a, header: "true // a heading\n && worker.ok", run: [x]}`,
		`{text: a, header: "// true", when: worker.ok}`,
		`{text: a, header: "worker.ok // true", run: [x]}`,
		`{text: a, header: "true / true", when: worker.ok}`,
		`{text: a, header: "(false)", run: [x]}`,
		`{text: a, header: true, quit: true}`,
		`{text: a, header: true, agent: worker.stop}`,
		`{text: a, header: true, swift: Dash.show}`,
		`{text: a, header: true, window: open}`,
		`{text: a, header: true, menu: [{text: b}]}`,
		`{text: a, header: false, run: [x]}`,
		`{text: a, when: worker.ok}`,
		`{text: a, when: ""}`,
		`{text: a, when: }`,
		`{text: a, run: []}`,
		`{text: a, run: ["", --refresh]}`,
		`{text: a, run: [x, ""]}`,
		`{text: a, run: [x, ~]}`,
		`{text: a, run: [sleep, 5, 0.5, true]}`,
		`{text: a, run: [5]}`,
		`{text: a, run: [true]}`,
		`{text: a, run: [~, x]}`,
		`{text: a, run: [x, [y]]}`,
		`{text: a, run: ["a\0b"]}`,
		`{text: a, run: [printf, "a\0b"]}`,
		`{text: a, run: [LANG=C, 5]}`,
		`{text: a, run: [LANG=C]}`,
		`{text: a, run: [LANG=C, TZ=UTC]}`,
		`{text: a, run: [/opt/build=local]}`,
		`{text: a, run: [LANG=C, /opt/build=local]}`,
		`{text: a, run: [./build=local]}`,
		`{text: a, run: ["{{worker.label}}/build=local"]}`,
		`{text: a, run: ["{{worker.label}}=/tmp"]}`,
		`{text: a, run: ["{=/tmp"]}`,
		`{text: a, run: [LANG=C, ""]}`,
		`{text: a, run: [LANG=C, x]}`,
		`{text: a, run: ["=C", x]}`,
		`{text: a, run: [x, "=C"]}`,
		`{text: a, run: ["LANG={{worker.label}}"]}`,
		`{text: a, run: ["{{worker.ok == true ? 'x' : 'y'}}"]}`,
		`{text: a, run: ["{{worker.ok == true ? 'x' : 'y'}}", a=b]}`,
		`{text: a, post: {url: "localhost:4747/refresh"}}`,
		`{text: a, post: {url: "localhost:{{worker.pid}}/refresh"}}`,
		`{text: a, post: {url: "/{{worker.pid}}"}}`,
		`{text: a, post: {url: "http://localhost:{{worker.pid}}/x"}}`,
		`{text: a, post: {url: "http://localhost:74747/{{worker.pid}}"}}`,
		`{text: a, post: {url: "http://localhost:74747/"}}`,
		`{text: a, post: {url: "http://{{worker.label}}/{{worker.pid}}"}}`,
		`{text: a, post: {url: "{{worker.label}}/refresh"}}`,
		`{text: a, post: {url: "http{{worker.ok ? 's' : ''}}://localhost/"}}`,
		`{text: a, post: {url: "http://localhost:65535/{{worker.pid}}"}}`,
		`{text: a, post: {url: "http://localhost:65536/{{worker.pid}}"}}`,
		`{text: a, post: {url: "http://localhost:0"}}`,
		`{text: a, post: {url: "http://{{worker.label}}:65536/"}}`,
		`{text: a, post: {url: "http://{{worker.ok ? 'a:1' : 'b/2'}}:4747/"}}`,
		`{text: a, post: {url: "http://{{worker.label}}:4747/"}}`,
		`{text: a, post: {url: "http://localhost:80{{worker.pid}}"}}`,
		`{text: a, post: {url: "http://localhost:abcd/{{worker.pid}}"}}`,
		`{text: a, post: {url: "http://a b/{{worker.pid}}"}}`,
		`{text: a, post: {url: "http://{{worker.label}}@{{worker.label}}.local/"}}`,
		`{text: a, post: {url: "http://[::{{worker.pid}}]/"}}`,
		`{text: a, post: {url: "https:{{worker.label}}/reload"}}`,
		`{text: a, post: {url: "http:/{{worker.label}}"}}`,
		`{text: a, post: {url: "HTTP{{worker.label}}"}}`,
		`{text: a, post: {url: "ftp{{worker.label}}://h"}}`,
		`{text: a, post: {url: "1http{{worker.label}}://h"}}`,
		`{text: a, post: {url: "htp{{worker.label}}://localhost:4747/reload"}}`,
		`{text: a, post: {url: "httpss{{worker.label}}"}}`,
		`{text: a, post: {url: "http:x{{worker.label}}"}}`,
		`{text: a, post: {url: " {{worker.label}}"}}`,
		`{text: a, post: {url: "{{'https'}}://"}}`,
		`{text: a, post: {url: "{{'https'}}:///x"}}`,
		`{text: a, post: {url: "{{'https'}}://?q"}}`,
		`{text: a, post: {url: "{{'https'}}://:80/"}}`,
		`{text: a, post: {url: "{{'https'}}://{{worker.label}}/"}}`,
		`{text: a, post: {url: "{{'https'}}://localhost:65536/"}}`,
		`{text: a, post: {url: "{{'https'}}://localhost:65535/"}}`,
		`{text: a, post: {url: "{{'https'}}://[::1]:{{worker.pid}}"}}`,
		`{text: a, post: {url: "{{worker.label}}:/"}}`,
		`{text: a, post: {url: "{{worker.label}}{{worker.label}}://"}}`,
		`{text: a, post: {url: "http://:{{worker.pid}}/"}}`,
		`{text: a, post: {url: "https://example.com/items/%{{worker.label}}"}}`,
		`{text: a, post: {url: "https://example.com/items/%4{{worker.label}}?a=%{{worker.label}}"}}`,
		`{text: a, post: {url: "http://a%{{worker.label}}b/"}}`,
		`{text: a, post: {url: "http://a%C{{worker.label}}/"}}`,
		`{text: a, post: {url: "http://a%4{{worker.label}}/"}}`,
		`{text: a, post: {url: "http://me%{{worker.label}}:%4{{worker.label}}@h/"}}`,
		`{text: a, post: {url: "http://[fe80::1%{{worker.label}}]/"}}`,
		`{text: a, post: {url: "http://h:%{{worker.pid}}/"}}`,
		`{text: a, post: {url: "http://[::1]{{worker.label}}/reload"}}`,
		`{text: a, post: {url: "http://[::1]{{worker.label}}"}}`,
		`{text: a, post: {url: "http://[::1]{{worker.label}}80/reload"}}`,
		`{text: a, post: {url: "http://[{{worker.label}}]:8080/reload"}}`,
		`{text: a, post: {url: "http://[{{worker.label}}]:65536/reload"}}`,
		`{text: a, post: {url: "http://[{{worker.label}}]:{{worker.pid}}/"}}`,
		`{text: a, post: {url: "http://[{{worker.label}}]{{worker.label}}/"}}`,
		`{text: a, post: {url: "http://[{{worker.label}}:{{worker.label}}]/"}}`,
		`{text: a, post: {url: "http://me@[{{worker.label}}%25en0]/"}}`,
		`{text: a, post: {url: "http://[{{worker.label}}/"}}`,
		`{text: a, post: {url: "http://[{{worker.label}}]x/"}}`,
		`{text: a, post: {url: "http://[{{worker.label}}]:x/"}}`,
		`{text: a, post: {url: "http://h:{{worker.pid}}:80/"}}`,
		`{text: a, post: {url: "http://h:65535{{worker.pid}}/"}}`,
		`{text: a, post: {url: "http:///refresh"}}`,
		`{text: a, post: {url: "http:///{{worker.pid}}"}}`,
		`{text: a, post: {url: "http://me@/{{worker.pid}}"}}`,
		`{text: a, post: {url: "http://{{worker.label}}@/x"}}`,
		`{text: a, post: {url: "http://?{{worker.pid}}"}}`,
		`{text: a, post: {url: "http://{{worker.label}}@:80/"}}`,
		`{text: a, post: {url: "http://localhost:70000{{worker.pid}}/reload"}}`,
		`{text: a, post: {url: "http://localhost:65536{{worker.pid}}"}}`,
		`{text: a, post: {url: "http://localhost:655{{worker.pid}}36/"}}`,
		`{text: a, post: {url: "http://localhost:655{{worker.pid}}35/"}}`,
		`{text: a, post: {url: "http://localhost:{{worker.pid}}65535"}}`,
		`{text: a, post: {url: "http://localhost:{{worker.pid}}65536?q"}}`,
		`{text: a, post: {url: "http://localhost:0{{worker.pid}}/"}}`,
		`{text: a, post: {url: "http://localhost:00{{worker.pid}}65536/"}}`,
		`{text: a, post: {url: "http://localhost:6{{worker.pid}}5{{worker.pid}}536/"}}`,
		`{text: a, post: {url: "http://localhost:6{{worker.pid}}5{{worker.pid}}535/"}}`,
		`{text: a, post: {url: "http://localhost:1{{worker.pid}}00000/"}}`,
		`{text: a, post: {url: "http://localhost:7{{worker.pid}}0000/"}}`,
		`{text: a, post: {url: "http://localhost:66{{worker.pid}}000#f"}}`,
		`{text: a, post: {url: "http://localhost:656{{worker.pid}}00/"}}`,
		`{text: a, post: {url: "http://localhost:6554{{worker.pid}}0/"}}`,
		`{text: a, post: {url: "http://{{worker.label}}:0/"}}`,
		`{text: a, post: {url: "http://{{worker.label}}:00"}}`,
		`{text: a, post: {url: "http://{{worker.label}}:65535/"}}`,
		`{text: a, post: {url: "http://[::1]{{worker.label}}:65536/"}}`,
		`{text: a, post: {url: "http://[::{{worker.pid}}]:65536/"}}`,
		`{text: a, post: {url: "http://u:70000{{worker.label}}@h/"}}`,
		`{text: a, post: {url: "http://localhost/a%2"}}`,
		`{text: a, post: {url: "http://localhost/{{worker.pid}}%2"}}`,
		`{text: a, post: {url: "http://localhost/{{worker.pid}}%zz"}}`,
		`{text: a, post: {url: "http://localhost/{{worker.pid}}?%2"}}`,
		`{text: a, post: {url: "http://localhost/{{worker.pid}}#%2"}}`,
		`{text: a, post: {url: "http://localhost/#%2{{worker.pid}}"}}`,
		`{text: a, post: {url: "http://localhost/#%{{worker.pid}}"}}`,
		`{text: a, post: {url: "http://localhost:{{worker.pid}}/%2"}}`,
		`{text: a, post: {url: "http://localhost:{{worker.pid}}/a?%2#b"}}`,
		`{text: a, post: {url: "http://localhost:{{worker.pid}}/a#%2"}}`,
		`{text: a, post: {url: "http://localhost/{{worker.ok ? 'a' : 'b'}}%zz"}}`,
		`{text: a, post: {url: "{{'https'}}://localhost/{{worker.ok ? 'a' : 'b'}}%zz"}}`,
		`{text: a, post: {url: "http://localhost/{{worker.pid}}\nb"}}`,
		`{text: a, post: {url: "http://localhost/?{{worker.pid}}\x7f"}}`,
		`{text: a, post: {url: "http://{{worker.label}}/a b"}}`,
		`{text: a, post: {url: "http://localhost/{{{worker.pid}}"}}`,
		`{text: a, post: {url: "http://localhost/{a}{{worker.pid}}"}}`,
		`{text: a, post: {url: "http://localhost/{{worker.pid}}/{"}}`,
		`{text: a, post: {url: "http://localhost/{{worker.pid}}/{{worker"}}`,
		`{text: a, post: {url: "http://localhost/{{worker.pid}}?{{worker"}}`,
		`{text: a, post: {url: "http://localhost/{%4{{worker.pid}}"}}`,
		`{text: a, post: {url: "http://localhost/{{worker.pid}}/{{ 'a"}}`,
		`{text: a, post: {url: "http://localhost:8080{{worker.label}}refresh"}}`,
		`{text: a, post: {url: "http://localhost:{{worker.label}}refresh"}}`,
		`{text: a, post: {url: "http://localhost{{worker.label}}items:all"}}`,
		`{text: a, post: {url: "{{'https'}}://localhost:8080{{worker.label}}refresh"}}`,
		`{text: a, post: {url: "http://localhost:70000{{worker.label}}refresh"}}`,
		`{text: a, post: {url: "http://localhost:80{{worker.label}}refresh?a=%#b"}}`,
		`{text: a, post: {url: "http://localhost{{worker.label}}a%2"}}`,
		`{text: a, post: {url: "http://localhost{{worker.label}}#%2"}}`,
		`{text: a, post: {url: "http://localhost{{worker.label}}:65536refresh"}}`,
		`{text: a, post: {url: "http://localhost{{worker.label}}:abc/"}}`,
		`{text: a, post: {url: "http://localhost{{worker.label}}:65536/"}}`,
		`{text: a, post: {url: "http://{{worker.label}}:65536{{worker.label}}refresh"}}`,
		`{text: a, post: {url: "http://a b{{worker.label}}c"}}`,
		`{text: a, post: {url: "http://:{{worker.label}}refresh"}}`,
		`{text: a, post: {url: "http://:{{worker.label}}@h{{worker.label}}refresh"}}`,
		`{text: a, post: {url: "http://%4{{worker.label}}refresh"}}`,
		`{text: a, post: {url: "http://h:%{{worker.pid}}refresh"}}`,
		`{text: a, post: {url: "http://[{{worker.label}}]/"}}`,
		`{text: a, post: {url: "http://[{{worker.label}}]:80/"}}`,
		`{text: a, post: {url: "http://[{{worker.label}}en0]/"}}`,
		`{text: a, post: {url: "http://[{{worker.pid}}:{{worker.pid}}]/"}}`,
		`{text: a, post: {url: "http://[1:2:{{worker.pid}}]/"}}`,
		`{text: a, post: {url: "http://[zz{{worker.pid}}]/"}}`,
		`{text: a, post: {url: "http://[{{worker.label}}refresh"}}`,
		`{text: a, post: {url: "http://[::1]{{worker.label}}refresh"}}`,
		`{text: a, post: {url: "http://[::1]:80{{worker.label}}refresh"}}`,
		`{text: a, post: {url: "http://[::1{{worker.label}}/x"}}`,
		`{text: a, post: {url: "http://[::1%25a%{{worker.label}}]/"}}`,
		`{text: a, post: {url: "http://[12345{{worker.label}}]/"}}`,
		`{text: a, post: {url: "http://a<b{{worker.label}}/"}}`,
		`{text: a, post: {url: "http://{{worker.label}}<b>/"}}`,
		`{text: a, post: {url: "http://a]b{{worker.label}}/"}}`,
		`{text: a, post: {url: "http://{{worker.label}}a<b:70000/"}}`,
		`{text: a, post: {url: "http://<{{worker.label}}>:80/"}}`,
		`{text: a, post: {url: "http://h:65536{{worker.pid}}/"}}`,
		`{text: a, post: {url: "http://h:655{{worker.pid}}36/"}}`,
		`{text: a, post: {url: "http://h:0{{worker.pid}}/"}}`,
		`{text: a, post: {url: "http://h:8080{{worker.path}}items"}}`,
		`{text: a, post: {url: "http://h:{{worker.path}}a%20b%{{worker.pid}}?q"}}`,
		`{text: a, post: {url: "http://h:{{worker.path}}a%zz"}}`,
		`{text: a, post: {url: "http://h:80{{worker.path}}a\x01"}}`,
		`{text: a, post: {url: "http://h:8x{{worker.path}}"}}`,
		`{text: a, post: {url: "http://[::1]{{worker.path}}a%zz"}}`,
		`{text: a, post: {url: "http://[::1]{{worker.path}}:65536"}}`,
		`{text: a, post: {url: "http://[::1]:65536{{worker.path}}"}}`,
		`{text: a, post: {url: "http://h:65536{{'/items'}}"}}`,
		`{text: a, header: worker.ok, run: [x]}`,
		`{text: a, header: worker.ok, menu: [{text: b}]}`,
		`{text: a, header: worker.ok, run: [x], key: cmd+r}`,
		`{header: worker.ok, toggle: worker.enabled}`,
		`{text: a, size: 0}`,
		`{text: a, size: "0"}`,
		`{text: a, size: 2}`,
		`{text: a, open: ""}`,
		`{text: a, open: " "}`,
		`{text: a, open: ~}`,
		`{text: a, open: "/tmp/a\0b"}`,
		`{text: a, run: ~}`,
		`{text: a, post: ~}`,
		`{text: a, post: {url: " "}}`,
		`{text: a, agent: ""}`,
		`{text: a, swift: ""}`,
		`{text: a, swift: "Caf\u00e9.\u00f6ffnen"}`,
		`{text: a, swift: "Cafe\u0301.ouvrir2"}`,
		`{text: a, swift: "_A1._b"}`,
		`{text: a, swift: "2A.b"}`,
		`{text: a, swift: Swift.show}`,
		`{text: a, swift: Swifty.show}`,
		`{text: a, swift: swift.show}`,
		`{text: a, swift: "Caf\u00e9.2b"}`,
		`{text: a, swift: "Caf\u00e9 .b"}`,
		`{text: a, swift: "Caf\u00e9.a.b"}`,
		`{text: a, swift: "Caf\u00e9"}`,
		"{text: a, swift: \"`A`.b\"}",
		`{text: a, swift: "A.b-c"}`,
		`{text: a, swift: "A.b[c"}`,
		`{text: a, window: ""}`,
		`{text: a, toggle: ""}`,
		`{text: a, quit: ~}`,
		`{text: a, quit: false}`,
		`{text: 2026}`,
		`{text: a, open: 2026}`,
		`{text: a, enabled: TRUE, run: [x]}`,
		`{text: a, enabled: "", run: [x]}`,
		`{text: a, enabled: ~, run: [x]}`,
		`{text: a, header: " "}`,
		`{text: a, separator: ""}`,
		`{text: a, separator: ~}`,
		`{text: a, each: ""}`,
		`{text: a, each: ~}`,
		`{text: a, each: 5}`,
		`{text: ~}`,
		`{text: ~, run: [x]}`,
		`{text: a, weight: ~}`,
		`{text: a, subtitle: ~}`,
		`{text: a, subtitle: ""}`,
		`{text: a, post: {url: ~}}`,
		`{text: "", icon: circle, agent: worker.stop}`,
		`{text: ~, agent: worker.stop}`,
		`{text: ~, toggle: worker.enabled}`,
		`{toggle: "!worker.enabled"}`,
		`{toggle: "! worker.enabled"}`,
		`{toggle: " worker.enabled "}`,
		`{toggle: "worker .enabled"}`,
		`{toggle: "!!worker.enabled"}`,
		`{toggle: self.worker.enabled}`,
		`{toggle: "!self.worker.enabled"}`,
		`{agent: self.worker.stop}`,
		`{agent: worker.stop}`,
	} {
		agreeOnItem(t, item)
	}
}

// Every field that takes a {{ }} hole takes the ones node.HoleEnd closes, however
// the CEL in them is written. None is a literal alone: perch reads one of those,
// and may refuse what it says, where a pattern cannot.
func TestSchemaAgreesWithTheParserOnHoles(t *testing.T) {
	for _, hole := range []string{
		`{{ it.name == 'O\'Reilly' ? 'a' : 'b' }}`,
		`{{ it.name == "say \"}}\"" ? 'a' : 'b' }}`,
		"{{\n  'http://localhost:4747/reload' + it.name\n}}",
		`{{ {'a': 'b'}['a'] }}`,
		`{{ {'a': {'b': 'c'} }['a']['b'] }}`,
		"{{ it.name // the author's\n }}",
		"{{ it.name // the author's }}",
		"{{ it.a / it.b }}",
		`{{ '''it's }} here''' + it.name }}`,
		`{{ """a "quoted" }}""" + it.name }}`,
		`{{ r'C:\' + it.name }}`,
		`{{ r"""\d\""" + it.name }}`,
		"{{ it.`api//v1`.contains('}}') }}",
		"{{ it.`api/v1` }}",
		"{{ it.` // the author's }}",
		`{{ 'left open }}`,
		`{{ it.name }`,
		`{{ it.name }}}`,
		`{{ it.name }} b`,
		"{{ it.name // the author's }}{{ it.name // the author's }}",
	} {
		q := strconv.Quote(hole)
		for _, item := range []string{
			`{text: a, icon: {asset: ` + q + `}}`,
			`{text: a, icon: {symbol: b, fg: ` + q + `}}`,
			`{text: a, weight: ` + q + `}`,
			`{text: a, badges: [{text: b, at: ` + q + `}]}`,
			`{text: a, badges: [{text: b, plain: ` + q + `}]}`,
			`{text: a, post: {url: ` + q + `}}`,
			`{text: a, post: {url: ` + strconv.Quote("http://localhost:"+hole+"/") + `}}`,
		} {
			agreeOnItem(t, item)
		}
	}
	for _, run := range []string{`{{ 'O\'Reilly' + it.name }}A=b`, `{{ 'O\'Reilly' == it.name }}`} {
		agreeOnItem(t, `{text: a, run: [`+strconv.Quote(run)+`]}`)
	}
}

// A literal means the same quoted or not, so a range holds for both.
func TestSchemaAgreesWithTheParserOnQuotedNumbers(t *testing.T) {
	for _, v := range []string{
		"", " ", "0", "-0", "-0.0", "+0", "0.5", "-0.5", ".5", "-3", "1", "1.0", "1.25", "2", "5.99", "5.99999999999999999999",
		"6", "+6", "006", " 12 ", "15", "15.0", "15.5", "16", "32", "32.0", "32.", "32.5", "32.00000000000000000001", "33", "36", "+36", "100",
		"nan", "NaN", "-nan", "inf", "-Inf", "+infinity", "info", "worker.ok ? 40 : 12", "40 - worker.pid",
	} {
		q := strconv.Quote(v)
		agreeOnItem(t, `{text: a, size: `+q+`}`)
		agreeOnItem(t, `{text: a, indent: `+q+`}`)
		agreeOnFile(t, "opacity: "+q, `
app: {name: a, id: dev.a, icon: circle, interval: 1s, tint: {color: teal, opacity: `+q+`}}
`)
	}
}

func TestSchemaAgreesWithTheParserOnWhatAClickDoes(t *testing.T) {
	does := append([]string{`quit: true`, `window: open`, `toggle: worker.enabled`, `menu: [{text: b}]`}, actions...)
	for i, one := range does {
		agreeOnItem(t, `{text: a, `+one+`}`)
		if one != `quit: true` {
			agreeOnItem(t, `{text: a, `+one+`, quit: false}`)
		}
		agreeOnItem(t, `{text: a, `+one+`, header: true}`)
		agreeOnItem(t, `{text: a, `+one+`, header: worker.ok}`)
		for _, other := range does[i+1:] {
			agreeOnItem(t, `{text: a, `+one+`, `+other+`}`)
		}
	}
	for _, item := range []string{
		`{text: a, menu: [], run: [x]}`,
		`{text: a, menu: [], toggle: worker.enabled}`,
		`{text: a, menu: [], header: true}`,
	} {
		agreeOnItem(t, item)
	}
}

// An item that acts has to show something to click.
func TestSchemaAgreesWithTheParserOnBlankRows(t *testing.T) {
	for _, does := range append([]string{`quit: true`, `quit: false`, `window: open`, `toggle: worker.enabled`, `menu: [{text: b}]`}, actions...) {
		agreeOnItem(t, `{`+does+`}`)
		agreeOnItem(t, `{text: "", `+does+`}`)
	}
	for _, beside := range []string{
		`text: " "`, `text: "{{worker.label}}"`, `icon: circle`, `subtitle: ""`, `subtitle: b`,
		`badges: []`, `badges: [{text: b}]`, `badges: [{text: "\n"}]`, `badges: worker.badges`, `text: "", icon: circle`,
	} {
		agreeOnItem(t, `{run: [x], `+beside+`}`)
	}
}

func TestSchemaAgreesWithTheParserOnFields(t *testing.T) {
	for _, action := range append([]string{`quit: true`, `quit: false`, `window: open`, `toggle: worker.enabled`}, actions...) {
		agreeOnItem(t, `{field: Search, `+action+`}`)
	}
	for _, item := range []string{
		`{field: Search}`,
		`{field: ""}`,
		`{field: "", run: [x]}`,
		`{field: ~, run: [x]}`,
		`{field: true, run: [x]}`,
		`{field: "", text: a, run: [x]}`,
		`{field: "", text: a}`,
		`{field: "", text: a, icon: circle, agent: worker.stop}`,
	} {
		agreeOnItem(t, item)
	}
	for _, beside := range []string{
		`text: a`, `text: ""`, `icon: circle`, `badges: [{text: b}]`, `badges: []`, `badges: worker.badges`,
		`size: 0`, `indent: 0`, `weight: bold`, `subtitle: b`, `subtitle: ""`, `key: cmd+r`,
		`header: false`, `header: ""`, `enabled: true`, `enabled: ""`, `menu: [{text: b}]`, `menu: []`,
		`when: worker.ok`, `each: worker.rows`, `separator: true`, `quit: false`,
	} {
		agreeOnItem(t, `{field: Search, run: [x], `+beside+`}`)
	}
}

func TestSchemaAgreesWithTheParserOnShortcuts(t *testing.T) {
	for _, item := range []string{
		`{text: a, key: cmd+r}`,
		`{text: a, key: cmd+r, run: [x]}`,
		`{text: a, key: cmd+r, quit: true}`,
		`{text: a, key: cmd+r, quit: false}`,
		`{text: a, key: cmd+r, toggle: worker.enabled}`,
		`{text: a, key: cmd+r, menu: [{text: b}]}`,
		`{text: a, key: cmd+r, menu: [], run: [x]}`,
		`{text: a, key: cmd+r, each: worker.rows, run: [x]}`,
		`{text: a, key: "", run: [x]}`,
		`{text: a, key: ~, run: [x]}`,
		`{text: a, key: cmd+r, each: "", run: [x]}`,
		`{text: a, key: cmd+r, header: false, run: [x]}`,
		`{text: a, key: cmd+r, header: "", run: [x]}`,
		`{text: a, key: cmd+r, header: "false", run: [x]}`,
		`{text: a, key: cmd+r, header: "(false)", run: [x]}`,
		`{text: a, key: cmd+r, header: worker.ok, run: [x]}`,
		`{text: a, header: false, toggle: worker.enabled}`,
		`{text: a, header: "(false)", toggle: worker.enabled}`,
		`{text: a, header: "false // no heading", toggle: worker.enabled}`,
		`{text: a, header: true, toggle: worker.enabled}`,
		`{text: a, header: "!false", toggle: worker.enabled}`,
	} {
		agreeOnItem(t, item)
	}
}

func TestSchemaAgreesWithTheParserOnGutters(t *testing.T) {
	for _, item := range []string{
		`{text: a, gutter: false}`,
		`{text: a, gutter: true}`,
		`{text: a, gutter: false, menu: []}`,
		`{text: a, gutter: false, menu: [], run: [x]}`,
		`{text: a, gutter: false, menu: [outlet]}`,
		`{text: a, gutter: false, menu: [{text: b}, separator]}`,
		`{text: a, gutter: false, menu: [{toggle: worker.enabled}]}`,
		`{text: a, gutter: true, menu: [{toggle: worker.enabled}]}`,
	} {
		agreeOnItem(t, item)
	}
}

func TestSchemaAgreesWithTheParserOnTheMenusGutter(t *testing.T) {
	for _, gutter := range []string{`false`, `true`} {
		for _, menu := range []string{
			`[{toggle: worker.enabled}]`,
			`[outlet, separator, {text: a}, {toggle: worker.enabled}]`,
			`[{text: a, menu: [{toggle: worker.enabled}]}]`,
			`[{text: a}]`,
			`[]`,
		} {
			agreeOnFile(t, gutter+" "+menu, `
app: {name: a, id: dev.a, icon: circle, interval: 1s, gutter: `+gutter+`}
watch: {worker: {launchagent: dev.a.worker}}
menu: `+menu+`
`)
		}
	}
}

func TestAgentPatternTakesPaths(t *testing.T) {
	doc := decoded(t)
	cases := map[string]bool{
		"worker.start": true, "daemon.agent.stop": true, "self.agent.restart": false, "self.stop": false, "selfish.stop": true,
		"worker": false, "a.b.c.start": false, "worker.reload": false,
	}
	for _, path := range []string{
		"definitions.menu.items.oneOf.1.properties.agent",
		"properties.app.properties.quit.items.properties.buttons.items.properties.agent",
	} {
		field := walk(t, doc, path)
		for v, want := range cases {
			if takes(t, doc, field, v) != want {
				t.Errorf("%s: %q: takes it = %v, want %v", path, v, !want, want)
			}
		}
	}
}

// A template fills ${param} into every scalar before parsing, so its schema
// takes a hole wherever the menubar.yaml schema takes a scalar.
func TestTemplateScalarsAllowAParam(t *testing.T) {
	doc := templateDecoded(t)
	for path, values := range map[string]map[string]bool{
		"properties.watch.additionalProperties.properties.launchagent": {
			"${label}": true, "dev.x.${name}": true, "dev.example.worker": true, "dev example": false,
		},
		"properties.watch.additionalProperties.properties.json": {"${decode}": true, "yes": false},
		"definitions.tint": {"${color}": true, "teal": true, "plaid": false,
			"$${color}": false, "$$${color}": false, "$${a}${b}": true, "#${rgb}": true},
		"definitions.iconColor": {"${color}": true, "teal": true, "#ff0000": true, "{{it.fg}}": true, "plaid": false},
		"definitions.templateMenu.items.anyOf.0.oneOf.1.properties.weight": {"${emphasis}": true, "bold": true, "{{it.w}}": true, "chunky": false},
		"definitions.templateMenu.items.anyOf.0.oneOf.1.properties.window": {"${verb}": true, "open": true, "shut": false},
	} {
		for v, want := range values {
			if got := takes(t, doc, walk(t, doc, path), v); got != want {
				t.Errorf("%s: %q: matches = %v, want %v", path, v, got, want)
			}
		}
	}

	main := decoded(t)
	if takes(t, main, walk(t, main, "properties.watch.additionalProperties.properties.launchagent"), "${label}") {
		t.Error("JSON()'s launchagent takes a ${param}, which no launchd label holds")
	}
}

// An editor drops a schema that is not valid draft-07, so a $ref that resolves
// to nothing or a null description costs every check in the file.
func TestSchemasAreSoundDraft07(t *testing.T) {
	for name, doc := range map[string]map[string]any{"JSON": decoded(t), "TemplateJSON": templateDecoded(t)} {
		var check func(v any, path string)
		check = func(v any, path string) {
			switch v := v.(type) {
			case map[string]any:
				for key, sub := range v {
					at := path + "." + key
					if sub == nil {
						t.Errorf("%s%s is null", name, at)
					}
					if ref, ok := sub.(string); ok && key == "$ref" {
						walk(t, doc, strings.ReplaceAll(strings.TrimPrefix(ref, "#/"), "/", "."))
					}
					check(sub, at)
				}
			case []any:
				for i, sub := range v {
					check(sub, path+"."+strconv.Itoa(i))
				}
			}
		}
		check(doc, "")
	}
}

// A field one value would refuse is not refused for a ${param}, which may be
// filled with another.
func TestTemplateItemsAllowAParamBesideAFieldThatLimitsIt(t *testing.T) {
	templateTakes(t, "definitions.templateMenu", map[string]bool{
		`[{text: a, badges: [{text: b, plain: true, bg: "${bg}"}]}]`:    true,
		`[{text: a, badges: [{text: b, plain: "${plain}", bg: teal}]}]`: true,
		`[{text: a, badges: [{text: b, plain: true, bg: teal}]}]`:       false,
		`[{text: a, header: "${heading}", run: [x]}]`:                   true,
		`[{text: a, header: true, run: [x]}]`:                           false,
		`[{text: a, quit: "${quits}", run: [x]}]`:                       true,
		`[{text: a, quit: "${quits}", key: cmd+r}]`:                     true,
		`[{text: a, key: "${key}"}]`:                                    true,
		`[{text: a, key: cmd+r}]`:                                       false,
		`[{field: Search, run: [x], subtitle: "${note}"}]`:              true,
		`[{field: Search, subtitle: "${note}"}]`:                        false,
		`[{field: "${hint}", run: [x]}]`:                                true,
		`[{field: "${hint}", text: a}]`:                                 false,
		`[{text: a, quit: true, open: "${page}"}]`:                      false,
		`[{text: a, size: "${size}", indent: "${depth}"}]`:              true,
		`[{text: a, size: "36"}]`:                                       false,
	})
}

// A template sees only self, so an agent: or toggle: naming a watch any other way
// is refused once it is used.
func TestTemplateTargetsNameSelf(t *testing.T) {
	templateTakes(t, "definitions.templateMenu", map[string]bool{
		`[{agent: self.worker.stop}]`:                        true,
		`[{agent: worker.stop}]`:                             false,
		`[{agent: daemon.worker.stop}]`:                      false,
		`[{agent: self.stop}]`:                               false,
		`[{agent: "self.${name}.stop"}]`:                     true,
		`[{agent: "${target}"}]`:                             true,
		`[{toggle: self.worker.enabled}]`:                    true,
		`[{toggle: "! self.worker.enabled"}]`:                true,
		`[{toggle: worker.enabled}]`:                         false,
		`[{toggle: "!worker.enabled"}]`:                      false,
		`[{toggle: "!${target}.enabled"}]`:                   true,
		`[{text: a, menu: [{agent: worker.stop}]}]`:          false,
		`[{text: a, menu: [{toggle: self.worker.enabled}]}]`: true,
	})
}

func TestTemplateLaunchAgentPatternTakesService(t *testing.T) {
	src, ok := shipped.Source("service")
	if !ok {
		t.Fatal("perch ships no service template")
	}
	var doc struct {
		Watch struct {
			Agent struct {
				LaunchAgent string `yaml:"launchagent"`
			} `yaml:"agent"`
		} `yaml:"watch"`
	}
	if err := yaml.Unmarshal(src, &doc); err != nil {
		t.Fatal(err)
	}
	label := doc.Watch.Agent.LaunchAgent
	if label == "" {
		t.Fatal("service.yaml: watch.agent.launchagent is empty")
	}
	tmpl := templateDecoded(t)
	if !takes(t, tmpl, walk(t, tmpl, "properties.watch.additionalProperties.properties.launchagent"), label) {
		t.Errorf("the template schema refuses service.yaml's launchagent %q", label)
	}
}

func TestSchemaAgreesWithTheParserOnWatches(t *testing.T) {
	for _, watch := range []string{
		`{run: [x], timeout: 2m, json: true, shape: {n: int}}`,
		`{run: ["KEY{{a=b}}"]}`,
		`{run: ["KEY{{a=b}}", tool]}`,
		`{run: ["{{name=value}}"]}`,
		`{run: ["LANG={{locale}}", "{{profile=dev}}"]}`,
		`{run: ["{{x}}/a=b"]}`,
		`{run: ["/opt/{{x}}=b"]}`,
		`{run: ["=b"]}`,
		`{run: ["a\n=b"]}`,
		`{run: [" ", LANG=C]}`,
		`{run: [docker, ps, --format, "{{json .}}"]}`,
		`{http: "http://x", json: true, shape: {n: int}}`,
		`{http: "http://x", timeout: 2m}`,
		`{exists: /tmp/x, timeout: 2m}`,
		`{launchagent: dev.a.x, timeout: 2m}`,
		`{exists: /tmp/x}`,
		`{exists: ""}`,
		`{exists: " "}`,
		`{exists: "/tmp/a\0b"}`,
		`{exists: null}`,
		`{exists: false}`,
		`{exists: /tmp/x, plist: ""}`,
		`{exists: /tmp/x, timeout: ""}`,
		`{exists: /tmp/x, json: null}`,
		`{exists: /tmp/x, json: true}`,
		`{exists: /tmp/x, json: false}`,
		`{launchagent: dev.a.x, json: true}`,
		`{launchagent: dev.a.x, json: false}`,
		`{launchagent: dev.a.x, plist: ~/x.plist}`,
		`{run: [x], plist: ~/x.plist}`,
		`{launchagent: dev.a.x, plist: ""}`,
		`{launchagent: dev.a.x, plist: 5}`,
		`{launchagent: dev.a.x, plist: "/tmp/a\0.plist"}`,
		`{launchagent: ""}`,
		`{run: [x], plist: ""}`,
		`{run: [x], timeout: ""}`,
		`{run: [x], json: null}`,
		`{run: [x], json: "yes"}`,
		`{run: [x], http: ""}`,
		`{run: null, exists: /tmp/x}`,
		`{run: null}`,
		`{run: [x, null, y]}`,
		`{run: [LANG=C]}`,
		`{run: [LANG=C, x]}`,
		`{run: ["=C", x]}`,
		`{run: [x, "=C"]}`,
		`{run: [/opt/build=local]}`,
		`{run: [""]}`,
		`{run: ["{{MODE=prod}}"]}`,
		`{run: ["FILTER={{name=value}}", tool]}`,
		`{http: ""}`,
		`{run: [x], shape: {n: int}}`,
		`{run: [x], json: false, shape: {n: int}}`,
	} {
		agreeOnFile(t, watch, `
app: {name: a, id: dev.a, icon: circle, interval: 1s}
watch: {w: `+watch+`}
`)
	}
}

// A condition is a string, so that one written false is not read as an
// expression that never holds.
func TestSchemaAgreesWithTheParserOnConditions(t *testing.T) {
	for _, cond := range []string{`w.ok`, `false`, `"false"`, `1`, `"1"`, `""`, `" "`, `[w.ok]`} {
		for _, at := range []string{
			"menu: [{text: a, when: " + cond + "}]",
			"status: [{when: " + cond + ", dim: true}]",
			"state: [{up: " + cond + "}, {down: }]",
		} {
			agreeOnFile(t, at, `
app: {name: a, id: dev.a, icon: circle, interval: 1s}
watch: {w: {run: [x]}}
`+at+`
`)
		}
		quit := `[{when: ` + cond + `, confirm: Stop it}, {confirm: Quit now}]`
		agreeOnFile(t, quit, `
app: {name: a, id: dev.a, icon: circle, interval: 1s, quit: `+quit+`}
watch: {w: {run: [x]}}
`)
	}
}

// yaml.v3 reads a null, and YAML 1.1's yes and off, into a Go bool.
func TestSchemaAgreesWithTheParserOnBooleans(t *testing.T) {
	for _, v := range []string{`true`, `false`, `null`, `yes`, `"yes"`, `off`, `"true"`} {
		for _, item := range []string{
			`{text: a, quit: ` + v + `}`,
			`{text: a, gutter: ` + v + `, menu: [{text: b}]}`,
			`{text: a, badges: [{text: b, plain: ` + v + `}]}`,
		} {
			agreeOnItem(t, item)
		}
		for _, file := range []string{
			`{name: a, id: dev.a, icon: circle, interval: 1s, gutter: ` + v + `}`,
			`{name: a, id: dev.a, icon: circle, interval: 1s, tint: {color: teal, menu: ` + v + `}}`,
			"{name: a, id: dev.a, icon: circle, interval: 1s}\nstatus: [{icon: circle, dim: " + v + `}]`,
		} {
			agreeOnFile(t, file, "app: "+file+"\n")
		}
	}
}

// Draft-07 cannot say which entry is last, so a fallback written too early is
// the build's to refuse; a list with none is the schema's too.
func TestSchemaAgreesWithTheParserOnFallbacks(t *testing.T) {
	for _, states := range []string{
		`[]`,
		`[{up: }]`,
		`[{up: w.ok}, {down: }]`,
		`[{up: w.ok}]`,
		`[{up: w.ok}, {down: "!w.ok"}]`,
	} {
		agreeOnFile(t, states, `
app: {name: a, id: dev.a, icon: circle, interval: 1s}
watch: {w: {run: [x]}}
state: `+states+`
`)
	}
	for _, rules := range []string{
		`[]`,
		`[{confirm: Quit now}]`,
		`[{confirm: " "}]`,
		`[{confirm: ""}]`,
		`[{confirm: ~}]`,
		`[{confirm: Quit now, detail: ""}]`,
		`[{confirm: Quit now, detail: ~}]`,
		`[{confirm: Quit now, buttons: ~}]`,
		`[{confirm: Quit now, buttons: ""}]`,
		`[{confirm: Quit now, buttons: {text: b}}]`,
		`[{confirm: Quit now, buttons: []}]`,
		`[{when: w.ok, confirm: Stop it}, {confirm: Quit now}]`,
		`[{when: w.ok, confirm: Stop it}]`,
	} {
		agreeOnFile(t, rules, `
app: {name: a, id: dev.a, icon: circle, interval: 1s, quit: `+rules+`}
watch: {w: {run: [x]}}
`)
	}
}

func TestSchemaAgreesWithTheParserOnTints(t *testing.T) {
	for _, tint := range []string{
		`teal`,
		`{color: teal, size: medium, corner: top-left}`,
		`{color: teal, style: dot, size: medium}`,
		`{color: teal, style: chip, size: medium}`,
		`{color: teal, style: glyph, corner: top-left}`,
		`{color: teal, style: chip, wrap: all}`,
		`{color: teal, style: accent, wrap: icon}`,
		`{color: teal, wrap: all}`,
		`{color: teal, opacity: 0}`,
		`{color: teal, opacity: 1}`,
		`{color: teal, opacity: 1.5}`,
		`{color: teal, opacity: -0.5}`,
		`{color: teal, opacity: " "}`,
		`{color: teal, opacity: "w.ok ? 1.0 : 0.5"}`,
		`{color: "#112233", opacity: 0.5}`,
		`{color: "#11223344", opacity: 0.5}`,
		`{color: "#11223344", style: chip}`,
	} {
		agreeOnFile(t, tint, `
app: {name: a, id: dev.a, icon: circle, interval: 1s, tint: `+tint+`}
watch: {w: {run: [x]}}
`)
	}
	for _, look := range []string{
		`icon: {asset: o}, tint: teal`,
		`icon: {asset: o}, tint: {color: teal, style: chip}`,
		`icon: {asset: o}, tint: {color: teal, style: glyph}`,
		`icon: circle, tint: {color: teal, style: accent}`,
	} {
		agreeOnFile(t, "app: "+look, `
app: {name: a, id: dev.a, interval: 1s, `+look+`}
`)
		agreeOnFile(t, "status: "+look, `
app: {name: a, id: dev.a, icon: circle, interval: 1s}
status: [{`+look+`}]
`)
	}
}

func TestTemplateArgvAllowsAParam(t *testing.T) {
	templateTakes(t, "definitions.argv", map[string]bool{
		`["${tool}"]`:                    true,
		`[sleep, "${seconds}"]`:          true,
		`["${tool}", ~]`:                 false,
		`["${tool}", "a\0b"]`:            false,
		`[LANG=C, "${tool}", 5]`:         true,
		`["${bin}=debug"]`:               true,
		`["{{self.w.dir}}${bin}=debug"]`: true,
		`["$${bin}=debug"]`:              false,
		`["LANG=${lang}"]`:               false,
		`["x${bin}=debug"]`:              false,
	})
	templateTakes(t, "definitions.watchArgv", map[string]bool{
		`["${tool}"]`:                  true,
		`[sleep, "${seconds}"]`:        true,
		`["${tool}", ~]`:               false,
		`["${tool}", "a\0b"]`:          false,
		`[LANG=C, "${tool}", 5]`:       true,
		`["${bin}=debug"]`:             true,
		`["{{name=value}}"]`:           false,
		`["{{name}}${bin}=debug"]`:     false,
		`["{{name=value}}", "${bin}"]`: true,
	})
}

// A status rule replaces the icon and the tint separately, so either can meet the
// other's app-wide value.
func TestSchemaAgreesWithTheParserOnInheritedLooks(t *testing.T) {
	looks := []string{
		`icon: circle`, `icon: {asset: o}`,
		`tint: teal`, `tint: {color: teal, style: chip}`, `tint: {color: teal, style: glyph}`, `tint: {color: teal, style: accent}`,
		`icon: {asset: o}, tint: {color: teal, style: dot}`, `icon: circle, tint: {color: teal, style: glyph}`,
	}
	for _, app := range []string{
		`icon: circle`, `icon: {asset: o}`, `icon: {asset: o}, tint: {color: teal, style: chip}`,
		`icon: circle, tint: teal`, `icon: circle, tint: {color: teal, style: glyph}`, `icon: circle, tint: {color: teal, style: accent}`,
	} {
		for _, rule := range looks {
			agreeOnFile(t, app+" / "+rule, `
app: {name: a, id: dev.a, interval: 1s, `+app+`}
watch: {w: {run: [x]}}
status: [outlet, {when: w.ok, dim: true}, {`+rule+`}]
`)
		}
	}
}

func TestTemplateTintsAllowAParam(t *testing.T) {
	templateTakes(t, "definitions.tint", map[string]bool{
		`{color: "${color}", opacity: 0.5}`:               true,
		`{color: teal, style: "${style}", size: medium}`:  true,
		`{color: teal, style: "${style}", wrap: all}`:     true,
		`{color: teal, style: chip, opacity: "${faint}"}`: true,
		`{color: teal, wrap: "${wrap}"}`:                  false,
	})
}

// actions is each action a quit button takes, as YAML; a menu item takes two more.
var actions = []string{`run: [x]`, `open: /tmp`, `post: {url: "http://x"}`, `agent: worker.stop`, `swift: Dash.show`}

func TestSchemaAgreesWithTheParserOnQuitButtons(t *testing.T) {
	buttons := []string{`{text: b}`, `{text: true}`, `{text: b, open: 2026}`, `{text: ""}`, `{text: ~}`, `{run: [x]}`, `{text: " "}`, `{text: Cancel}`, `{text: " cancel "}`, `{text: Cancel Jobs}`}
	for i, one := range actions {
		buttons = append(buttons, `{text: b, `+one+`}`)
		for _, other := range actions[i+1:] {
			buttons = append(buttons, `{text: b, `+one+`, `+other+`}`)
		}
	}
	for _, beside := range []string{`enabled: false`, `icon: circle`, `badges: []`, `size: 15`, `key: cmd+r`, `header: false`, `toggle: worker.enabled`, `quit: false`, `each: ""`} {
		buttons = append(buttons, `{text: b, `+beside+`}`)
	}
	for _, button := range buttons {
		agreeOnFile(t, button, `
app: {name: a, id: dev.a, icon: circle, interval: 1s, quit: [{confirm: Quit now, buttons: [`+button+`]}]}
watch: {worker: {launchagent: dev.a.worker}}
`)
	}
}

func TestSchemaAgreesWithTheParserOnZoom(t *testing.T) {
	for _, zoom := range []string{
		`{min: 0.5, max: 2, step: 0.1}`,
		`{min: 1, max: 1, step: 0.1}`,
		`{min: 1.0, max: 1.0, step: 0.1}`,
		`{min: 1, max: 2, step: 0.1}`,
		`{min: 0.5, max: 1, step: 0.1}`,
		`{min: 1.25, max: 2, step: 0.1}`,
		`{min: 0.5, max: 0.9, step: 0.1}`,
		`null`,
	} {
		agreeOnFile(t, zoom, `
app: {name: a, id: dev.a, icon: circle, interval: 1s}
window: {url: "http://localhost:4747", zoom: `+zoom+`}
`)
	}
}

// A window's menus answer their shortcuts, which a hotkey would take from them.
func TestSchemaAgreesWithTheParserOnTheWindowsShortcuts(t *testing.T) {
	keys := []string{"cmd+shift+space", "cmd+shift+q", "cmd+shift+0", "cmd+opt+w", "cmd+ctrl+q", "ctrl+q", "cmd+=", "cmd+k", "cmd+shift+-", "cmd+opt+shift+z", "f5"}
	for _, s := range (&spec.Window{Zoom: &spec.Zoom{}}).Shortcuts() {
		mods := []string{"cmd"}
		if s.Keys.Opt {
			mods = append(mods, "opt")
		}
		if s.Keys.Shift {
			mods = append(mods, "shift")
		}
		if s.Keys.Ctrl || len(mods) > 2 {
			t.Fatalf("%s: this test spells only cmd with opt or shift", s.Keys)
		}
		keys = append(keys, strings.Join(mods, "+")+"+"+s.Keys.Key)
		if len(mods) == 2 {
			keys = append(keys, mods[1]+"+"+mods[0]+"+"+s.Keys.Key)
		}
	}
	for _, key := range keys {
		for _, window := range []string{
			"",
			`window: {url: "http://localhost:4747"}`,
			`window: {url: "http://localhost:4747", zoom: {min: 0.5, max: 2, step: 0.1}}`,
		} {
			agreeOnFile(t, key+" "+window, `
app: {name: a, id: dev.a, icon: circle, interval: 1s, hotkey: `+strconv.Quote(key)+`}
`+window+`
`)
		}
	}
}

func TestSchemaAgreesWithTheParserOnStringsWithADefault(t *testing.T) {
	for _, v := range []string{`null`, `""`, `a`, `off`, `5`, `"{{w.name}}"`, `"{a}"`} {
		agreeOnFile(t, "title: "+v, `
app: {name: a, id: dev.a, icon: circle, interval: 1s}
window: {url: "http://localhost:4747", title: `+v+`}
`)
		agreeOnFile(t, "sign: "+v, `
app: {name: a, id: dev.a, icon: circle, interval: 1s, sign: `+v+`}
`)
	}
}

// The window is set up from fixed strings, so a hole in one would show its source.
// Braces that make no whole hole are text.
func TestSchemaAgreesWithTheParserOnWindowHoles(t *testing.T) {
	for _, v := range []string{"a {{w.out}}", "{{w.out}}", "a {{b", "a }} b", "{{ '}}' }}"} {
		q := strconv.Quote(v)
		agreeOnFile(t, "title: "+v, `
app: {name: a, id: dev.a, icon: circle, interval: 1s}
window: {url: "http://localhost:4747", title: `+q+`}
`)
		agreeOnFile(t, "url query: "+v, `
app: {name: a, id: dev.a, icon: circle, interval: 1s}
window: {url: `+strconv.Quote("http://localhost:4747/?q="+v)+`}
`)
	}
}

// A qualifier may be a ${param} where its kind takes one. On any other kind the
// key is refused whatever the param holds.
func TestTemplateWatchesAllowAParamForAQualifier(t *testing.T) {
	templateTakes(t, "properties.watch.additionalProperties", map[string]bool{
		`{run: [x], json: "${json}", shape: {n: int}}`:    true,
		`{exists: /tmp/x, json: "${json}"}`:               false,
		`{exists: /tmp/x, plist: "${plist}"}`:             false,
		`{launchagent: dev.a.x, plist: "${plist}"}`:       true,
		`{exists: /tmp/x, timeout: "${timeout}"}`:         false,
		`{run: [x], timeout: "${timeout}"}`:               true,
		`{exists: /tmp/x, json: true}`:                    false,
		`{run: [x], shape: {n: int}, timeout: "${long}"}`: false,
	})
}

// agreeOnItem checks one menu item, written as YAML, in an otherwise good file.
func agreeOnItem(t *testing.T, item string) {
	t.Helper()
	src := `
app: {name: a, id: dev.a, icon: circle, interval: 1s}
watch: {worker: {launchagent: dev.a.worker}}
window: {url: "http://localhost:4747"}
menu: [` + item + `]
`
	agreeOnFile(t, item, src)
}

// agreeOnFile checks a whole menubar.yaml, reported as value.
func agreeOnFile(t *testing.T, value, src string) {
	t.Helper()
	var doc map[string]any
	if err := yaml.Unmarshal([]byte(src), &doc); err != nil {
		t.Fatalf("%s: %v", value, err)
	}
	schema := decoded(t)
	agree(t, value, func(string) bool { return takes(t, schema, schema, doc) }, src)
}

// templateTakes checks which values, written as YAML, the part of the template
// schema at path takes.
func templateTakes(t *testing.T, path string, values map[string]bool) {
	t.Helper()
	doc := templateDecoded(t)
	for src, want := range values {
		var v any
		if err := yaml.Unmarshal([]byte(src), &v); err != nil {
			t.Fatal(err)
		}
		if got := takes(t, doc, walk(t, doc, path), v); got != want {
			t.Errorf("%s: the template schema takes it = %v, want %v", src, got, want)
		}
	}
}

func agree(t *testing.T, value string, allowed func(string) bool, doc string) {
	t.Helper()
	_, err := spec.Parse([]byte(doc))
	if takes, matches := err == nil, allowed(value); takes != matches {
		t.Errorf("%q: perch takes it = %v, the schema takes it = %v (%v)", value, takes, matches, err)
	}
}
