package node

import (
	"bytes"
	"fmt"
	"io"

	"gopkg.in/yaml.v3"
)

// Document reads the one YAML document src holds, with its aliases resolved,
// or nil when src holds none.
func Document(src []byte) (*yaml.Node, error) {
	root, err := SoleDocument(src)
	if root == nil || err != nil {
		return nil, err
	}
	return ResolveAliases(root)
}

// SoleDocument is Document with the aliases left as written, for a reader that
// must not fail on a part of the file it does not read. yaml.Unmarshal stops
// after the first document, so anything past a --- would be dropped without a
// word.
func SoleDocument(src []byte) (*yaml.Node, error) {
	dec := yaml.NewDecoder(bytes.NewReader(src))
	var doc yaml.Node
	if err := dec.Decode(&doc); err == io.EOF {
		return nil, nil
	} else if err != nil {
		return nil, err
	}
	if err := dec.Decode(new(yaml.Node)); err == nil {
		return nil, fmt.Errorf("want one YAML document, got another after ---")
	} else if err != io.EOF {
		return nil, err
	}
	return doc.Content[0], nil
}
