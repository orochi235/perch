package node

import (
	"strings"
	"testing"
)

func jsonOf(t *testing.T, src string) (string, error) {
	t.Helper()
	n, err := Document([]byte(src))
	if err != nil {
		t.Fatalf("%s: %v", src, err)
	}
	return JSON(n)
}

func TestJSONKeepsWhatWasWritten(t *testing.T) {
	for src, want := range map[string]string{
		"{200: ok, 404: missing}":                      `{"200":"ok","404":"missing"}`,
		"{true: a, 1.50: b, 2026-12-18: c}":            `{"1.50":"b","2026-12-18":"c","true":"a"}`,
		"{date: 2026-12-18, at: 2026-12-18T09:00:00Z}": `{"at":"2026-12-18T09:00:00Z","date":"2026-12-18"}`,
		"[2026-12-18, {1: {2: [x]}}]":                  `["2026-12-18",{"1":{"2":["x"]}}]`,
		"{n: 0x10, f: 1.5, b: true, z: ~, s: '7'}":     `{"b":true,"f":1.5,"n":16,"s":"7","z":null}`,
		"{html: '<a&b>', none: [], empty: {}}":         `{"empty":{},"html":"<a&b>","none":[]}`,
	} {
		if got, err := jsonOf(t, src); err != nil || got != want {
			t.Errorf("%s = %s, %v; want %s", src, got, err, want)
		}
	}
}

func TestJSONMergesAsYAMLDoes(t *testing.T) {
	const anchors = "a: &a {x: 1, y: 1, 200: a}\nb: &b {y: 2, z: 2}\n"
	for src, want := range map[string]string{
		"c: {x: 0, <<: *a}":        `"c":{"200":"a","x":0,"y":1}`,
		"c: {<<: *a, x: 0}":        `"c":{"200":"a","x":0,"y":1}`,
		"c: {<<: [*a, *b]}":        `"c":{"200":"a","x":1,"y":1,"z":2}`,
		"c: {<<: [*b, *a], z: 0}":  `"c":{"200":"a","x":1,"y":2,"z":0}`,
		"c: {<<: {<<: *a, x: 5}}":  `"c":{"200":"a","x":5,"y":1}`,
		"c: {\"<<\": lit, z: 0}\n": `"c":{"<<":"lit","z":0}`,
	} {
		if got, err := jsonOf(t, anchors+src); err != nil || !strings.HasSuffix(got, want+"}") {
			t.Errorf("%s = %s, %v; want it to end %s", src, got, err, want)
		}
	}
}

func TestJSONRefusesWhatHasNoForm(t *testing.T) {
	for src, want := range map[string]string{
		"{? [a, b] : c}": "a key is itself a list or a mapping",
		"{? {a: b} : c}": "a key is itself a list or a mapping",
		"{<<: 3}":        "merges a mapping or a list of mappings",
	} {
		if got, err := jsonOf(t, src); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s = %s, %v; want %q", src, got, err, want)
		}
	}
}
