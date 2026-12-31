// Command site builds perch's documentation site out of docs/. It needs macOS
// and swiftc: a page's menu preview is the Swift perch emits, compiled and run.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"

	"github.com/orochi235/perch/v2/internal/site"
	"github.com/orochi235/perch/v2/internal/stop"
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

	// Held only while there is something to clean up, so Ctrl-C ends the server.
	signals := stop.Catch(nil)
	built, err := site.Build(signals.Ctx, *root, *out)
	signals.Release()
	var stopped stop.Stopped
	left, live := err.(*site.Leftover)
	switch {
	case live:
		fmt.Fprintln(stderr, "site:", left)
	case errors.As(err, &stopped):
		if errors.As(err, &left) {
			fmt.Fprintln(stderr, "site:", left)
		}
		return stopped.Status()
	case err != nil:
		fmt.Fprintln(stderr, "site:", err)
		return 1
	}
	fmt.Fprintln(stdout, "built", *out)

	if errors.As(context.Cause(signals.Ctx), &stopped) {
		return stopped.Status() // too late to stop the build, but not the server
	}
	if *serve == "" {
		return 0
	}
	if err := serveDir(built, *out, *serve, stdout); err != nil {
		fmt.Fprintln(stderr, "site:", err)
		return 1
	}
	return 0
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
