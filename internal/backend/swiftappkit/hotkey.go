package swiftappkit

import (
	"fmt"
	"strings"

	"github.com/orochi235/perch/v2/internal/backend/swiftappkit/swift"
	"github.com/orochi235/perch/v2/internal/celswift"
	"github.com/orochi235/perch/v2/internal/spec"
)

// carbonKeys names each of spec.HotkeyKeys as Carbon's virtual key code.
var carbonKeys = func() map[string]string {
	keys := map[string]string{
		"space": "kVK_Space", "return": "kVK_Return", "tab": "kVK_Tab",
		"escape": "kVK_Escape", "delete": "kVK_Delete", "forwarddelete": "kVK_ForwardDelete",
		"left": "kVK_LeftArrow", "right": "kVK_RightArrow", "up": "kVK_UpArrow", "down": "kVK_DownArrow",
		"home": "kVK_Home", "end": "kVK_End", "pageup": "kVK_PageUp", "pagedown": "kVK_PageDown",
		"-": "kVK_ANSI_Minus", "=": "kVK_ANSI_Equal", "[": "kVK_ANSI_LeftBracket",
		"]": "kVK_ANSI_RightBracket", ";": "kVK_ANSI_Semicolon", "'": "kVK_ANSI_Quote",
		",": "kVK_ANSI_Comma", ".": "kVK_ANSI_Period", "/": "kVK_ANSI_Slash",
		"\\": "kVK_ANSI_Backslash", "`": "kVK_ANSI_Grave",
	}
	for _, k := range spec.HotkeyKeys() {
		if _, ok := keys[k]; ok {
			continue
		}
		if len(k) == 1 {
			keys[k] = "kVK_ANSI_" + strings.ToUpper(k)
		} else {
			keys[k] = "kVK_F" + k[1:]
		}
	}
	return keys
}()

func carbonModifiers(h spec.Hotkey) string {
	var mods []string
	for _, m := range []struct {
		on   bool
		name string
	}{{h.Cmd, "cmdKey"}, {h.Opt, "optionKey"}, {h.Ctrl, "controlKey"}, {h.Shift, "shiftKey"}} {
		if m.on {
			mods = append(mods, m.name)
		}
	}
	if len(mods) == 0 {
		return "0"
	}
	return strings.Join(mods, " | ")
}

// hotkeyType is the runtime type that holds app.hotkey: with a window, one that
// also keeps it off the main menu's shortcuts.
func hotkeyType(s *spec.Spec) string {
	if s.Window != nil {
		return "PerchWindowHotkey"
	}
	return "PerchHotkey"
}

// emitHotkey registers app.hotkey to open the menu, which hands a field: the
// keyboard as a click would.
func emitHotkey(b *swift.Buf, s *spec.Spec) {
	h := s.App.Hotkey
	if !h.IsSet() {
		return
	}
	refused := celswift.SwiftString("perch: the system refused the hotkey " + h.String() + "; another app may hold it")
	args := ""
	if s.Window != nil {
		args = fmt.Sprintf(", name: %s, refused: %s, menu: NSApp.mainMenu", celswift.SwiftString(h.String()), refused)
	}
	b.Line("hotkey = %s(key: %s, modifiers: %s%s) { [weak self] in", hotkeyType(s), carbonKeys[h.Key], carbonModifiers(h), args)
	b.In()
	b.Line("self?.statusItem.button?.performClick(nil)")
	b.Out()
	b.Line("}")
	if s.Window != nil {
		return // it logs a refusal itself, whenever it registers
	}
	b.Line("if hotkey == nil {")
	b.In()
	b.Line("NSLog(\"%%@\", %s)", refused)
	b.Out()
	b.Line("}")
}
