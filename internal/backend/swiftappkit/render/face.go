package render

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/orochi235/perch/v2/internal/backend/swiftappkit/swift"
	"github.com/orochi235/perch/v2/internal/celswift"
	"github.com/orochi235/perch/v2/internal/spec"
)

// emitFace writes the first-match-wins status chain. An unguarded rule ends the
// chain, which is why the spec requires it to be last.
func emitFace(b *swift.Buf, s *spec.Spec, e *celswift.Env, scopes map[string]*celswift.Env) error {
	b.Line("func renderFace(_ results: Results) -> Face {")
	b.In()
	mutated := anyRule(s, func(r spec.StatusRule) bool {
		return !r.Icon.IsZero() || !r.Tint.IsZero() || r.Dim || r.Badge != ""
	})
	if s.App.Tint.IsZero() {
		b.Line("%s face = Face(icon: %s)", bind(mutated), swiftIcon(s.App.Icon))
	} else {
		tint, err := swiftTint(s.App.Tint, "Prefs.tint(or: "+celswift.SwiftString(s.App.Tint.Color)+")", e)
		if err != nil {
			return fmt.Errorf("app.tint.opacity: %w", err)
		}
		b.Line("%s face = Face(icon: %s, tint: %s)", bind(mutated), swiftIcon(s.App.Icon), tint)
	}

	for i, rule := range s.Status {
		re := e
		if rule.Scope != "" {
			re = scopes[rule.Scope]
		}
		switch {
		case rule.When == "" && i == 0:
			b.Line("if true {")
		case rule.When == "":
			b.Line("} else {")
		default:
			cond, err := re.LowerCondition(rule.When)
			if err != nil {
				return fmt.Errorf("%s.when: %w", rule.Path(), err)
			}
			if i == 0 {
				b.Line("if %s {", cond)
			} else {
				b.Line("} else if %s {", cond)
			}
		}
		b.In()
		if !rule.Icon.IsZero() {
			b.Line("face.icon = %s", swiftIcon(rule.Icon))
		}
		if !rule.Tint.IsZero() {
			tint, err := swiftTint(rule.Tint, celswift.SwiftString(rule.Tint.Color), re)
			if err != nil {
				return fmt.Errorf("%s.tint.opacity: %w", rule.Path(), err)
			}
			b.Line("face.tint = %s", tint)
		}
		if rule.Dim {
			b.Line("face.dim = true")
		}
		if rule.Badge != "" {
			badge, err := re.LowerText(rule.Badge)
			if err != nil {
				return fmt.Errorf("%s.badge: %w", rule.Path(), err)
			}
			b.Line("face.badge = %s", badge)
		}
		b.Out()
	}
	if len(s.Status) > 0 {
		b.Line("}")
	}

	b.Line("return face")
	b.Out()
	b.Line("}")
	b.Line("")
	return nil
}

// swiftIcon writes the MenuIcon the runtime switches on. A spec that names a
// bare symbol emits exactly what it always did.
func swiftIcon(i spec.Icon) string {
	if i.Asset != "" {
		return "MenuIcon.asset(" + celswift.SwiftString(i.Asset) + ")"
	}
	return "MenuIcon.symbol(" + celswift.SwiftString(i.Symbol) + ")"
}

// swiftTint takes the color as a Swift expression, so the app's tint can read
// it from the user's preferences.
func swiftTint(t spec.Tint, color string, e *celswift.Env) (string, error) {
	corner, side, _ := strings.Cut(string(t.Corner), "-")
	alpha := strconv.FormatFloat(t.Alpha, 'f', -1, 64)
	if t.Opacity != "" {
		n, err := e.LowerNumber(t.Opacity)
		if err != nil {
			return "", err
		}
		alpha = "CGFloat(" + n + ")"
	}
	return fmt.Sprintf("Tint(color: %s, alpha: %s, style: .%s, size: .%s, corner: .%s%s, wrap: .%s, menu: %t)",
		color, alpha,
		t.Style, t.Size, corner, strings.ToUpper(side[:1])+side[1:], t.Wrap, t.Menu), nil
}

func anyRule(s *spec.Spec, pred func(spec.StatusRule) bool) bool {
	for _, r := range s.Status {
		if pred(r) {
			return true
		}
	}
	return false
}

func bind(mutated bool) string {
	if mutated {
		return "var"
	}
	return "let"
}
