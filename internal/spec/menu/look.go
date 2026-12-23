package menu

import (
	"fmt"
	"slices"
	"strings"

	"github.com/orochi235/perch/v2/internal/spec/node"
)

// FontWeights are the names weight: takes.
var FontWeights = []string{"ultralight", "thin", "light", "regular", "medium", "semibold", "bold", "heavy", "black"}

// Look is how an item's label is drawn beyond its text and icon. Size and
// Indent are numbers or CEL expressions giving one; Enabled and Header are
// conditions; Weight and Subtitle take {{ }} holes.
type Look struct {
	Size     string
	Weight   string
	Indent   string
	Enabled  string
	Subtitle string
	Key      Hotkey
	Header   string
	// NoGutter drops the checkmark column of the submenu the item opens.
	NoGutter bool
}

func parseLook(f itemFields, path string) (Look, error) {
	size, err := node.Number(&f.Size, path+".size", 6, 32, true, "a font size in points")
	if err != nil {
		return Look{}, err
	}
	indent, err := node.Number(&f.Indent, path+".indent", 0, 15, false, "an indent level")
	if err != nil {
		return Look{}, err
	}
	if f.Weight != "" && !node.HasHole(f.Weight) && !slices.Contains(FontWeights, f.Weight) {
		return Look{}, fmt.Errorf("%s.weight: %q is not one of %v", path, f.Weight, FontWeights)
	}
	enabled, err := itemCondition(&f.Enabled, path+".enabled")
	if err != nil {
		return Look{}, err
	}
	header, err := itemCondition(&f.Header, path+".header")
	if err != nil {
		return Look{}, err
	}
	key, err := ParseHotkey(&f.Key, path+".key")
	if err != nil {
		return Look{}, err
	}
	gutter, err := node.BoolOr(&f.Gutter, path+".gutter", true)
	if err != nil {
		return Look{}, err
	}
	if f.Gutter.Kind != 0 && f.Menu.Kind == 0 {
		return Look{}, fmt.Errorf("%s.gutter: sets the gutter of the submenu the item opens, and it has no menu:", path)
	}
	return Look{Size: size, Weight: f.Weight, Indent: indent, Enabled: enabled, Subtitle: f.Subtitle, Key: key, Header: header,
		NoGutter: !gutter}, nil
}

// checkLook refuses a look the item cannot wear: a shortcut on what has
// nothing to do, or on an item an each: repeats, its own or one above it, and
// a header that acts.
func checkLook(f itemFields, l Look, act Action, sub []Item, repeated bool, path string) error {
	if l.Key.IsSet() {
		switch {
		case repeated:
			return fmt.Errorf("%s.key: an each: would give every row the same shortcut", path)
		case len(sub) > 0:
			return fmt.Errorf("%s.key: a submenu has nothing for a shortcut to do", path)
		case act.Kind == ActionNone && f.Toggle == "":
			return fmt.Errorf("%s.key: the item has no action for a shortcut to run", path)
		}
	}
	// A header: that always holds makes the item only a label. A condition
	// may share an item with a submenu or an action, which are dropped on the
	// rows where it holds, so one each: can give both headings and rows.
	if l.Header != "" {
		always := strings.TrimSpace(l.Header) == "true"
		switch {
		case f.Toggle != "":
			return fmt.Errorf("%s.header: a section header is a label; it takes no toggle:", path)
		case l.Key.IsSet():
			return fmt.Errorf("%s.header: a section header takes no key:", path)
		case always && act.Kind != ActionNone:
			return fmt.Errorf("%s.header: a section header is a label; it takes no action. A header: condition may, and drops it where it holds", path)
		case always && len(sub) > 0:
			return fmt.Errorf("%s.header: a section header is a label; it takes no submenu. A header: condition may, and drops it where it holds", path)
		}
	}
	return nil
}
