package spec

import (
	"strings"
	"testing"
)

func parseAppHotkey(src string) (Hotkey, error) {
	doc := "app: {name: a, id: b, icon: c, interval: 1s, hotkey: " + `"` + src + `"` + "}\nmenu: [{text: a}]\n"
	s, err := Parse([]byte(doc))
	if err != nil {
		return Hotkey{}, err
	}
	return s.App.Hotkey, nil
}

func TestHotkeyParses(t *testing.T) {
	for src, want := range map[string]Hotkey{
		"cmd+shift+space": {Cmd: true, Shift: true, Key: "space"},
		"ctrl+opt+k":      {Ctrl: true, Opt: true, Key: "k"},
		"cmd+/":           {Cmd: true, Key: "/"},
		"f13":             {Key: "f13"},
		"shift+f5":        {Shift: true, Key: "f5"},
	} {
		got, err := parseAppHotkey(src)
		if err != nil {
			t.Errorf("%s: %v", src, err)
			continue
		}
		if got != want {
			t.Errorf("%s: got %+v, want %+v", src, got, want)
		}
	}
}

func TestHotkeyStringRoundTrips(t *testing.T) {
	h, err := parseAppHotkey("cmd+shift+ctrl+opt+a")
	if err != nil {
		t.Fatal(err)
	}
	if got := h.String(); got != "ctrl+opt+shift+cmd+a" {
		t.Errorf("got %s", got)
	}
}

func TestNoHotkeyIsUnset(t *testing.T) {
	s, err := Parse([]byte("app: {name: a, id: b, icon: c, interval: 1s}\n"))
	if err != nil {
		t.Fatal(err)
	}
	if s.App.Hotkey.IsSet() {
		t.Errorf("got %+v", s.App.Hotkey)
	}
}

func TestHotkeyRefuses(t *testing.T) {
	for src, want := range map[string]string{
		"":                 "blank",
		"cmd+":             "empty part",
		"cmd+shift":        "ends in a modifier",
		"alt+space":        `write "alt" as opt`,
		"command+k":        `write "command" as cmd`,
		"hyper+k":          "is not a modifier",
		"Cmd+K":            `in lowercase, as cmd+k`,
		"cmd+cmd+k":        "written twice",
		"cmd+enter":        `write "enter" as return`,
		"cmd+numlock":      "is not a key perch knows",
		"k":                "from every app",
		"shift+k":          "from every app",
		"space":            "from every app",
		"cmd+shift+space+": "empty part",
	} {
		_, err := parseAppHotkey(src)
		if err == nil || !strings.Contains(err.Error(), want) || !strings.Contains(err.Error(), "app.hotkey") {
			t.Errorf("%s: got %v, want an app.hotkey error containing %q", src, err, want)
		}
	}
}

// The system hands a hotkey its keys while the menu is open too, so an item with
// the same shortcut would never run, wherever it is and whenever it shows.
func TestAnItemCannotHaveTheHotkeyForItsKey(t *testing.T) {
	src := fakeTemplates{"r": "params: {target: ~}\nmenu:\n  default:\n    - {text: \"${target}\", key: cmd+shift+r, run: [refresh]}\n"}
	const app = "app: {name: a, id: b, icon: c, interval: 1s, hotkey: cmd+shift+r}\nwatch: {w: {launchagent: dev.a}}\n"
	for doc, want := range map[string]string{
		"menu: [{text: a, key: shift+cmd+r, run: [x]}]":                                    "menu[0].key: shift+cmd+r is app.hotkey",
		"menu: [{text: a, when: w.loaded, key: cmd+shift+r, run: [x]}]":                    "menu[0].key: ",
		"menu: [{text: a, enabled: w.loaded, key: cmd+shift+r, run: [x]}]":                 "menu[0].key: ",
		"menu: [{text: a, key: cmd+shift+r, agent: w.start}]":                              "menu[0].key: ",
		"menu: [{text: a, key: cmd+shift+r, toggle: w.enabled}]":                           "menu[0].key: ",
		"menu: [{text: m, menu: [{text: a, key: cmd+shift+r, quit: true}]}]":               "menu[0].menu[0].key: ",
		"use: {u: {r: {target: x}}}":                                                       "use.u (templates/r.yaml): menu.default[0].key: ",
		"menu: [{text: a, key: cmd+r, run: [x]}, {text: b, key: shift+cmd+t, quit: true}]": "",
	} {
		_, err := ParseWith([]byte(app+doc+"\n"), src)
		if want == "" && err != nil || want != "" && (err == nil || !strings.Contains(err.Error(), want)) {
			t.Errorf("%s\n err = %v\nwant %q", doc, err, want)
		}
	}
}
