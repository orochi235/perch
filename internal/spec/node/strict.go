// Package node reads a menubar.yaml at the YAML level: strict decoding, aliases,
// and the names and numbers every section checks the same way.
package node

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"gopkg.in/yaml.v3"
)

// JSON writes n, whose aliases are resolved, as the JSON it reads as.
func JSON(n *yaml.Node) (string, error) {
	if n == nil || n.Kind == 0 {
		return "", nil
	}
	v, err := jsonValue(n)
	if err != nil {
		return "", err
	}
	// No HTML escaping: the docs site shows the body, and \u003c is not what
	// anyone wrote.
	var b bytes.Buffer
	enc := json.NewEncoder(&b)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(v); err != nil {
		return "", err
	}
	return strings.TrimSuffix(b.String(), "\n"), nil
}

// jsonValue is n as encoding/json takes it. Decoding the whole tree into an any
// would lose what was written: a date becomes a time, and a mapping with a key
// like 200 one that JSON has no form for.
func jsonValue(n *yaml.Node) (any, error) {
	switch {
	case n.Kind == yaml.MappingNode:
		return jsonObject(n)
	case n.Kind == yaml.SequenceNode:
		out := make([]any, len(n.Content))
		for i, c := range n.Content {
			v, err := jsonValue(c)
			if err != nil {
				return nil, err
			}
			out[i] = v
		}
		return out, nil
	case n.ShortTag() == "!!timestamp":
		return n.Value, nil
	}
	var v any
	err := n.Decode(&v)
	return v, err
}

// jsonObject keys a mapping by each key's written text. A key written in it
// beats one merged in with <<, and an earlier merge source beats a later one.
func jsonObject(n *yaml.Node) (map[string]any, error) {
	out := make(map[string]any, len(n.Content)/2)
	var merged []*yaml.Node
	for i := 0; i+1 < len(n.Content); i += 2 {
		k, v := n.Content[i], n.Content[i+1]
		if k.Kind != yaml.ScalarNode {
			return nil, errors.New("a key is itself a list or a mapping, and a JSON key is a string")
		}
		if isMerge(k) {
			// ResolveAliases has refused a second one.
			merged = []*yaml.Node{v}
			if v.Kind == yaml.SequenceNode {
				merged = v.Content
			}
			continue
		}
		val, err := jsonValue(v)
		if err != nil {
			return nil, err
		}
		out[k.Value] = val
	}
	for _, m := range merged {
		if m.Kind != yaml.MappingNode {
			return nil, errors.New("<< merges a mapping or a list of mappings, and nothing else")
		}
		from, err := jsonObject(m)
		if err != nil {
			return nil, err
		}
		for k, v := range from {
			if _, ok := out[k]; !ok {
				out[k] = v
			}
		}
	}
	return out, nil
}

// isMerge reports a << that merges, which a quoted "<<" does not.
func isMerge(k *yaml.Node) bool { return k.ShortTag() == "!!merge" }

// Strict rejects keys the target struct does not declare, so a typo is a
// build error rather than a silently missing menu item. yaml.Node.Decode has no
// strict mode, hence the round trip through a Decoder.
func Strict(n *yaml.Node, into any, path string) error {
	var buf bytes.Buffer
	if err := yaml.NewEncoder(&buf).Encode(n); err != nil {
		return fmt.Errorf("%s: %w", path, err)
	}
	dec := yaml.NewDecoder(&buf)
	dec.KnownFields(true)
	if err := dec.Decode(into); err != nil {
		if path == "" {
			return fmt.Errorf("%s", readable(err))
		}
		return fmt.Errorf("%s: %s", path, readable(err))
	}
	return nil
}

// yaml.v3 reports both of these by naming the Go type and counting lines in the
// re-encoded copy. Neither is something the author of a menubar.yaml can act on,
// so readable says the same thing in the document's own vocabulary.
var (
	unknownField = regexp.MustCompile("field (\\S+) not found in type \\S+")
	wrongType    = regexp.MustCompile("cannot unmarshal !!(\\w+)(?: `[^`]*`)? into (\\S+)")
)

var goTypes = map[string]string{
	"[]string": "a list of strings",
	"string":   "a string",
	"bool":     "true or false",
	"int":      "a number",
}

var yamlTags = map[string]string{
	"seq": "a list", "map": "a mapping", "str": "a string",
	"int": "a number", "float": "a number", "bool": "true or false", "null": "nothing",
}

func readable(err error) string {
	msg := err.Error()

	var keys []string
	for _, m := range unknownField.FindAllStringSubmatch(msg, -1) {
		keys = append(keys, strconv.Quote(m[1]))
	}
	if len(keys) == 1 {
		return "unknown key " + keys[0]
	}
	if len(keys) > 1 {
		return "unknown keys " + strings.Join(keys, ", ")
	}
	if m := wrongType.FindStringSubmatch(msg); m != nil {
		got := yamlTags[m[1]]
		if got == "" {
			got = m[1]
		}
		return fmt.Sprintf("want %s, got %s", want(m[2]), got)
	}
	return msg
}

// want names what one of the parser's own structs takes. Everything not in
// goTypes is a struct, so it takes a mapping of keys.
func want(goType string) string {
	if s, ok := goTypes[goType]; ok {
		return s
	}
	return "a mapping"
}
