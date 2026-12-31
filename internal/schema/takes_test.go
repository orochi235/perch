package schema

import (
	"reflect"
	"regexp"
	"slices"
	"strings"
	"testing"
	"unicode/utf8"
)

// takes reports whether the JSON Schema s accepts v, a value decoded from JSON
// or YAML. It knows the draft-07 keywords perch's schemas use and fails the
// test on any other, so a new keyword cannot pass unchecked.
func takes(t *testing.T, doc map[string]any, s, v any) bool {
	t.Helper()
	if b, ok := s.(bool); ok {
		return b
	}
	m, ok := s.(map[string]any)
	if !ok {
		t.Fatalf("schema %v is not an object", s)
	}
	obj, isObj := v.(map[string]any)
	list, isList := v.([]any)
	str, isStr := v.(string)
	num, isNum := number(v)
	matching := func(branches any) int {
		n := 0
		for _, b := range branches.([]any) {
			if takes(t, doc, b, v) {
				n++
			}
		}
		return n
	}
	ok = true
	for key, rule := range m {
		switch key {
		case "$schema", "title", "description", "definitions":
		case "$ref":
			path := strings.ReplaceAll(strings.TrimPrefix(rule.(string), "#/"), "/", ".")
			ok = takes(t, doc, walk(t, doc, path), v)
		case "anyOf":
			ok = matching(rule) > 0
		case "oneOf":
			ok = matching(rule) == 1
		case "allOf":
			ok = matching(rule) == len(rule.([]any))
		case "not":
			ok = !takes(t, doc, rule, v)
		case "type":
			types, isUnion := rule.([]any)
			if !isUnion {
				types = []any{rule}
			}
			ok = false
			for _, ty := range types {
				ok = ok || typeName(v) == ty || ty == "number" && isNum
			}
		case "enum":
			ok = false
			for _, e := range rule.([]any) {
				ok = ok || reflect.DeepEqual(e, v)
			}
		case "pattern":
			ok = !isStr || compiled(rule.(string)).MatchString(str)
		case "minLength":
			ok = !isStr || float64(utf8.RuneCountInString(str)) >= rule.(float64)
		case "minimum":
			ok = !isNum || num >= rule.(float64)
		case "maximum":
			ok = !isNum || num <= rule.(float64)
		case "exclusiveMinimum":
			ok = !isNum || num > rule.(float64)
		case "minItems":
			ok = !isList || float64(len(list)) >= rule.(float64)
		case "maxItems":
			ok = !isList || float64(len(list)) <= rule.(float64)
		case "dependencies":
			for name, needs := range rule.(map[string]any) {
				if _, has := obj[name]; has {
					ok = ok && takes(t, doc, needs, v)
				}
			}
		case "contains":
			ok = !isList || slices.ContainsFunc(list, func(e any) bool { return takes(t, doc, rule, e) })
		case "items":
			// A list of schemas is by position, and additionalItems takes the rest.
			each, isTuple := rule.([]any)
			for i, e := range list {
				switch {
				case !isTuple:
					ok = ok && takes(t, doc, rule, e)
				case i < len(each):
					ok = ok && takes(t, doc, each[i], e)
				default:
					ok = ok && takes(t, doc, m["additionalItems"], e)
				}
			}
		case "additionalItems":
		case "minProperties":
			ok = !isObj || float64(len(obj)) >= rule.(float64)
		case "maxProperties":
			ok = !isObj || float64(len(obj)) <= rule.(float64)
		case "required":
			for _, name := range rule.([]any) {
				_, has := obj[name.(string)]
				ok = ok && (!isObj || has)
			}
		case "propertyNames":
			for name := range obj {
				ok = ok && takes(t, doc, rule, name)
			}
		case "properties":
			for name, sub := range rule.(map[string]any) {
				if pv, has := obj[name]; has {
					ok = ok && takes(t, doc, sub, pv)
				}
			}
		case "additionalProperties":
			declared, _ := m["properties"].(map[string]any)
			for name, pv := range obj {
				if _, has := declared[name]; !has {
					ok = ok && takes(t, doc, rule, pv)
				}
			}
		default:
			t.Fatalf("takes does not know the keyword %q", key)
		}
		if !ok {
			return false
		}
	}
	return true
}

// patterns holds each pattern takes has compiled, since the tests put hundreds of
// values to the same few dozen and the URL ones are long.
var patterns = map[string]*regexp.Regexp{}

func compiled(pattern string) *regexp.Regexp {
	re, ok := patterns[pattern]
	if !ok {
		re = regexp.MustCompile(pattern)
		patterns[pattern] = re
	}
	return re
}

func number(v any) (float64, bool) {
	switch n := v.(type) {
	case int:
		return float64(n), true
	case float64:
		return n, true
	}
	return 0, false
}

func typeName(v any) string {
	switch v.(type) {
	case nil:
		return "null"
	case bool:
		return "boolean"
	case string:
		return "string"
	case int:
		return "integer"
	case float64:
		return "number"
	case []any:
		return "array"
	case map[string]any:
		return "object"
	}
	return "unknown"
}
