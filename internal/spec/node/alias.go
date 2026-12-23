package node

import (
	"errors"
	"fmt"
	"slices"

	"gopkg.in/yaml.v3"
)

// aliasBudget bounds the nodes aliases may add to a document; what it writes out
// itself does not count. Nested anchors that each refer to the one above double
// at every level, so a short document can name a tree too large to hold.
const aliasBudget = 100000

// ResolveAliases returns a copy of the document with every alias replaced by
// what it points at, and every << by the keys it merges in, so nothing that
// walks the copy has to know either. The parser re-encodes subtrees on their own to reject
// unknown keys, and an anchor defined in a sibling subtree is not in the copy
// it encodes — which is what an author sharing one shape between two watches
// writes.
//
// It also refuses a key written twice in one mapping, which yaml.v3 keeps in a
// node rather than refusing.
func ResolveAliases(n *yaml.Node) (*yaml.Node, error) {
	r := &aliasResolver{path: map[*yaml.Node]bool{}, left: aliasBudget}
	return r.resolve(n, "")
}

type aliasResolver struct {
	path map[*yaml.Node]bool // anchors being expanded, so a cycle is not followed twice
	left int                 // nodes aliases may still add
}

func (r *aliasResolver) resolve(n *yaml.Node, at string) (*yaml.Node, error) {
	if n == nil {
		return nil, nil
	}
	if len(r.path) > 0 {
		if r.left--; r.left < 0 {
			return nil, fmt.Errorf("this document's aliases expand to more than %d nodes", aliasBudget)
		}
	}
	if n.Kind == yaml.AliasNode {
		if n.Alias == nil {
			return nil, fmt.Errorf("the alias *%s refers to nothing", n.Value)
		}
		if r.path[n.Alias] {
			return nil, fmt.Errorf("the alias *%s refers to itself", n.Value)
		}
		r.path[n.Alias] = true
		defer delete(r.path, n.Alias)
		return r.resolve(n.Alias, at)
	}
	if len(n.Content) == 0 {
		return n, nil
	}
	out := *n
	out.Anchor = ""
	// Re-encoded in flow style, a blank value comes back as "" rather than null.
	out.Style &^= yaml.FlowStyle
	out.Content = make([]*yaml.Node, len(n.Content))
	// Keys compare by text, since 200 and "200" are one key in JSON. Only a <<
	// that merges is apart from a "<<" that is a key like any other.
	type key struct {
		text  string
		merge bool
	}
	lines := map[key]int{}
	merge := -1
	for i, c := range n.Content {
		sub, err := r.resolve(c, childPath(n, i, at, out.Content))
		if err != nil {
			return nil, err
		}
		if n.Kind == yaml.MappingNode && i%2 == 0 && sub.Kind == yaml.ScalarNode {
			k := key{sub.Value, isMerge(sub)}
			if first, ok := lines[k]; ok {
				return nil, fmt.Errorf("%s%q is written twice in one mapping, on lines %d and %d", prefix(at), sub.Value, first, c.Line)
			}
			// Where the key is written, which for an alias is not its anchor.
			lines[k] = c.Line
			if k.merge {
				merge = i
			}
		}
		out.Content[i] = sub
	}
	if merge >= 0 {
		var err error
		if out.Content, err = expandMerge(out.Content, merge); err != nil {
			return nil, fmt.Errorf("%s%w", prefix(at), err)
		}
	}
	return &out, nil
}

// expandMerge is a mapping's content with the << at index at replaced by the
// keys it merges in, which follow the written ones. A key written in the mapping
// beats a merged one, and an earlier merge source beats a later one.
func expandMerge(content []*yaml.Node, at int) ([]*yaml.Node, error) {
	sources := []*yaml.Node{content[at+1]}
	if sources[0].Kind == yaml.SequenceNode {
		sources = sources[0].Content
	}
	out := slices.Concat(content[:at], content[at+2:])
	have := map[string]bool{}
	for i := 0; i < len(out); i += 2 {
		if out[i].Kind == yaml.ScalarNode {
			have[out[i].Value] = true
		}
	}
	for _, src := range sources {
		if src.Kind != yaml.MappingNode {
			return nil, errors.New("<< merges a mapping or a list of mappings, and nothing else")
		}
		for i := 0; i+1 < len(src.Content); i += 2 {
			k := src.Content[i]
			if k.Kind == yaml.ScalarNode {
				if have[k.Value] {
					continue
				}
				have[k.Value] = true
			}
			out = append(out, k, src.Content[i+1])
		}
	}
	return out, nil
}

// isMerge reports a << that merges, which a quoted "<<" does not.
func isMerge(k *yaml.Node) bool { return k.ShortTag() == "!!merge" }

// childPath is where the i'th node of n sits, in the document's own paths:
// a mapping value under its key, a sequence element by index.
func childPath(n *yaml.Node, i int, at string, resolved []*yaml.Node) string {
	switch {
	case n.Kind == yaml.SequenceNode:
		return fmt.Sprintf("%s[%d]", at, i)
	case n.Kind != yaml.MappingNode || i%2 == 0:
		return at
	case at == "":
		return resolved[i-1].Value
	}
	return at + "." + resolved[i-1].Value
}

func prefix(at string) string {
	if at == "" {
		return ""
	}
	return at + ": "
}
