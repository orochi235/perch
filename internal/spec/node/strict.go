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

// JSON writes n, which ResolveAliases has been over, as the JSON it reads as.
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

// jsonObject keys a mapping by each key's written text.
func jsonObject(n *yaml.Node) (map[string]any, error) {
	entries, err := Entries(n)
	if err != nil {
		return nil, err
	}
	out := make(map[string]any, len(entries))
	for _, e := range entries {
		if out[e.Key], err = jsonValue(e.Value); err != nil {
			return nil, err
		}
	}
	return out, nil
}

// Entry is one key of a mapping, as its written text, and the key's value.
type Entry struct {
	Key   string
	Value *yaml.Node
}

// Entries lists the keys of a mapping ResolveAliases has been over, in order.
func Entries(n *yaml.Node) ([]Entry, error) {
	out := make([]Entry, 0, len(n.Content)/2)
	for i := 0; i+1 < len(n.Content); i += 2 {
		k := n.Content[i]
		if k.Kind != yaml.ScalarNode {
			return nil, errors.New("a key is itself a list or a mapping, and has to be plain text")
		}
		out = append(out, Entry{Key: k.Value, Value: n.Content[i+1]})
	}
	return out, nil
}

// Strict rejects keys the target struct does not declare, so a typo is a
// build error rather than a silently missing menu item. yaml.Node.Decode has no
// strict mode, hence the round trip through a Decoder.
//
// It checks one mapping: a struct field of into that is itself a struct is
// decoded from a yaml.Node by a Strict of its own.
func Strict(n *yaml.Node, into any, path string) error {
	at := ""
	if path != "" {
		at = path + ": "
	}
	// The decoder skips a null key rather than report it.
	if n.Kind == yaml.MappingNode {
		for i := 0; i < len(n.Content); i += 2 {
			if IsNull(n.Content[i]) {
				return fmt.Errorf("%sunknown key null", at)
			}
		}
	}
	var buf bytes.Buffer
	if err := yaml.NewEncoder(&buf).Encode(n); err != nil {
		return fmt.Errorf("%s%w", at, err)
	}
	dec := yaml.NewDecoder(&buf)
	dec.KnownFields(true)
	if err := dec.Decode(into); err != nil {
		return fmt.Errorf("%s%s", at, readable(err))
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

// want names what a field of the Go type takes. A type that is neither a scalar
// nor a slice is a struct or a map, so it takes a mapping of keys.
func want(goType string) string {
	if strings.HasPrefix(goType, "[]") {
		return "a list"
	}
	switch strings.TrimRight(goType, "0123456789") {
	case "string":
		return "a string"
	case "bool":
		return "true or false"
	case "int", "uint", "float":
		return "a number"
	}
	return "a mapping"
}
