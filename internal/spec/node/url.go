package node

import (
	"fmt"
	"net/url"
	"strconv"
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

// CheckHTTPURLHoles is CheckHTTPURL for a URL with {{ }} holes past its scheme.
// A port a hole has a part in is refused only when what is written of it is
// already too large, whatever the hole gives.
func CheckHTTPURLHoles(path, raw string) error {
	// A digit can stand for a hole in a host, a port or a path.
	ones, err := httpURL(path, FillHoles(raw, "1"))
	if err != nil {
		return CheckHTTPURL(path, raw)
	}
	twos, err := httpURL(path, FillHoles(raw, "2"))
	if err != nil {
		return CheckHTTPURL(path, raw)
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

func httpURL(path, raw string) (*url.URL, error) {
	u, err := url.Parse(raw)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Hostname() == "" {
		return nil, fmt.Errorf("%s: %q is not an http:// or https:// URL with a host", path, raw)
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
