package render

import (
	"fmt"

	"github.com/orochi235/perch/v2/internal/backend/swiftappkit/swift"
	"github.com/orochi235/perch/v2/internal/celswift"
	"github.com/orochi235/perch/v2/internal/spec"
)

// emitQuit writes renderQuit: the first rule whose condition holds, lowered in
// order so the fallback cannot outrank a guarded rule.
func emitQuit(b *swift.Buf, s *spec.Spec, e *celswift.Env, g *menuGen) error {
	if len(s.App.Quit) == 0 {
		return nil
	}
	b.Line("")
	b.Line("func renderQuit(_ results: Results) -> QuitPrompt? {")
	b.In()
	for i, r := range s.App.Quit {
		path := fmt.Sprintf("app.quit[%d]", i)
		guarded := r.When != ""
		if guarded {
			cond, err := e.LowerCondition(r.When)
			if err != nil {
				return fmt.Errorf("%s.when: %w", path, err)
			}
			b.Line("if %s {", cond)
			b.In()
		}
		confirm, err := e.LowerTemplate(r.Confirm)
		if err != nil {
			return fmt.Errorf("%s.confirm: %w", path, err)
		}
		detail, err := e.LowerTemplate(r.Detail)
		if err != nil {
			return fmt.Errorf("%s.detail: %w", path, err)
		}
		b.Line("return QuitPrompt(")
		b.In()
		b.Line("message: %s,", confirm)
		b.Line("detail: %s,", detail)
		if len(r.Buttons) == 0 {
			b.Line("buttons: [])")
		} else {
			b.Line("buttons: [")
			b.In()
			for j, btn := range r.Buttons {
				at := fmt.Sprintf("%s.buttons[%d]", path, j)
				text, err := e.LowerTemplate(btn.Text)
				if err != nil {
					return fmt.Errorf("%s.text: %w", at, err)
				}
				action := "nil"
				if btn.Action.Kind != spec.ActionNone {
					lowered, err := g.action(btn.Action, e, at, "")
					if err != nil {
						return err
					}
					action = lowered
				}
				b.Line("QuitChoice(text: %s, action: %s),", text, action)
			}
			b.Out()
			b.Line("])")
		}
		b.Out()
		if guarded {
			b.Out()
			b.Line("}")
		}
	}
	b.Out()
	b.Line("}")
	return nil
}

// items lowers each item against the environment of the scope it came from:
// crossing into a template's items leaves the file's names, it included.
