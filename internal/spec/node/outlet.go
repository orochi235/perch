package node

import (
	"fmt"

	"gopkg.in/yaml.v3"
)

// OutletKey maps the name default to the default outlet.
func OutletKey(name string) string {
	if name == "default" {
		return ""
	}
	return name
}

func OutletLabel(name string) string {
	if name == "" {
		return "the default outlet"
	}
	return fmt.Sprintf("the outlet %q", name)
}

// OutletMark reads `- outlet`, the default outlet, or `- outlet: <name>`.
func OutletMark(n *yaml.Node, path string) (string, bool, error) {
	if n.Kind == yaml.ScalarNode && n.Value == "outlet" {
		return "", true, nil
	}
	if n.Kind != yaml.MappingNode {
		return "", false, nil
	}
	at := -1
	for i := 0; i+1 < len(n.Content); i += 2 {
		if n.Content[i].Value == "outlet" {
			at = i
			break
		}
	}
	if at < 0 {
		return "", false, nil
	}
	if len(n.Content) != 2 {
		return "", false, fmt.Errorf("%s: an outlet takes nothing but its name", path)
	}
	v := n.Content[1]
	if IsNull(v) {
		return "", true, nil
	}
	if v.Kind != yaml.ScalarNode {
		return "", false, fmt.Errorf("%s: an outlet's name is a string", path)
	}
	if err := CheckOutletName(path, v.Value); err != nil {
		return "", false, err
	}
	return OutletKey(v.Value), true, nil
}

func IsNull(n *yaml.Node) bool { return n.Kind == yaml.ScalarNode && n.Tag == "!!null" }
