package spec

import (
	"strings"
	"testing"
)

func TestParseStatusRules(t *testing.T) {
	s, err := Parse([]byte(`
app: {name: a, id: b, icon: circle, interval: 1s}
status:
  - when: "!fleet.ok"
    icon: exclamationmark.triangle
  - when: "fleet.data.jobs.size() == 0"
    dim: true
  - badge: "fleet.data.jobs.size()"
menu: [{text: Quit, quit: true}]
`))
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if len(s.Status) != 3 {
		t.Fatalf("got %d status rules, want 3", len(s.Status))
	}
	if s.Status[0].When != "!fleet.ok" || s.Status[0].Icon.Symbol != "exclamationmark.triangle" {
		t.Errorf("rule 0 = %+v", s.Status[0])
	}
	if !s.Status[1].Dim {
		t.Error("rule 1 Dim = false, want true")
	}
	if s.Status[2].When != "" {
		t.Errorf("rule 2 When = %q, want empty (an unguarded rule always matches)", s.Status[2].When)
	}
	if s.Status[2].Badge != "fleet.data.jobs.size()" {
		t.Errorf("rule 2 Badge = %q", s.Status[2].Badge)
	}
}

func TestParseRejectsUnknownStatusKey(t *testing.T) {
	_, err := Parse([]byte(`
app: {name: a, id: b, icon: circle, interval: 1s}
status:
  - {when: "x", icno: circle}
menu: [{text: Quit, quit: true}]
`))
	if err == nil {
		t.Fatal("want error for an unknown status rule key, got nil")
	}
}

func TestParseRefusesAStatusEntryThatIsNoRule(t *testing.T) {
	for _, entry := range []string{"", "~", "null", "dim", "[dim]"} {
		_, err := Parse([]byte(badgeHead + "status:\n  - " + entry + "\n"))
		if err == nil || !strings.Contains(err.Error(), "status[0]: want a rule mapping") {
			t.Errorf("- %s: err = %v, want a rule mapping asked for", entry, err)
		}
	}
}

// A blank value is not the key left out: without when: a rule always matches.
func TestParseRefusesABlankStatusExpression(t *testing.T) {
	for key, want := range map[string]string{"when": "empty", "badge": "blank"} {
		for _, blank := range []string{`""`, `" "`, "", "~"} {
			_, err := Parse([]byte(badgeHead + "status:\n  - dim: true\n    " + key + ": " + blank + "\n"))
			if err == nil || !strings.Contains(err.Error(), "status[0]."+key+": "+want) {
				t.Errorf("%s: %s: err = %v, want it refused as %s", key, blank, err, want)
			}
		}
	}
	s := parse(t, badgeHead+"status: [{badge: '\"\"'}]\n")
	if got := s.Status[0].Badge; got != `""` {
		t.Errorf("badge = %q, want the empty CEL string", got)
	}
}

func TestAStatusRuleRefusesAValueOfTheWrongType(t *testing.T) {
	for rule, want := range map[string]string{
		`{dim: null}`:                   "dim: want true or false, got nothing",
		`{dim: "yes"}`:                  "dim: want true or false, got a string",
		`{<<: {dim: }, icon: circle}`:   "dim: want true or false, got nothing",
		`{badge: 3}`:                    `badge: want a string, got a number; quote it: "3"`,
		`{<<: {badge: ""}, dim: true}`:  "badge: blank",
		`{<<: {when: " "}, dim: true}`:  "when: empty",
		`{<<: {when: true}, dim: true}`: "when: want a string, got true or false",
	} {
		_, err := Parse([]byte(badgeHead + "status: [" + rule + "]\n"))
		if err == nil || !strings.Contains(err.Error(), "status[0]."+want) {
			t.Errorf("%s: err = %v, want %q", rule, err, want)
		}
	}
}

func TestAConditionIsAString(t *testing.T) {
	for at, doc := range map[string]string{
		"status[0].when":   badgeHead + "status: [{when: %s, dim: true}]\n" + tail,
		"menu[0].when":     badgeHead + "menu: [{text: a, when: %s}]\n",
		"app.quit[0].when": "app: {name: a, id: b, icon: circle, interval: 1s, quit: [{when: %s, confirm: 'Quit?', buttons: [{text: Quit}]}]}\n" + tail,
	} {
		for value, want := range map[string]string{
			"true": `want a string, got true or false; quote it: "true"`,
			"1":    `want a string, got a number; quote it: "1"`,
			`" "`:  "empty; write a condition",
		} {
			_, err := Parse([]byte(strings.Replace(doc, "%s", value, 1)))
			if err == nil || !strings.Contains(err.Error(), at+": "+want) {
				t.Errorf("%s: %s: err = %v, want %q", at, value, err, want)
			}
		}
	}
}
