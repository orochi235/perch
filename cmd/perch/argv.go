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
// characters. It goes by bytes, since an argument need not be UTF-8 and every
// character that means something here is one byte.
func splitArgv(line string) ([]string, error) {
	var argv []string
	var arg strings.Builder
	var quote byte   // the open quote, or 0
	inArg := false   // an argument has begun, though "" may leave it empty
	escaped := false // the last character was a backslash that may keep this one
	for i := range len(line) {
		b := line[i]
		switch {
		case escaped:
			escaped = false
			if b == '\n' {
				continue // begins no argument, so not inArg
			}
			inArg = true
			if quote == '"' && strings.IndexByte("$`\"\\", b) < 0 {
				arg.WriteByte('\\')
			}
			arg.WriteByte(b)
		case b == '\\' && quote != '\'':
			escaped = true
		case quote != 0:
			if b == quote {
				quote = 0
			} else {
				arg.WriteByte(b)
			}
		case b == '\'' || b == '"':
			quote, inArg = b, true
		case strings.IndexByte(" \t\n", b) >= 0:
			if inArg {
				argv = append(argv, arg.String())
				arg.Reset()
				inArg = false
			}
		default:
			arg.WriteByte(b)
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
