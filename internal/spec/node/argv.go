package node

import (
	"fmt"
	"strings"
)

// CheckArgv refuses a run: that names no command, or that holds a NUL, which
// would end the argument early. Strings with a = ahead of the command set
// variables for it, as in [LANG=C, tool], unless they start with a /: those are
// paths. The app's Watcher.run decides it the same way. Only the command has to
// say something: an empty argument is one a command may be given.
func CheckArgv(path string, argv []string) error {
	if len(argv) == 0 {
		return fmt.Errorf("%s: empty; run takes the argv of a command", path)
	}
	command := CommandAt(argv)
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
func CommandAt(argv []string) int {
	command := 0
	// A = inside a hole is the expression's, and says nothing of what it gives.
	for command < len(argv) && SetsVariable(FillHoles(argv[command], "")) {
		command++
	}
	return command
}

// SetsVariable is whether a string ahead of the command sets a variable for it.
func SetsVariable(arg string) bool {
	return strings.Contains(arg, "=") && !strings.HasPrefix(arg, "/")
}
