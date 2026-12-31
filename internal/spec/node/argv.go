package node

import (
	"fmt"
	"strings"
)

// CheckArgv refuses a run: that names no command, or that holds a NUL, which
// would end the argument early. Strings with a = ahead of the command set
// variables for it, as in [LANG=C, tool], unless they start with a /: those are
// paths. One that starts with the = names no variable. The app's Watcher.run
// decides it the same way. Only the command has to
// say something: an empty argument is one a command may be given.
//
// It reads each string as it stands, braces included, which is how a watch's is
// run. An action's may have holes: CheckArgvHoles.
func CheckArgv(path string, argv []string) error {
	return checkArgv(path, argv, CommandAt(argv))
}

// CheckArgvHoles is CheckArgv for an argv that may have {{ }} holes. A = inside
// a hole is the expression's, and says nothing of what it gives.
func CheckArgvHoles(path string, argv []string) error {
	filled := make([]string, len(argv))
	for i, arg := range argv {
		filled[i] = FillHoles(arg, "")
	}
	return checkArgv(path, argv, CommandAt(filled))
}

// checkArgv is CheckArgv of an argv whose command is at index command.
func checkArgv(path string, argv []string, command int) error {
	if len(argv) == 0 {
		return fmt.Errorf("%s: empty; run takes the argv of a command", path)
	}
	for i, arg := range argv[:command] {
		if strings.HasPrefix(arg, "=") {
			return fmt.Errorf("%s[%d]: %q names no variable ahead of its =", path, i, arg)
		}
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

// CommandAt is the index of the command in an argv read as it stands, after the
// strings that set variables for it, or len(argv) when they are all there is.
func CommandAt(argv []string) int {
	command := 0
	for command < len(argv) && setsVariable(argv[command]) {
		command++
	}
	return command
}

func setsVariable(arg string) bool {
	return strings.Contains(arg, "=") && !strings.HasPrefix(arg, "/")
}
