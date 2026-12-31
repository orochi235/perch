package spec

import (
	"fmt"
	"slices"
	"strings"
	"testing"
)

// fakeTemplates stands in for a repo's menubar/templates/ and perch's own.
type fakeTemplates map[string]string

func (f fakeTemplates) Template(name string) ([]byte, string, bool, error) {
	src, ok := f[name]
	return []byte(src), "templates/" + name + ".yaml", ok, nil
}

func (f fakeTemplates) Names() []string {
	var out []string
	for name := range f {
		out = append(out, name)
	}
	slices.Sort(out)
	return out
}

const useHead = `
app: {name: w, id: dev.example.w, icon: circle, interval: 10s}
`

const agentTemplate = `
params:
  label: ~
  noun: Service
watch:
  agent:
    launchagent: ${label}
state:
  - stopped: "!self.agent.loaded"
  - running:
`

func parseWith(t *testing.T, doc string, src fakeTemplates) *Spec {
	t.Helper()
	s, err := ParseWith([]byte(doc), src)
	if err != nil {
		t.Fatalf("ParseWith: %v", err)
	}
	return s
}

func TestAnUnquotedParamCanFillDim(t *testing.T) {
	src := fakeTemplates{"d": "params: {faint: ~}\nwatch: {w: {exists: /tmp}}\nstatus:\n  default:\n    - when: self.w.ok\n      dim: ${faint}\n"}
	s := parseWith(t, useHead+"use: {u: {d: {faint: true}}}\n", src)
	if len(s.Status) != 1 || !s.Status[0].Dim {
		t.Errorf("status = %+v, want one dimmed rule", s.Status)
	}
}

func TestAParamFillsAConditionOnlyAsAString(t *testing.T) {
	const body = "params: {cond: ~}\nmenu:\n  default:\n    - text: a\n      when: "
	doc := useHead + "use: {u: {d: {cond: true}}}\n"
	s := parseWith(t, doc, fakeTemplates{"d": body + "\"${cond}\"\n"})
	if got := s.Menu[0].When; got != "true" {
		t.Errorf("when = %q, want true", got)
	}
	if _, err := ParseWith([]byte(doc), fakeTemplates{"d": body + "${cond}\n"}); err == nil || !strings.Contains(err.Error(), "want a string, got true or false") {
		t.Errorf("unquoted: err = %v, want it refused as a boolean", err)
	}
}

// launchd takes a label that YAML would read as a number or a boolean.
func TestServiceTakesALabelThatLooksLikeAnotherType(t *testing.T) {
	for _, label := range []string{"123", "true"} {
		s, err := Parse([]byte(useHead + "use: {d: {service: {label: \"" + label + "\"}}}\n"))
		if err != nil {
			t.Errorf("%s: %v", label, err)
		} else if got := s.Uses[0].Watches[0].Label; got != label {
			t.Errorf("label = %q, want %q", got, label)
		}
	}
	if got := parseErr(t, useHead+"use: {d: {service: {label: \"\"}}}\n"); !strings.Contains(got, "launchagent: empty") {
		t.Errorf("an empty label: error = %q", got)
	}
}

func TestAUseGetsItsOwnWatchesAndStates(t *testing.T) {
	s := parseWith(t, useHead+`
use:
  daemon:
    svc: {label: dev.example.daemon}
menu: [{text: Quit, quit: true}]
`, fakeTemplates{"svc": agentTemplate})
	if len(s.Uses) != 1 {
		t.Fatalf("Uses = %+v, want one", s.Uses)
	}
	u := s.Uses[0]
	if u.Name != "daemon" || u.Template != "svc" || u.File != "templates/svc.yaml" {
		t.Errorf("use = %+v", u)
	}
	if len(u.Watches) != 1 || u.Watches[0].Label != "dev.example.daemon" || u.Watches[0].Scope != "daemon" {
		t.Errorf("watches = %+v, want agent on dev.example.daemon scoped to daemon", u.Watches)
	}
	if len(u.States) != 2 || u.States[0].Cond != "!self.agent.loaded" {
		t.Errorf("states = %+v", u.States)
	}
	if len(s.Watches) != 0 {
		t.Errorf("a use's watches leaked into the file's: %+v", s.Watches)
	}
}

func TestParametersFillEveryStringInATemplate(t *testing.T) {
	src := fakeTemplates{"echo": `
params:
  msg: ~
  decode: "false"
watch:
  w:
    run: [echo, "${msg}", "cost $$5"]
    json: ${decode}
`}
	s := parseWith(t, useHead+`
use:
  e:
    echo: {msg: "a: b", decode: "true"}
menu: [{text: Quit, quit: true}]
`, src)
	w := s.Uses[0].Watches[0]
	if !slices.Equal(w.Run, []string{"echo", "a: b", "cost $$5"}) {
		t.Errorf("run = %q; a value holding \": \" has to stay one string, and $$ is left as written", w.Run)
	}
	if !w.JSON {
		t.Error("json: ${decode} did not read back as a bool")
	}
}

func TestADefaultParameterIsUsedWhenAUsePassesNone(t *testing.T) {
	src := fakeTemplates{"echo": "params:\n  msg: hello\nwatch:\n  w: {run: [echo, \"${msg}\"]}\n"}
	s := parseWith(t, useHead+"use:\n  e:\n    echo:\nmenu: [{text: Quit, quit: true}]\n", src)
	if got := s.Uses[0].Watches[0].Run[1]; got != "hello" {
		t.Errorf("run[1] = %q, want the default", got)
	}
}

func TestShellTextPassesThroughATemplate(t *testing.T) {
	src := fakeTemplates{"sh": "params:\n  msg: ~\nwatch:\n  w: {run: [sh, -c, \"echo $$ > /tmp/pid.$$; echo $HOME $1 $${x} ${msg} $\"]}\n"}
	s := parseWith(t, useHead+"use:\n  e:\n    sh: {msg: hi}\nmenu: [{text: Quit, quit: true}]\n", src)
	if got, want := s.Uses[0].Watches[0].Run[2], "echo $$ > /tmp/pid.$$; echo $HOME $1 ${x} hi $"; got != want {
		t.Errorf("run[2] = %q, want %q: only ${msg} filled and $${ written as ${", got, want)
	}
}

func TestAParameterFillsBothSidesOfAnAlias(t *testing.T) {
	src := fakeTemplates{"a": "params:\n  msg: ~\nwatch:\n  a: {run: [echo, &m \"${msg}\"]}\n  b: {run: [echo, *m]}\n"}
	s := parseWith(t, useHead+"use:\n  e:\n    a: {msg: hi}\nmenu: [{text: Quit, quit: true}]\n", src)
	for _, w := range s.Uses[0].Watches {
		if w.Run[1] != "hi" {
			t.Errorf("watch %s: run[1] = %q, want hi", w.Name, w.Run[1])
		}
	}
}

// Were an empty argument's tag reset, it would resolve as null, and the
// error would say nothing was written.
func TestAnEmptyArgumentStaysAnEmptyString(t *testing.T) {
	src := fakeTemplates{"j": "params:\n  d: ~\nwatch:\n  w:\n    run: [echo]\n    json: ${d}\n"}
	_, err := ParseWith([]byte(useHead+"use:\n  e:\n    j: {d: \"\"}\nmenu: [{text: Quit, quit: true}]\n"), src)
	if err == nil || !strings.Contains(err.Error(), "want true or false, got a string") {
		t.Errorf("error = %v, want json: to refuse an empty string", err)
	}
}

func TestAnEmptyArgumentIsNotAPath(t *testing.T) {
	src := fakeTemplates{"p": "params:\n  p: ~\nwatch:\n  w: {exists: \"${p}\"}\n", "q": "params:\n  p: ~\nwatch:\n  w:\n    exists: ${p}\n"}
	for name := range src {
		_, err := ParseWith([]byte(useHead+"use:\n  e:\n    "+name+": {p: \"\"}\nmenu: [{text: Quit, quit: true}]\n"), src)
		if err == nil || !strings.Contains(err.Error(), "watch.w.exists: empty") {
			t.Errorf("%s: error = %v, want exists: to refuse an empty path", name, err)
		}
	}
}

func TestAParameterMayTakeAWordCELReserves(t *testing.T) {
	src := fakeTemplates{"p": "params:\n  package: hello\nwatch:\n  w: {run: [echo, \"${package}\"]}\n"}
	s := parseWith(t, useHead+"use:\n  e:\n    p:\nmenu: [{text: Quit, quit: true}]\n", src)
	if got := s.Uses[0].Watches[0].Run[1]; got != "hello" {
		t.Errorf("run[1] = %q, want the default", got)
	}
}

// A quoted or explicitly tagged ${x} keeps its string tag, so it cannot turn
// into the bool a json: field wants.
func TestAQuotedOrTaggedParameterStaysAString(t *testing.T) {
	for name, field := range map[string]string{"quoted": `"${d}"`, "tagged": "!!str ${d}"} {
		t.Run(name, func(t *testing.T) {
			src := fakeTemplates{"j": "params:\n  d: ~\nwatch:\n  w:\n    run: [echo]\n    json: " + field + "\n"}
			_, err := ParseWith([]byte(useHead+"use:\n  e:\n    j: {d: \"true\"}\nmenu: [{text: Quit, quit: true}]\n"), src)
			if err == nil || !strings.Contains(err.Error(), "want true or false, got a string") {
				t.Errorf("error = %v, want json: to refuse a string", err)
			}
		})
	}
}

// savedTemplates is a source whose every template changes each time it is read.
type savedTemplates struct{ reads map[string]int }

func (s savedTemplates) Template(name string) ([]byte, string, bool, error) {
	s.reads[name]++
	return []byte(fmt.Sprintf("menu: {default: [{text: %s %d}]}\n", name, s.reads[name])), name, true, nil
}

func (s savedTemplates) Names() []string { return nil }

func TestUsesOfOneTemplateShareOneReading(t *testing.T) {
	src := savedTemplates{map[string]int{}}
	s, err := ParseWith([]byte(useHead+"use: {a: {x: {}}, b: {y: {}}, c: {x: {}}}\nmenu: [outlet]\n"), src)
	if err != nil {
		t.Fatal(err)
	}
	if got, want := titles(s.Menu)[:3], []string{"x 1", "y 1", "x 1"}; !slices.Equal(got, want) {
		t.Errorf("menu = %q, want %q", got, want)
	}
}

// A post: body's keys are data, where every other key names a part of the file.
func TestAParameterFillsAPostBodysKeys(t *testing.T) {
	parsed := func(key, item string) (*Spec, error) {
		doc := useHead + "use: {d: {post: {key: " + key + "}}}\nmenu: [outlet]\n"
		tmpl := "params: {key: project, other: x}\nmenu:\n  default:\n    - " + item + "\n"
		return ParseWith([]byte(doc), fakeTemplates{"post": tmpl})
	}
	for _, tc := range []struct{ key, body, want string }{
		{"project", `{"${key}": perch}`, `{"project":"perch"}`},
		{"b", `{a: [{"${key}": {"${other}y": 1}}]}`, `{"a":[{"b":{"xy":1}}]}`},
		{"b", `{"$${key}": 1}`, `{"${key}":1}`},
		{"b", `{"${key} {{self.w.ok}}": 1}`, `{"b {{self.w.ok}}":1}`},
	} {
		for _, item := range []string{
			`{text: a, menu: [{text: b, post: {url: "http://x", body: ` + tc.body + `}}]}`,
			`{text: a, post: {url: "http://x", body: ` + tc.body + `}}`,
		} {
			s, err := parsed(tc.key, item)
			if err != nil {
				t.Errorf("%s with key %s: %v", item, tc.key, err)
				continue
			}
			it := s.Menu[0]
			if len(it.Menu) > 0 {
				it = it.Menu[0]
			}
			if got := it.Action.PostBody; got != tc.want {
				t.Errorf("%s with key %s: body = %s, want %s", item, tc.key, got, tc.want)
			}
		}
	}
	// Unquoted, a key stays a string where a value would be read again.
	for _, key := range []string{"true", "null", "<<", "", "5"} {
		s, err := parsed(`"`+key+`"`, "text: a\n      post:\n        url: http://x\n        body:\n          ${key}: 1")
		if err != nil {
			t.Errorf("key %q: %v", key, err)
		} else if got, want := s.Menu[0].Action.PostBody, `{"`+key+`":1}`; got != want {
			t.Errorf("key %q: body = %s, want %s", key, got, want)
		}
	}
	for item, want := range map[string]string{
		`{text: a, post: {url: "http://x", body: {"${nope}": 1}}}`:      "use.d (templates/post.yaml): ${nope} is not a parameter of this template",
		`{text: a, post: {url: "http://x", body: {"${key}": 1, x: 2}}}`: `are both "x" once their parameters are filled`,
		`{"${key}": a}`: `unknown key "${key}"`,
	} {
		if _, err := parsed("x", item); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: err = %v, want %q", item, err, want)
		}
	}
}

func TestAnUnknownTemplateWithNoneToSuggest(t *testing.T) {
	_, err := ParseWith([]byte(useHead+"use: {d: {servcie: {}}}\n"), fakeTemplates{})
	if want := `use.d: no template named "servcie", and no other that can be used`; err == nil || err.Error() != want {
		t.Errorf("err = %v, want %q", err, want)
	}
}

func TestUseRefusals(t *testing.T) {
	src := fakeTemplates{
		"svc":       agentTemplate,
		"nested":    "app: {name: x}\n",
		"unclosed":  "watch:\n  w: {run: [echo, \"${abc\"]}\n",
		"empty":     "watch:\n  w: {run: [echo, \"x${}y\"]}\n",
		"notname":   "watch:\n  w: {run: [echo, \"${a-b}\"]}\n",
		"multiline": "watch:\n  w: {run: [sh, -c, \"echo ${abc\\nls -l\"]}\n",
		"spaced":    "watch:\n  w: {run: [echo, \"${a b}\"]}\n",
		"unknown":   "watch:\n  w: {run: [echo, \"${nope}\"]}\n",
		"badwatch":  "watch:\n  w: {run: []}\n",
		"badstate":  "watch:\n  w: {exists: /tmp}\nstate:\n  - a:\n  - b: \"w.ok\"\n",
		"badparams": "params: [a]\n",
		"badparam":  "params:\n  a-b: x\n",
	}
	for name, tc := range map[string]struct{ doc, want string }{
		"use: that is not a mapping": {
			"use: [d]\n",
			"use: want a mapping of names to templates",
		},
		"a use named with a word Swift reserves after a dot": {
			"use:\n  init:\n    svc: {label: dev.example.d}\n",
			`use.init: "init" is a name Swift reserves even after a dot`,
		},
		"an unknown template": {
			"use:\n  d:\n    nope: {}\n",
			`no template named "nope"; the templates are badparam, badparams, badstate, badwatch, empty, multiline, nested, notname, spaced, svc, unclosed, unknown`,
		},
		"a missing required parameter": {
			"use:\n  d:\n    svc: {}\n",
			"use.d (templates/svc.yaml): the template requires label",
		},
		"a required parameter passed as null": {
			"use:\n  d:\n    svc: {label: ~}\n",
			"use.d (templates/svc.yaml): label: pass a value; the template requires it",
		},
		"a defaulted parameter passed empty": {
			"use:\n  d:\n    svc:\n      label: dev.example.d\n      noun:\n",
			"use.d (templates/svc.yaml): noun: pass a value, or leave it out to take the default",
		},
		"an argument the template does not take": {
			"use:\n  d:\n    svc: {label: dev.example.d, color: red}\n",
			`use.d (templates/svc.yaml): "color" is not a parameter of this template; it takes label, noun`,
		},
		"params: that is not a mapping": {
			"use:\n  d:\n    badparams:\n",
			"use.d (templates/badparams.yaml): params: want a mapping",
		},
		"a param that is not a name": {
			"use:\n  d:\n    badparam:\n",
			`params: "a-b" is not a parameter name`,
		},
		"a template that nests": {
			"use:\n  d:\n    nested:\n",
			"templates do not nest",
		},
		"a ${ with no closing }": {
			"use:\n  d:\n    unclosed:\n",
			`"${abc" has a ${ with no closing }`,
		},
		"a ${ unclosed before a newline": {
			"use:\n  d:\n    multiline:\n",
			`"${abc" has a ${ with no closing }`,
		},
		"a ${ holding a space": {
			"use:\n  d:\n    spaced:\n",
			`"${a b}" has a ${ with no closing }, or a name with a space in it`,
		},
		"an empty ${}": {
			"use:\n  d:\n    empty:\n",
			"${} names no parameter",
		},
		"a ${x} that is not a name": {
			"use:\n  d:\n    notname:\n",
			"${a-b} is not a parameter name; write $${ for a literal ${",
		},
		"an unknown ${x}": {
			"use:\n  d:\n    unknown:\n",
			"${nope} is not a parameter of this template; it takes no parameters; write $${ for a literal ${",
		},
		"an argument to a template that takes none": {
			"use:\n  d:\n    unknown: {x: y}\n",
			`use.d (templates/unknown.yaml): "x" is not a parameter of this template; it takes no parameters`,
		},
		"a use named self": {
			"use:\n  self:\n    svc: {label: dev.example.d}\n",
			"bound by perch itself",
		},
		"a use naming two templates": {
			"use:\n  d: {svc: {label: dev.example.d}, dollar: {}}\n",
			"exactly one template",
		},
		"a use named like a watch": {
			"use:\n  d:\n    svc: {label: dev.example.d}\nwatch:\n  d: {exists: /tmp}\n",
			"already a watch",
		},
		"a state named like a use": {
			"use:\n  d:\n    svc: {label: dev.example.d}\nstate:\n  - d: \"true\"\n  - b:\n",
			"already a use",
		},
		"a template's own watch is invalid": {
			"use:\n  d:\n    badwatch:\n",
			"use.d (templates/badwatch.yaml): watch.w.run: empty",
		},
		"a template's state list is out of order": {
			"use:\n  d:\n    badstate:\n",
			"use.d (templates/badstate.yaml): state[0]",
		},
		"a watch named self": {
			"watch:\n  self: {exists: /tmp}\n",
			"bound by perch itself",
		},
	} {
		t.Run(name, func(t *testing.T) {
			_, err := ParseWith([]byte(useHead+tc.doc+"menu: [{text: Quit, quit: true}]\n"), src)
			if err == nil {
				t.Fatal("accepted")
			}
			if !strings.Contains(err.Error(), tc.want) {
				t.Errorf("error = %q, want it to mention %q", err, tc.want)
			}
		})
	}
}
