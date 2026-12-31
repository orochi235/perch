package node

import (
	"fmt"
	"net/url"
	"regexp"
	"strconv"
	"strings"
)

// CheckHTTPURL refuses a URL the app could not request. A scheme left off
// localhost:4747 reads as the scheme "localhost", so having one is not enough, and
// url.Parse takes any digits for a port.
func CheckHTTPURL(path, raw string) error {
	return checkHTTPURL(path, raw, raw)
}

// checkHTTPURL is CheckHTTPURL for the URL that raw, as the author wrote it, is.
func checkHTTPURL(path, raw, full string) error {
	u, ok := httpURL(full)
	if !ok {
		return notHTTPURL(path, raw)
	}
	return checkPort(path, raw, u.Port(), 1)
}

// CheckHTTPURLHoles is CheckHTTPURL for a URL that may have {{ }} holes. What a
// hole gives is known only once the app polls, unless it writes out a literal, so
// it refuses only what the text around the holes already rules out: a start no
// http:// or https:// has, no host, text no host can hold, or a port already too
// large.
func CheckHTTPURLHoles(path, raw string) error {
	var b strings.Builder
	for _, p := range templateParts(raw) {
		if strings.ContainsFunc(p.text, func(r rune) bool { return r < ' ' || r == 0x7f }) {
			return notHTTPURL(path, raw)
		}
		if p.hole {
			b.WriteString(holeMark)
		} else {
			b.WriteString(p.text)
		}
	}
	target := b.String()
	before, after, found := strings.Cut(target, holeMark)
	if !found {
		return checkHTTPURL(path, raw, target)
	}
	if start := strings.ToLower(before); !strings.HasPrefix(start, "http://") && !strings.HasPrefix(start, "https://") {
		if !strings.HasPrefix("http://", start) && !strings.HasPrefix("https://", start) {
			return notHTTPURL(path, raw)
		}
		// The hole can supply the host too, unless a :// after it leaves it only
		// the scheme to finish.
		if strings.Contains(start, ":") || !strings.HasPrefix(after, "://") {
			return nil
		}
		target = "http" + after
	}
	_, rest, _ := strings.Cut(target, "://")
	authority, tail := rest, ""
	if i := strings.IndexAny(rest, "/?#"); i >= 0 {
		authority, tail = rest[:i], rest[i:]
	}
	at := strings.LastIndex(authority, "@") + 1
	user, host := authority[:at], authority[at:]
	// A digit fits anywhere in a user, a path, a query or a fragment.
	if _, ok := httpURL("http://" + fillURLHoles(user) + "h" + fillURLHoles(tail)); !ok {
		return notHTTPURL(path, raw)
	}
	port, ok := portAfterHost(host)
	if !ok {
		return notHTTPURL(path, raw)
	}
	// A hole in the port can end it and start the path, so only the digits ahead
	// of the first are sure to be the port's, and what follows need only fit a
	// path.
	digits, after, holed := strings.Cut(port, holeMark)
	if strings.Trim(digits, "0123456789") != "" {
		return notHTTPURL(path, raw)
	}
	if _, ok := httpURL("http://h/" + fillURLHoles(after)); !ok {
		return notHTTPURL(path, raw)
	}
	lo := 1
	if holed {
		lo = 0
	}
	return checkPort(path, raw, digits, lo)
}

// holeMark stands for a hole in a URL checked for control characters, which can
// hold no other.
const holeMark = "\x00"

// bracketHoles is what the brackets of an IPv6 host may hold around at least one
// hole: an address, then a zone after a %25. The first hole can supply the %25,
// or the rest of one, so anything a zone takes may follow it.
var bracketHoles = regexp.MustCompile(`^[0-9A-Fa-f:.]*(%25|(%2?)?\x00)([^\x01-\x20\x7f/?#@%\\\]^{|}\x60]|%[0-9A-Fa-f]?\x00|%[0-9A-Fa-f]{2})*$`)

// portAfterHost is the port of a marked host, "" for none, and whether the text
// ahead of it can be in a host. A port that starts with a hole may be the path. The two are read apart, because no one stand-in
// for a hole fits a name, a bracketed address and what may follow a bracket.
func portAfterHost(host string) (port string, ok bool) {
	if !strings.HasPrefix(host, "[") {
		name, port, _ := strings.Cut(host, ":")
		_, ok := httpURL("http://" + fillURLHoles(name))
		return port, ok
	}
	inside, after, closed := strings.Cut(host[1:], "]")
	if !closed {
		return "", false
	}
	if strings.Contains(inside, holeMark) {
		ok = bracketHoles.MatchString(inside)
	} else {
		_, ok = httpURL("http://[" + inside + "]")
	}
	// A hole here can supply the :port, the start of the path, or nothing, so what
	// it leaves unsure is what one that starts a port does.
	if after == "" || strings.HasPrefix(after, holeMark) {
		return after, ok
	}
	port, isPort := strings.CutPrefix(after, ":")
	return port, ok && isPort
}

// fillURLHoles is a marked s with a digit for each hole. A hole right after a %
// gives an escape's two hex digits first, and 25 is the one escape a host and a
// path both take.
func fillURLHoles(s string) string {
	return strings.NewReplacer("%"+holeMark, "%251", holeMark, "1").Replace(s)
}

func notHTTPURL(path, raw string) error {
	return fmt.Errorf("%s: %q is not an http:// or https:// URL with a host", path, raw)
}

func httpURL(raw string) (u *url.URL, ok bool) {
	u, err := url.Parse(raw)
	return u, err == nil && (u.Scheme == "http" || u.Scheme == "https") && u.Hostname() != ""
}

// checkPort refuses a port outside lo to 65535. "" is the scheme's own.
func checkPort(path, raw, port string, lo int) error {
	if port == "" {
		return nil
	}
	if n, err := strconv.Atoi(port); err != nil || n < lo || n > 65535 {
		return fmt.Errorf("%s: %q asks for port %s, and a port is 1 to 65535", path, raw, port)
	}
	return nil
}
