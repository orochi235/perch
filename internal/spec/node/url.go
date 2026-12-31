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
	return checkHTTPURL(path, raw, raw)
}

// checkHTTPURL is CheckHTTPURL for the URL that raw, as the author wrote it, is.
func checkHTTPURL(path, raw, full string) error {
	u, err := httpURL(path, raw, full)
	if err != nil {
		return err
	}
	return checkPort(path, raw, u.Port(), 1)
}

// CheckHTTPURLHoles is CheckHTTPURL for a URL that may have {{ }} holes. What a
// hole gives is known only once the app polls, unless it writes out a literal, so
// it refuses only what the text around the holes already rules out: a start no
// http:// or https:// has, no host, text no host can hold, or a port already too
// large. A hole in the authority may give the / that ends it, so text behind one
// is refused only when it is no path either, or when it reads as a port no server
// can have.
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

// holeMark stands for a hole in a URL checked for control characters, which can
// hold no other.
const holeMark = "\x00"

// endedAuthorities is target once for each hole in its authority, with what ends
// an authority written behind that hole.
func endedAuthorities(target string) []string {
	var out []string
	for rest := target; ; {
		_, after, found := strings.Cut(rest, holeMark)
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
		ones, err := httpURL("", "", fillURLHoles(target, "1", address))
		if err != nil {
			continue
		}
		twos, err := httpURL("", "", fillURLHoles(target, "2", address))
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

// fillURLHoles is s with digit for each holeMark, which fits a host, a port or
// a path. A hole right after a % gives an escape's two hex digits first, and 25
// is the one escape a host, a zone and a path all take. One right after a
// bracketed host gives nothing, since only a port or a path may follow. The first
// inside the brackets gives address, unless that is "".
func fillURLHoles(s, digit, address string) string {
	var b strings.Builder
	for {
		before, after, found := strings.Cut(s, holeMark)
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

// httpURL is full parsed, or the error for what raw, as the author wrote it, is.
func httpURL(path, raw, full string) (*url.URL, error) {
	u, err := url.Parse(full)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Hostname() == "" {
		return nil, notHTTPURL(path, raw)
	}
	if _, ok := strictHost(rawHost(full), u); !ok {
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
