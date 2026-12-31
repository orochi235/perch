package main

import (
	"slices"
	"testing"
)

func TestSplitArgvQuotesAsAShellDoesAndExpandsNothing(t *testing.T) {
	for line, want := range map[string][]string{
		`onto top  --once`:                 {"onto", "top", "--once"},
		`cat "My Sample.json"`:             {"cat", "My Sample.json"},
		`cat 'My Sample.json'`:             {"cat", "My Sample.json"},
		`cat My\ Sample.json`:              {"cat", "My Sample.json"},
		`a"b c"'d e'f`:                     {"ab cd ef"},
		`echo "" ''`:                       {"echo", "", ""},
		`echo '\"' "it's" "\"\\\n"`:        {"echo", `\"`, "it's", `"\\n`},
		`echo $HOME "$HOME" ~ *.go`:        {"echo", "$HOME", "$HOME", "~", "*.go"},
		"echo `id` $(id) | cat > x;":       {"echo", "`id`", "$(id)", "|", "cat", ">", "x;"},
		" \t\n":                            nil,
		"echo \xe9 '\xe9' \"\\\xe9\" 天\\気": {"echo", "\xe9", "\xe9", "\\\xe9", "天気"},
		"echo a\rb \r":                     {"echo", "a\rb", "\r"},
		"onto \\\n top \\\n":               {"onto", "top"},
		"onto --on\\\nce":                  {"onto", "--once"},
		"echo \"a\\\nb\" 'a\\\nb'":         {"echo", "ab", "a\\\nb"},
	} {
		if got, err := splitArgv(line); err != nil || !slices.Equal(got, want) {
			t.Errorf("splitArgv(%s) = %q, %v; want %q", line, got, err, want)
		}
	}
	for _, line := range []string{`cat "My`, `cat 'My`, `cat "My\"`, `cat My\`} {
		if got, err := splitArgv(line); err == nil {
			t.Errorf("splitArgv(%s) = %q, want it refused", line, got)
		}
	}
}
