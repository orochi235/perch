package menu

// verbLabel is what an agent: item says when its text: is left out.
var verbLabel = map[AgentVerb]string{
	AgentStart:   "Start",
	AgentStop:    "Stop",
	AgentRestart: "Restart",
	AgentEnable:  "Start at Login",
	AgentDisable: "Don't Start at Login",
}

// defaultLabel is the text of an item that leaves text: out: its verb's or its
// toggle's label, or none.
func defaultLabel(a Action, t Toggle) string {
	switch {
	case a.Kind == ActionAgent:
		return verbLabel[a.Verb]
	case t.IsZero():
		return ""
	case t.Negated:
		return verbLabel[AgentDisable]
	}
	return verbLabel[AgentEnable]
}

// verbGuard is when a verb can work, written against the watch the item acts
// on. start is bootstrap, which fails on a label launchd already holds. enable
// and disable set a flag launchd keeps by label, so they need no plist.
func verbGuard(target string, v AgentVerb) string {
	switch v {
	case AgentStart:
		return target + ".installed && !" + target + ".loaded"
	case AgentStop:
		return target + ".loaded"
	case AgentEnable:
		return "!" + target + ".enabled"
	case AgentDisable:
		return target + ".enabled"
	}
	return target + ".installed"
}

// GuardVerbs guards every agent: and toggle: item, so a menu never offers a verb
// that fails.
func GuardVerbs(items []Item) {
	for i := range items {
		it := &items[i]
		GuardVerbs(it.Menu)
		switch {
		case it.Action.Kind == ActionAgent:
			it.Guard = verbGuard(it.Action.Agent, it.Action.Verb)
		case !it.Toggle.IsZero():
			it.Guard = it.Toggle.Target + ".installed"
		}
	}
}
