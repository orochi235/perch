// Command site builds perch's documentation site out of docs/. It needs macOS
// and swiftc: a page's menu preview is the Swift perch emits, compiled and run.
package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"

	"github.com/orochi235/perch/v2/internal/site"
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

// run is main without the process: it returns the exit status.
func run(args []string, stdout, stderr io.Writer) int {
	flags := flag.NewFlagSet("site", flag.ContinueOnError)
	flags.SetOutput(stderr)
	root := flags.String("C", ".", "repo directory to build from")
	out := flags.String("o", "_site", "directory to build into")
	serve := flags.String("serve", "", "address to serve the built site on, e.g. [::]:8080")
	if err := flags.Parse(args); errors.Is(err, flag.ErrHelp) {
		return 0
	} else if err != nil {
		return 2
	}
	// The flag package stops at the first positional argument, so an -o after
	// one would go unread and the build replace the default directory.
	if flags.NArg() > 0 {
		fmt.Fprintln(stderr, "unexpected argument:", flags.Arg(0))
		flags.Usage()
		return 2
	}

	dir, err := resolveOut(*out)
	if err != nil {
		fmt.Fprintln(stderr, "site:", err)
		return 1
	}
	if err := site.Build(*root, dir); err != nil {
		fmt.Fprintln(stderr, "site:", err)
		return 1
	}
	fmt.Fprintln(stdout, "built", *out)

	if *serve == "" {
		return 0
	}
	if err := serveDir(dir, *out, *serve, stdout); err != nil {
		fmt.Fprintln(stderr, "site:", err)
		return 1
	}
	return 0
}

// resolveOut is the absolute path the system finds out at, for a build and a
// server that both clean the paths they are given: cleaning one that has not
// been resolved loses a link before a "..". A link that out itself names is
// kept, because a build replaces it and not what it leads to.
func resolveOut(out string) (string, error) {
	if !filepath.IsAbs(out) {
		wd, err := os.Getwd()
		if err != nil {
			return "", err
		}
		out = wd + "/" + out // not Join, which cleans
	}
	parent, last := filepath.Split(strings.TrimRight(out, "/"))
	if last == "" || last == "." || last == ".." {
		return resolveDir(out)
	}
	parent, err := resolveDir(parent)
	if err != nil {
		return "", err
	}
	return filepath.Join(parent, last), nil
}

// resolveDir follows every link in an absolute path, as far along it as there
// is anything: the build makes the rest.
func resolveDir(dir string) (string, error) {
	real, err := filepath.EvalSymlinks(dir)
	if !errors.Is(err, fs.ErrNotExist) {
		return real, err
	}
	parent, last := filepath.Split(strings.TrimRight(dir, "/"))
	parent, err = resolveDir(parent)
	if err != nil {
		return "", err
	}
	return filepath.Join(parent, last), nil
}

// serveDir serves dir on addr until it fails, and says where once the port is
// open: addr may leave the port to the system, as 127.0.0.1:0 does. It calls dir
// by name, which is how the user gave it.
func serveDir(dir, name, addr string, stdout io.Writer) error {
	// Both loopbacks answer only when the host is unset or [::]; 127.0.0.1
	// and localhost each pick one family and refuse the other.
	l, err := net.Listen("tcp", addr)
	if err != nil {
		return err
	}
	// A URL escapes the % ahead of an IPv6 address's zone.
	at := url.URL{Scheme: "http", Host: l.Addr().String()}
	fmt.Fprintf(stdout, "serving %s on %s\n", name, &at)
	return http.Serve(l, http.FileServer(http.Dir(dir)))
}
