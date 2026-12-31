package node

import (
	"fmt"
	"strings"

	"cel.dev/cel-go/common/types"
)

// CheckArgv refuses a run: that names no command, or that holds a NUL, which
// would end the argument early. Strings with a = ahead of the command set
// variables for it, as in [LANG=C, tool], unless they start with a /: those are
// paths. The app's Watcher.run decides it the same way. Only the command has to
// say something: an empty argument is one a command may be given.
func CheckArgv(path string, argv []string) error { return checkArgv(path, argv, CommandAt(argv)) }

// CheckArgvHoles is CheckArgv for a run: that may have {{ }} holes, an action's.
func CheckArgvHoles(path string, argv []string) error {
	return checkArgv(path, argv, CommandAtHoles(argv))
}

func checkArgv(path string, argv []string, command int) error {
	if len(argv) == 0 {
		return fmt.Errorf("%s: empty; run takes the argv of a command", path)
	}
	if command == len(argv) {
		return fmt.Errorf("%s: sets variables but names no command to run with them", path)
	}
	if strings.TrimSpace(argv[command]) == "" {
		return fmt.Errorf("%s[%d]: empty; it names the command to run", path, command)
	}
	for i, arg := range argv {
		if strings.ContainsRune(arg, 0) {
			return fmt.Errorf("%s[%d]: holds a NUL character, which no command can be given", path, i)
		}
	}
	return nil
}

// CommandAt is the index of the command in a run:, after the strings that set
// variables for it, or len(argv) when they are all there is.
func CommandAt(argv []string) int { return commandAt(argv, func(arg string) string { return arg }) }

// CommandAtHoles is CommandAt for a run: that may have {{ }} holes. What a hole
// gives never makes its string one that sets a variable, since nothing says what
// that is until the app polls: only the text around it does, or a hole that is a
// string literal. The app takes this count as given, and looks only for a string
// ahead of it that came out as a path.
func CommandAtHoles(argv []string) int { return commandAt(argv, knownText) }

// knownText is s with each {{ }} hole as the string literal it is, or left out.
func knownText(s string) string {
	var b strings.Builder
	for {
		before, after, found := cutHole(s)
		b.WriteString(before)
		if !found {
			return b.String()
		}
		if text, ok := literal(s[len(before)+2 : len(s)-len(after)-2]).(types.String); ok {
			b.WriteString(string(text))
		}
		s = after
	}
}

func commandAt(argv []string, known func(string) string) int {
	command := 0
	for command < len(argv) && SetsVariable(known(argv[command])) {
		command++
	}
	return command
}

// SetsVariable is whether a string ahead of the command sets a variable for it.
func SetsVariable(arg string) bool {
	return strings.Contains(arg, "=") && !strings.HasPrefix(arg, "/")
}
