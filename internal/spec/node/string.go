package node

import (
	"fmt"
	"strings"

	"gopkg.in/yaml.v3"
)

// String reads a string field, or "" for one left out. A null is refused, since
// it would read as left out, and "" is a value like any other. Decoding into a
// Go string would also take an unquoted 123 or true, which the schema refuses,
// and a !!binary, whose bytes may be no text, or blank where n.Value is not.
func String(n *yaml.Node, path string) (string, error) {
	if n.Kind == yaml.AliasNode {
		n = n.Alias
	}
	if n.Kind == 0 {
		return "", nil
	}
	switch tag := n.ShortTag(); tag {
	case "!!null":
		return "", fmt.Errorf("%s: want a string, got nothing", path)
	case "!!int", "!!float", "!!bool":
		return "", fmt.Errorf("%s: want a string, got %s; quote it: %q", path, yamlTags[tag[2:]], n.Value)
	case "!!binary":
		return "", notText(path)
	case "!!seq", "!!map":
		return "", fmt.Errorf("%s: want a string, got %s", path, yamlTags[tag[2:]])
	}
	var s string
	if err := n.Decode(&s); err != nil {
		return "", fmt.Errorf("%s: %s", path, readable(err))
	}
	return s, nil
}

func notText(path string) error {
	return fmt.Errorf("%s: want a string, got !!binary; write the text itself", path)
}

// StringOr is String for a key whose default, when left out, is def.
func StringOr(n *yaml.Node, path, def string) (string, error) {
	if n.Kind == 0 {
		return def, nil
	}
	return String(n, path)
}

// Bool reads a true or false, or false for one left out. A null is refused:
// written, the key has to say which.
func Bool(n *yaml.Node, path string) (bool, error) {
	if n.Kind == yaml.AliasNode {
		n = n.Alias
	}
	if n.Kind == 0 {
		return false, nil
	}
	if n.ShortTag() != "!!bool" {
		return false, fmt.Errorf("%s: want true or false, got %s", path, kindOf(n))
	}
	var b bool
	if err := n.Decode(&b); err != nil {
		return false, fmt.Errorf("%s: %s", path, readable(err))
	}
	return b, nil
}

// BoolOr is Bool for a key whose default, when left out, is def.
func BoolOr(n *yaml.Node, path string, def bool) (bool, error) {
	if n.Kind == 0 {
		return def, nil
	}
	return Bool(n, path)
}

// Strings reads a list of strings, or nil for one left out or null. Decoding
// into a []string would drop a null element and move the rest up one. An
// unquoted number or boolean is taken as written: argv holds text either way.
func Strings(n *yaml.Node, path string) ([]string, error) {
	if n.Kind == yaml.AliasNode {
		n = n.Alias
	}
	if n.Kind == 0 || IsNull(n) {
		return nil, nil
	}
	if n.Kind != yaml.SequenceNode {
		return nil, fmt.Errorf("%s: want a list of strings, got %s", path, kindOf(n))
	}
	out := make([]string, len(n.Content))
	for i, c := range n.Content {
		at := fmt.Sprintf("%s[%d]", path, i)
		if IsNull(c) {
			return nil, fmt.Errorf("%s: want a string, got nothing; write \"\" for an empty one", at)
		}
		if c.ShortTag() == "!!binary" {
			return nil, notText(at)
		}
		if err := c.Decode(&out[i]); err != nil {
			return nil, fmt.Errorf("%s: %s", at, readable(err))
		}
	}
	return out, nil
}

// kindOf names what n holds, in the words an error uses.
func kindOf(n *yaml.Node) string {
	tag := n.ShortTag()
	if s, ok := yamlTags[strings.TrimPrefix(tag, "!!")]; ok {
		return s
	}
	return tag
}
