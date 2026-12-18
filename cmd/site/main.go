// Command site builds perch's documentation site out of docs/. It needs macOS
// and swiftc: a page's menu preview is the Swift perch emits, compiled and run.
package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"

	"github.com/orochi235/perch/v2/internal/site"
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

// run is main without the process: it returns the exit status.
func run(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("site", flag.ContinueOnError)
	fs.SetOutput(stderr)
	root := fs.String("C", ".", "repo directory to build from")
	out := fs.String("o", "_site", "directory to build into")
	serve := fs.String("serve", "", "address to serve the built site on, e.g. [::]:8080")
	if err := fs.Parse(args); errors.Is(err, flag.ErrHelp) {
		return 0
	} else if err != nil {
		return 2
	}
	// The flag package stops at the first positional argument, so an -o after
	// one would go unread and the build replace the default directory.
	if fs.NArg() > 0 {
		fmt.Fprintln(stderr, "unexpected argument:", fs.Arg(0))
		fs.Usage()
		return 2
	}

	if err := site.Build(*root, *out); err != nil {
		fmt.Fprintln(stderr, "site:", err)
		return 1
	}
	fmt.Fprintln(stdout, "built", *out)

	if *serve == "" {
		return 0
	}
	fmt.Fprintf(stdout, "serving %s on http://%s\n", *out, *serve)
	// Both loopbacks answer only when the address is unset or [::]; 127.0.0.1
	// and localhost each pick one family and refuse the other.
	if err := http.ListenAndServe(*serve, http.FileServer(http.Dir(*out))); err != nil {
		fmt.Fprintln(stderr, "site:", err)
		return 1
	}
	return 0
}
