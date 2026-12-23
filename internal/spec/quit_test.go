package spec

import (
	"strings"
	"testing"
)

const quitDoc = `
app:
  name: w
  id: dev.example.w
  icon: gear
  interval: 5s
  quit:
    - when: svc.loaded
      confirm: "Quit w?"
      detail: "Stops the menu bar item and its polling."
      buttons:
        - {text: Quit Both, agent: svc.stop}
        - {text: Quit Helper Only}
    - confirm: "Quit w?"
      detail: "The server keeps running."
watch:
  svc:
    launchagent: dev.example.svc
menu:
  - {text: Quit, quit: true}
`

func TestQuitRulesParse(t *testing.T) {
	s, err := Parse([]byte(quitDoc))
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if len(s.App.Quit) != 2 {
		t.Fatalf("got %d rules, want 2", len(s.App.Quit))
	}
	first := s.App.Quit[0]
	if first.When != "svc.loaded" || first.Confirm != "Quit w?" {
		t.Errorf("first rule = %+v", first)
	}
	if len(first.Buttons) != 2 {
		t.Fatalf("got %d buttons, want 2", len(first.Buttons))
	}
	if first.Buttons[0].Text != "Quit Both" || first.Buttons[0].Action.Kind != ActionAgent {
		t.Errorf("first button = %+v", first.Buttons[0])
	}
	if first.Buttons[1].Action.Kind != ActionNone {
		t.Errorf("second button carries an action: %+v", first.Buttons[1].Action)
	}
	if s.App.Quit[1].When != "" {
		t.Error("the last rule has a condition, so nothing is the fallback")
	}
}

func TestQuitRefusals(t *testing.T) {
	head := "app:\n  name: w\n  id: dev.example.w\n  icon: gear\n  interval: 5s\n  quit:\n"
	tail := "watch:\n  svc:\n    launchagent: dev.example.svc\nmenu:\n  - {text: Quit, quit: true}\n"
	cases := map[string]string{
		"bare rule not last":   "    - {confirm: A}\n    - {when: x, confirm: B}\n",
		"no bare rule":         "    - {when: svc.loaded, confirm: A}\n",
		"no confirm":           "    - {detail: nothing to ask}\n",
		"button with no text":  "    - {confirm: A, buttons: [{agent: svc.stop}]}\n",
		"button quits":         "    - {confirm: A, buttons: [{text: X, quit: true}]}\n",
		"blank confirm":        "    - {confirm: \" \"}\n",
		"button text blank":    "    - {confirm: A, buttons: [{text: \" \"}]}\n",
		"button named Cancel":  "    - {confirm: A, buttons: [{text: cancel}, {text: Quit}]}\n",
		"button text a bool":   "    - {confirm: A, buttons: [{text: true}]}\n",
		"button opens nothing": "    - {confirm: A, buttons: [{text: X, open: \"\"}]}\n",
		"button opens window":  "    - {confirm: A, buttons: [{text: X, window: open}]}\n",
		"button has a when":    "    - {confirm: A, buttons: [{text: X, when: svc.loaded}]}\n",
		"unknown key":          "    - {confirm: A, detial: x}\n",
	}
	for name, rules := range cases {
		t.Run(name, func(t *testing.T) {
			_, err := Parse([]byte(head + rules + tail))
			if err == nil {
				t.Fatal("accepted; want a refusal")
			}
		})
	}
}

func TestQuitIsOptional(t *testing.T) {
	s, err := Parse([]byte("app: {name: w, id: dev.example.w, icon: gear, interval: 5s}\nmenu:\n  - {text: Quit, quit: true}\n"))
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if len(s.App.Quit) != 0 {
		t.Errorf("got %d rules from a doc with no quit:", len(s.App.Quit))
	}
}

// A button is a label and an action. A look or a condition on one would be
// dropped, and enabled: false would still offer a live button.
func TestQuitButtonRefusesWhatOnlyAnItemTakes(t *testing.T) {
	for beside, want := range map[string]string{
		"enabled: false":       "a button is always offered, so it takes no enabled:",
		"icon: circle":         `unknown key "icon"`,
		"toggle: svc.enabled":  `unknown key "toggle"`,
		"quit: true":           "every button quits",
		"window: open":         "there is no window to open",
		"when: svc.loaded":     "when, each, menu and field have no meaning",
		"menu: [{text: a}]":    "when, each, menu and field have no meaning",
		`each: ""`:             "when, each, menu and field have no meaning",
		"run: [x], open: /tmp": "at most one of run, open",
		"open: 2026":           "open: want a string, got a number",
		"<<: {agent: ~}":       "agent: empty",
	} {
		got := parseErr(t, "app: {name: w, id: a.b, icon: gear, interval: 5s, quit: [{confirm: A, buttons: [{text: X, "+beside+"}]}]}\n")
		if !strings.HasPrefix(got, "app.quit[0].buttons[0]") || !strings.Contains(got, want) {
			t.Errorf("%s: error = %q, want %q", beside, got, want)
		}
	}
}

func TestQuitButtonRefusesAField(t *testing.T) {
	_, err := Parse([]byte(`
app:
  name: a
  id: b
  icon: c
  interval: 1s
  quit:
    - confirm: Stop?
      buttons: [{field: Why, run: [x]}]
menu: [{text: a}]
`))
	if err == nil || !strings.Contains(err.Error(), "field have no meaning") {
		t.Errorf("err = %v", err)
	}
}

// A button has a label and an action. Any other key of a menu item would be
// dropped, and the button drawn as if it had not been written.
func TestQuitButtonRefusesWhatItCannotShow(t *testing.T) {
	for key, want := range map[string]string{
		"enabled: svc.loaded": "a rule whose when: says it can work",
		"icon: gear":          `unknown key "icon"`,
		"toggle: svc.enabled": `unknown key "toggle"`,
		"badges: [{text: x}]": `unknown key "badges"`,
		"when: svc.loaded":    "have no meaning on one",
	} {
		_, err := Parse([]byte(`
app:
  name: a
  id: dev.a
  icon: circle
  interval: 1s
  quit: [{confirm: Q, buttons: [{text: Stop, agent: svc.stop, ` + key + `}]}]
watch: {svc: {launchagent: dev.a.svc}}
menu: [{text: Quit, quit: true}]
`))
		if err == nil || !strings.Contains(err.Error(), "app.quit[0].buttons[0]: ") || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: err = %v, want %q", key, err, want)
		}
	}
}
