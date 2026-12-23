package node

import (
	"fmt"
	"strings"
)

// CheckArgv refuses a run: that names no command, or that holds a NUL, which
// would end the argument early. Only the first string has to say something: an
// empty argument is one a command may be given.
func CheckArgv(path string, argv []string) error {
	if len(argv) == 0 {
		return fmt.Errorf("%s: empty; run takes the argv of a command", path)
	}
	if strings.TrimSpace(argv[0]) == "" {
		return fmt.Errorf("%s[0]: empty; it names the command to run", path)
	}
	for i, arg := range argv {
		if strings.ContainsRune(arg, 0) {
			return fmt.Errorf("%s[%d]: holds a NUL character, which no command can be given", path, i)
		}
	}
	return nil
}
