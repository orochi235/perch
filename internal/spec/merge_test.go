package spec

import (
	"strings"
	"testing"
)

// A key merged in with << counts as written, for the parsers that look a key up
// in the document as for those that decode it.
func TestAMergedKeyReadsAsAWrittenOne(t *testing.T) {
	s := parseWith(t, useHead+`
status:
  - <<: {outlet: controls}
watch:
  <<: {w: {run: [x], json: true, shape: {<<: {n: int}, s: string}}}
use: {d: {svc: {<<: {label: dev.a.d}}}}
menu:
  - {text: Jobs, icon: {<<: {symbol: folder}}}
  - <<: {outlet: controls}
  - {text: Last}
`, fakeTemplates{"svc": `
params: {label: ~}
watch: {agent: {launchagent: "${label}"}}
status: {controls: [{when: self.agent.ok, dim: true}]}
menu: {controls: [{text: Placed}]}
`})
	if got := s.Menu[0].Icon.Symbol; got != "folder" {
		t.Errorf("icon = %q, want folder", got)
	}
	if got := s.Menu[1].Text; got != "Placed" {
		t.Errorf("menu[1] = %q, want the use's item at the merged outlet", got)
	}
	if len(s.Status) != 1 || !s.Status[0].Dim {
		t.Errorf("status = %+v, want the use's rule at the merged outlet", s.Status)
	}
	if len(s.Watches) != 1 || len(s.Watches[0].Shape.Fields) != 2 {
		t.Errorf("watches = %+v, want w with a shape of two fields", s.Watches)
	}
}

func TestAMergedKeyIsCheckedAsAWrittenOne(t *testing.T) {
	for doc, want := range map[string]string{
		"status: [{<<: {badge: null}, dim: true}]":  "status[0].badge: blank",
		"menu: [{<<: {outlet: controls}, text: a}]": "an outlet takes nothing but its name",
		"menu: [{<<: {run: null}, text: a}]":        "menu[0].run: empty",
	} {
		if got := parseErr(t, useHead+doc+"\n"); !strings.Contains(got, want) {
			t.Errorf("%s: error = %q, want %q", doc, got, want)
		}
	}
}
