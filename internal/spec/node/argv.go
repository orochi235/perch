package node

import (
	"fmt"
	"strings"
)

// CheckArgv refuses a run: that names no command, or that holds a NUL, which
// would end the argument early. Strings with a = ahead of the command set
// variables for it, as in [LANG=C, tool], unless they start with a /: those are
// paths. One that starts with the = names no variable. Watcher.argvRefusal in
// the app decides it the same way. Only the command has to say something: an
// empty argument is one a command may be given.
//
// It reads each string as it stands, braces included, which is how a watch's is
// run. An action's may have holes: CheckArgvHoles.
func CheckArgv(path string, argv []string) error {
	return checkArgv(path, argv, asWritten)
}

// CheckArgvHoles is CheckArgv for an argv that may have {{ }} holes. What a hole
// gives is known only once the app polls, unless it writes out a literal, so it
// refuses only what the rest already rules out. A string that starts with a hole
// may turn out to be a path, so it can be the command whatever follows.
func CheckArgvHoles(path string, argv []string) error {
	return checkArgv(path, argv, templateParts)
}

func checkArgv(path string, argv []string, read func(string) []part) error {
	if len(argv) == 0 {
		return fmt.Errorf("%s: empty; run takes the argv of a command", path)
	}
	args := make([][]part, len(argv))
	for i, arg := range argv {
		args[i] = read(arg)
	}
	command := 0
	for command < len(args) && setsVariable(args[command]) {
		if strings.HasPrefix(args[command][0].text, "=") {
			return fmt.Errorf("%s[%d]: %q names no variable ahead of its =", path, command, argv[command])
		}
		command++
	}
	if command == len(args) {
		return fmt.Errorf("%s: sets variables but names no command to run with them", path)
	}
	if isBlankText(args[command]) {
		return fmt.Errorf("%s[%d]: empty; it names the command to run", path, command)
	}
	for i, arg := range args {
		if textHas(arg, "\x00") {
			return fmt.Errorf("%s[%d]: holds a NUL character, which no command can be given", path, i)
		}
	}
	return nil
}

// CommandAt is the index of the command in an argv read as it stands, after the
// strings that set variables for it, or len(argv) when they are all there is.
func CommandAt(argv []string) int { return commandAt(argv, asWritten) }

// CommandAtHoles is CommandAt for a run: that may have {{ }} holes. What a hole
// gives never makes its string one that sets a variable, since nothing says what
// that is until the app polls: only the text around it does, or a hole that is a
// literal. The app takes this count as given, and looks only for a string ahead
// of it that came out as a path, as one that starts with a hole may.
func CommandAtHoles(argv []string) int { return commandAt(argv, templateParts) }

func commandAt(argv []string, read func(string) []part) int {
	command := 0
	for command < len(argv) && SetsVariable(knownText(read(argv[command]))) {
		command++
	}
	return command
}

// knownText is the text of parts with each hole left out.
func knownText(parts []part) string {
	var b strings.Builder
	for _, p := range parts {
		b.WriteString(p.text)
	}
	return b.String()
}

// SetsVariable is whether a string ahead of the command sets a variable for it.
func SetsVariable(arg string) bool {
	return strings.Contains(arg, "=") && !strings.HasPrefix(arg, "/")
}

// setsVariable reports a string sure to set a variable if it is ahead of the
// command. A = inside a hole is the expression's, and says nothing of what it
// gives.
func setsVariable(arg []part) bool {
	return len(arg) > 0 && !arg[0].hole && !strings.HasPrefix(arg[0].text, "/") && textHas(arg, "=")
}
