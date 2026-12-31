package swiftappkit

import (
	"os/exec"
	"strconv"
	"strings"
	"testing"

	"github.com/orochi235/perch/v2/internal/spec"
)

// strictURLs is what perch emits for URLs that hold what RFC 3986 does not
// allow, and for a few that are fine and come out as written.
var strictURLs = map[string]string{
	"http://localhost:4747/Monthly Report":                  "http://localhost:4747/Monthly%20Report",
	"http://h/a[1]?b[]={c}|\\^`\"<>":                        "http://h/a%5B1%5D?b%5B%5D=%7Bc%7D%7C%5C%5E%60%22%3C%3E",
	"http://h/%20?a=100%&b=%2&c=%zz":                        "http://h/%20?a=100%25&b=%252&c=%25zz",
	"http://h/#a#b c":                                       "http://h/#a%23b%20c",
	"http://h/caf\u00e9":                                    "http://h/caf%C3%A9",
	"http://Caf\u00e9.example:80/x":                         "http://xn--caf-dma.example:80/x",
	"http://a@b:c@h/":                                       "http://a%40b:c@h/",
	"http://[fe80::1%25\u00e9]:80/":                         "http://[fe80::1%25%C3%A9]:80/",
	"http://[fe80::1%25en0]:80/":                            "http://[fe80::1%25en0]:80/",
	"HTTP://u:p%40@My_Host.local/a;b=c,d/?e=f&g=h+i/?#/j?k": "HTTP://u:p%40@My_Host.local/a;b=c,d/?e=f&g=h+i/?#/j?k",
}

// Before macOS 14, Foundation makes no URL at all of text RFC 3986 does not
// allow. From there on it can be asked to be as strict.
const strictURLProbe = `
import Foundation

for s in [URLS] {
    if #available(macOS 14, *), URL(string: s, encodingInvalidCharacters: false) == nil { print("refused", s) }
}
`

func TestAStaticURLIsEmittedAsEveryMacOSReadsIt(t *testing.T) {
	var emitted []string
	for written, want := range strictURLs {
		url := strconv.Quote(written)
		files := emit(t, `
app: {name: w, id: dev.example.w, icon: gear, interval: 5s}
window: {url: `+url+`}
watch: {w: {http: `+url+`}}
menu: [{text: Post, post: {url: `+url+`}}]
`)
		for file, call := range map[string]string{"main.swift": "url: ", "PerchRender.swift": ".post(url: "} {
			if s := call + strconv.Quote(want); !strings.Contains(files[file], s) {
				t.Errorf("%s: %s lacks %s", written, file, s)
			}
		}
		if s := "Watcher.http(" + strconv.Quote(want) + ")"; !strings.Contains(files["main.swift"], s) {
			t.Errorf("%s: main.swift lacks %s", written, s)
		}
		emitted = append(emitted, strconv.Quote(want))
	}
	out, err := exec.Command(buildProbe(t, strings.Replace(strictURLProbe, "URLS", strings.Join(emitted, ", "), 1))).CombinedOutput()
	if err != nil || len(out) > 0 {
		t.Errorf("Foundation refuses some of them: %v\n%s", err, out)
	}
}

func TestAHostNoURLCanNameIsRefused(t *testing.T) {
	for _, host := range []string{"<host>", `a"b`, "a]b", "x\uff1c.example", "\u00ad"} {
		for path, key := range map[string]string{"window.url": "window: {url: ", "watch.w.http": "watch: {w: {http: "} {
			doc := "app: {name: w, id: dev.example.w, icon: gear, interval: 5s}\n" + key + strconv.Quote("http://"+host+"/") + strings.Repeat("}", strings.Count(key, "{")) + "\n"
			if _, err := spec.Parse([]byte(doc)); err == nil || !strings.Contains(err.Error(), path+": ") || !strings.Contains(err.Error(), "names the host") {
				t.Errorf("%s in %s: err = %v", host, path, err)
			}
		}
	}
}
