package node

import (
	"fmt"
	"net/url"
	"strconv"
	"strings"
	"unicode"

	"golang.org/x/net/idna"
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
	if _, ok := strictHost(rawHost(raw), u); !ok {
		return nil, fmt.Errorf("%s: %q names the host %q, which no URL can", path, raw, u.Hostname())
	}
	return u, nil
}

// StrictHTTPURL is a URL CheckHTTPURL takes, in the form RFC 3986 allows: what
// it does not allow is percent-encoded, and a name outside ASCII is its punycode.
// URL(string:) does that itself from macOS 14 on, and before then gives nil. A
// URL already in that form comes back as it is.
func StrictHTTPURL(raw string) string {
	u, err := url.Parse(raw)
	if err != nil {
		return raw
	}
	start, end := authority(raw)
	user, host, found := cutLast(raw[start:end], "@")
	if found {
		user = percentEncode(user, urlUserMarks) + "@"
	} else {
		user, host = "", user
	}
	host, _ = strictHost(host, u)
	rest, fragment, found := strings.Cut(raw[end:], "#")
	rest = percentEncode(rest, urlRestMarks)
	if found {
		rest += "#" + percentEncode(fragment, urlRestMarks)
	}
	return raw[:start] + user + host + rest
}

// The marks a URL may hold as they are beside letters, digits and -._~: in a
// user and password, and after the host.
const (
	urlUserMarks = "!$&'()*+,;=:"
	urlRestMarks = urlUserMarks + "@/?"
)

// percentEncode encodes each byte of s but letters, digits, -._~, marks and an
// escape already there.
func percentEncode(s, marks string) string {
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		c := s[i]
		switch {
		case 'a' <= c && c <= 'z', 'A' <= c && c <= 'Z', '0' <= c && c <= '9',
			strings.IndexByte("-._~", c) >= 0, strings.IndexByte(marks, c) >= 0,
			c == '%' && i+2 < len(s) && isHex(s[i+1]) && isHex(s[i+2]):
			b.WriteByte(c)
		default:
			fmt.Fprintf(&b, "%%%02X", c)
		}
	}
	return b.String()
}

func isHex(c byte) bool {
	return '0' <= c && c <= '9' || 'a' <= c && c <= 'f' || 'A' <= c && c <= 'F'
}

// authority is where an http URL's user, host and port start and end in it.
func authority(raw string) (start, end int) {
	start = strings.Index(raw, "://") + len("://")
	if i := strings.IndexAny(raw[start:], "/?#"); i >= 0 {
		return start, start + i
	}
	return start, len(raw)
}

// rawHost is the host and port as raw writes them.
func rawHost(raw string) string {
	start, end := authority(raw)
	before, after, found := cutLast(raw[start:end], "@")
	if !found {
		return before
	}
	return after
}

func cutLast(s, sep string) (before, after string, found bool) {
	if i := strings.LastIndex(s, sep); i >= 0 {
		return s[:i], s[i+len(sep):], true
	}
	return s, "", false
}

// strictHost is the host and port of u, which writes them as raw, in the form a
// URL may hold, or false for a host with none.
func strictHost(raw string, u *url.URL) (string, bool) {
	if strings.HasPrefix(raw, "[") {
		// An address. Only its zone can hold anything to encode.
		address, zone, found := strings.Cut(raw, "%25")
		if !found {
			return raw, true
		}
		zone, port, _ := cutLast(zone, "]")
		return address + "%25" + percentEncode(zone, "") + "]" + port, true
	}
	name, port := raw, ""
	if i := strings.LastIndexByte(raw, ':'); i >= 0 {
		name, port = raw[:i], raw[i:]
	}
	if strings.IndexFunc(name, func(r rune) bool { return r > unicode.MaxASCII }) >= 0 {
		var err error
		if name, err = hostNames.ToASCII(u.Hostname()); err != nil || name == "" {
			return "", false
		}
	}
	// net/url takes these, and no URL can hold them, encoded or not.
	if strings.ContainsAny(name, "<>\"[]") {
		return "", false
	}
	return name + port, true
}

// hostNames maps a name as a browser does. It leaves alone what a local network
// may use and DNS would not, such as an underscore.
var hostNames = idna.New(idna.MapForLookup(), idna.Transitional(false), idna.StrictDomainName(false))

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
