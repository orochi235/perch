package menu

import (
	"fmt"

	"gopkg.in/yaml.v3"

	"github.com/orochi235/perch/v2/internal/spec/node"
)

// QuitRule decides what quitting asks first. The first rule whose When holds
// wins; a rule with no When always matches, so it must be last.
//
// It is app policy rather than an item's, because the Dock tile's own Quit
// calls terminate directly and skips anything wired to a menu item.
type QuitRule struct {
	When    string
	Confirm string
	Detail  string
	// Buttons are offered in order; the first is the default and Cancel is
	// implicit and last. Empty offers one button named Quit.
	Buttons []QuitButton
}

// QuitButton is one answer. Its action runs before the app terminates, and a
// failure cancels the quit.
type QuitButton struct {
	Text   string
	Action Action
}

type rawQuitRule struct {
	When    yaml.Node   `yaml:"when"`
	Confirm yaml.Node   `yaml:"confirm"`
	Detail  yaml.Node   `yaml:"detail"`
	Buttons []yaml.Node `yaml:"buttons"`
}

func ParseQuit(n *yaml.Node) ([]QuitRule, error) {
	if n == nil || n.Kind == 0 {
		return nil, nil
	}
	if n.Kind != yaml.SequenceNode {
		return nil, fmt.Errorf("app.quit: want a list of rules, first match wins")
	}
	out := make([]QuitRule, 0, len(n.Content))
	for i, c := range n.Content {
		path := fmt.Sprintf("app.quit[%d]", i)
		var raw rawQuitRule
		if err := node.Strict(c, &raw, path); err != nil {
			return nil, err
		}
		when, err := node.Condition(&raw.When, path+".when")
		if err != nil {
			return nil, err
		}
		confirm, err := node.String(&raw.Confirm, path+".confirm")
		if err != nil {
			return nil, err
		}
		detail, err := node.String(&raw.Detail, path+".detail")
		if err != nil {
			return nil, err
		}
		rule := QuitRule{When: when, Confirm: confirm, Detail: detail}
		for j := range raw.Buttons {
			b, err := parseQuitButton(&raw.Buttons[j], fmt.Sprintf("%s.buttons[%d]", path, j))
			if err != nil {
				return nil, err
			}
			rule.Buttons = append(rule.Buttons, b)
		}
		out = append(out, rule)
	}
	return out, nil
}

type rawQuitButton struct {
	Text         string `yaml:"text"`
	actionFields `yaml:",inline"`
}

func parseQuitButton(n *yaml.Node, path string) (QuitButton, error) {
	for _, key := range []string{"when", "each", "menu", "field"} {
		if node.ValueAt(n, key) != nil {
			return QuitButton{}, fmt.Errorf("%s: a button takes a label and at most one action; when, each, menu and field have no meaning on one", path)
		}
	}
	if node.ValueAt(n, "enabled") != nil {
		return QuitButton{}, fmt.Errorf("%s: a button is always offered, so it takes no enabled:; put it under a rule whose when: says it can work", path)
	}
	var f rawQuitButton
	if err := node.Strict(n, &f, path); err != nil {
		return QuitButton{}, err
	}
	act, err := actionFrom(n, f.actionFields, path)
	if err != nil {
		return QuitButton{}, err
	}
	switch act.Kind {
	case ActionQuit:
		return QuitButton{}, fmt.Errorf("%s: every button quits, so quit: on one says nothing", path)
	case ActionWindow:
		return QuitButton{}, fmt.Errorf("%s: the app is already terminating, so there is no window to %s", path, act.Window)
	}
	return QuitButton{Text: f.Text, Action: act}, nil
}
