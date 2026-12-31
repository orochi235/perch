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
	When    yaml.Node `yaml:"when"`
	Confirm yaml.Node `yaml:"confirm"`
	Detail  yaml.Node `yaml:"detail"`
	Buttons yaml.Node `yaml:"buttons"`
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
		if raw.Buttons.Kind != 0 && raw.Buttons.Kind != yaml.SequenceNode {
			return nil, fmt.Errorf("%s.buttons: want a list of buttons; leave the key out for one named Quit", path)
		}
		for j, c := range raw.Buttons.Content {
			b, err := parseQuitButton(c, fmt.Sprintf("%s.buttons[%d]", path, j))
			if err != nil {
				return nil, err
			}
			rule.Buttons = append(rule.Buttons, b)
		}
		out = append(out, rule)
	}
	return out, nil
}

// rawQuitButton leaves out the quit and window actions, which refuseItemKeys
// has refused by the time one is decoded.
type rawQuitButton struct {
	Text  yaml.Node `yaml:"text"`
	Run   yaml.Node `yaml:"run"`
	Open  yaml.Node `yaml:"open"`
	Post  yaml.Node `yaml:"post"`
	Agent yaml.Node `yaml:"agent"`
	Swift yaml.Node `yaml:"swift"`
}

func parseQuitButton(n *yaml.Node, path string) (QuitButton, error) {
	if err := refuseItemKeys(n, path); err != nil {
		return QuitButton{}, err
	}
	var raw rawQuitButton
	if err := node.Strict(n, &raw, path); err != nil {
		return QuitButton{}, err
	}
	text, err := node.String(&raw.Text, path+".text")
	if err != nil {
		return QuitButton{}, err
	}
	act, err := actionFrom(actionFields{Run: raw.Run, Open: raw.Open, Post: raw.Post, Agent: raw.Agent, Swift: raw.Swift}, path)
	if err != nil {
		return QuitButton{}, err
	}
	return QuitButton{Text: text, Action: act}, nil
}

// refuseItemKeys says why a button takes none of the menu item keys an author
// is likeliest to try on one. Strict refuses the rest as unknown.
func refuseItemKeys(n *yaml.Node, path string) error {
	for i := 0; i+1 < len(n.Content); i += 2 {
		switch n.Content[i].Value {
		case "when", "each", "menu", "field":
			return fmt.Errorf("%s: a button takes a label and at most one action; when, each, menu and field have no meaning on one", path)
		case "enabled":
			return fmt.Errorf("%s: a button is always offered, so it takes no enabled:; put it under a rule whose when: says it can work", path)
		case "quit":
			return fmt.Errorf("%s: every button quits, so quit: on one says nothing", path)
		case "window":
			return fmt.Errorf("%s: the app is already terminating, so there is no window to %s", path, n.Content[i+1].Value)
		}
	}
	return nil
}
