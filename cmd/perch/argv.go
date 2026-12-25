package main

import (
	"errors"
	"strings"
)

// splitArgv splits a command line into its argv, quoted as a shell would have
// it: single quotes keep everything, double quotes everything but a backslash
// before one of $ ` " \, and a bare backslash keeps the character after it.
// Outside single quotes a backslash before a newline continues the line, and
// both are dropped. Nothing is expanded, and |, > and the like are ordinary
// characters.
func splitArgv(line string) ([]string, error) {
	var argv []string
	var arg strings.Builder
	var quote rune   // the open quote, or 0
	inArg := false   // an argument has begun, though "" may leave it empty
	escaped := false // the last character was a backslash that may keep this one
	for _, r := range line {
		switch {
		case escaped:
			escaped = false
			if r == '\n' {
				continue // begins no argument, so not inArg
			}
			inArg = true
			if quote == '"' && !strings.ContainsRune("$`\"\\", r) {
				arg.WriteByte('\\')
			}
			arg.WriteRune(r)
		case r == '\\' && quote != '\'':
			escaped = true
		case quote != 0:
			if r == quote {
				quote = 0
			} else {
				arg.WriteRune(r)
			}
		case r == '\'' || r == '"':
			quote, inArg = r, true
		case strings.ContainsRune(" \t\r\n", r):
			if inArg {
				argv = append(argv, arg.String())
				arg.Reset()
				inArg = false
			}
		default:
			arg.WriteRune(r)
			inArg = true
		}
	}
	if quote != 0 {
		return nil, errors.New("unclosed " + string(quote))
	}
	if escaped {
		return nil, errors.New(`nothing after the last \`)
	}
	if inArg {
		argv = append(argv, arg.String())
	}
	return argv, nil
}
