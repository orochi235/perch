package node

import (
	"fmt"
	"net/url"
)

// CheckHTTPURL refuses a URL the app could not request. A scheme left off
// localhost:4747 reads as the scheme "localhost", so having one is not enough.
func CheckHTTPURL(path, raw string) error {
	u, err := url.Parse(raw)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Hostname() == "" {
		return fmt.Errorf("%s: %q is not an http:// or https:// URL with a host", path, raw)
	}
	return nil
}
