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
// host, or a port already too large.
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
	ones, err := httpURL(path, fillURLHoles(target, "1"))
	if err != nil {
		return checkHolesAsText(path, raw, target)
	}
	twos, err := httpURL(path, fillURLHoles(target, "2"))
	if err != nil {
		return checkHolesAsText(path, raw, target)
	}
	// The two ports differ exactly where a hole is.
	port, other := ones.Port(), twos.Port()
	if port == other {
		return checkPort(path, raw, port, 1)
	}
	var written []byte
	for i := range len(port) {
		if port[i] == other[i] {
			written = append(written, port[i])
		}
	}
	return checkPort(path, raw, string(written), 0)
}

// checkHolesAsText checks target with its holes left as text, which a bracketed
// host can hold where no digit fits.
func checkHolesAsText(path, raw, target string) error {
	u, err := httpURL(path, target)
	if err != nil {
		return notHTTPURL(path, raw)
	}
	return checkPort(path, raw, u.Port(), 1)
}

// fillURLHoles is s with digit for each {{ }} hole, which fits a host, a port or
// a path. A hole right after a % gives an escape's two hex digits first, and 25
// is the one escape a host, a zone and a path all take.
func fillURLHoles(s, digit string) string {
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
		b.WriteString(digit)
		s = after
	}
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
