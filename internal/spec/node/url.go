package node

import (
	"fmt"
	"net/url"
	"strconv"
	"strings"
)

// CheckHTTPURL refuses a URL the app could not request. A scheme left off
// localhost:4747 reads as the scheme "localhost", so having one is not enough, and
// url.Parse takes any digits for a port.
func CheckHTTPURL(path, raw string) error {
	u, err := httpURL(path, raw)
	if err != nil {
		return err
	}
	return checkPort(path, raw, u.Port(), 1)
}

// CheckHTTPURLHoles is CheckHTTPURL for a URL that may have {{ }} holes. What a
// hole gives is known only once the app polls, so it refuses only what the text
// around the holes already rules out: a start no http:// or https:// has, no
// host, or a port already too large. A hole in the authority may give the / that
// ends it, so text behind one is refused only when it is no path either, or when
// it reads as a port no server can have.
func CheckHTTPURLHoles(path, raw string) error {
	before, after, found := cutHole(raw)
	if !found {
		return CheckHTTPURL(path, raw)
	}
	target := raw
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
	port, lo, ok := filledPort(target)
	if ok {
		return checkPort(path, raw, port, lo)
	}
	refusal := notHTTPURL(path, raw)
	for _, ended := range endedAuthorities(target) {
		port, lo, ok := filledPort(ended)
		if !ok {
			continue
		}
		err := checkPort(path, raw, port, lo)
		if err == nil {
			return nil
		}
		refusal = err
	}
	return refusal
}

// endedAuthorities is target once for each hole in its authority, with what ends
// an authority written behind that hole.
func endedAuthorities(target string) []string {
	var out []string
	for rest := target; ; {
		_, after, found := cutHole(rest)
		if !found {
			return out
		}
		through := target[:len(target)-len(after)]
		_, authority, _ := strings.Cut(fillURLHoles(through, "1", ""), "://")
		if strings.ContainsAny(authority, "/?#") {
			return out
		}
		end := "/"
		if inBrackets(authority) {
			end = "]/"
		}
		out = append(out, through+end+after)
		rest = after
	}
}

// filledPort is the port of target, an http URL, once its holes are filled, and
// the least it can be: just the digits written around a hole in it, to which the
// hole may add. It is false for ok when no filling makes a URL with a host.
func filledPort(target string) (port string, lo int, ok bool) {
	// The rest of an IPv6 address depends on what is written of it: its last
	// digits, all of it, or the end behind a colon. A zone takes any text after.
	for _, address := range []string{"", "::1%25z", ":1%25z"} {
		ones, err := httpURL("", fillURLHoles(target, "1", address))
		if err != nil {
			continue
		}
		twos, err := httpURL("", fillURLHoles(target, "2", address))
		if err != nil {
			continue
		}
		// The two ports differ exactly where a hole is.
		port, other := ones.Port(), twos.Port()
		if port == other {
			return port, 1, true
		}
		var written []byte
		for i := range len(port) {
			if port[i] == other[i] {
				written = append(written, port[i])
			}
		}
		return string(written), 0, true
	}
	return "", 0, false
}

// fillURLHoles is s with digit for each {{ }} hole, which fits a host, a port or
// a path. A hole right after a % gives an escape's two hex digits first, and 25
// is the one escape a host, a zone and a path all take. One right after a
// bracketed host gives nothing, since only a port or a path may follow. The first
// inside the brackets gives address, unless that is "".
func fillURLHoles(s, digit, address string) string {
	var b strings.Builder
	for {
		before, after, found := cutHole(s)
		b.WriteString(before)
		if !found {
			return b.String()
		}
		if strings.HasSuffix(before, "%") {
			b.WriteString("25")
		}
		switch {
		case strings.HasSuffix(b.String(), "]"):
		case address != "" && inBrackets(b.String()):
			b.WriteString(address)
			address = ""
		default:
			b.WriteString(digit)
		}
		s = after
	}
}

// inBrackets reports whether s ends inside a [ that nothing has closed.
func inBrackets(s string) bool {
	return strings.LastIndexByte(s, '[') > strings.LastIndexByte(s, ']')
}

func notHTTPURL(path, raw string) error {
	return fmt.Errorf("%s: %q is not an http:// or https:// URL with a host", path, raw)
}

func httpURL(path, raw string) (*url.URL, error) {
	u, err := url.Parse(raw)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Hostname() == "" {
		return nil, notHTTPURL(path, raw)
	}
	return u, nil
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
