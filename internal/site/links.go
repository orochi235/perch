package site

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"golang.org/x/net/html"
)

// checkLinks reads the built site back and follows every link that stays on it,
// to the heading it names as well as the file. A page moved in the nav, or a
// heading renamed, otherwise leaves a link that only a reader finds.
func checkLinks(out string) error {
	type page struct {
		path  string
		links []string
	}
	var pages []page
	ids := map[string]map[string]bool{} // by the path of the page holding them
	err := filepath.Walk(out, func(path string, info os.FileInfo, err error) error {
		if err != nil || info.IsDir() || filepath.Ext(path) != ".html" {
			return err
		}
		body, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		p := page{path: path}
		p.links, ids[path] = readPage(body)
		pages = append(pages, p)
		return nil
	})
	if err != nil {
		return err
	}

	var broken []string
	for _, p := range pages {
		for _, link := range p.links {
			target, frag, ok := resolve(p.path, link)
			if !ok {
				continue
			}
			_, err := os.Stat(target)
			// A browser takes #top to the top of any page.
			if held, isPage := ids[target]; err != nil || isPage && frag != "" && frag != "top" && !held[frag] {
				rel, _ := filepath.Rel(out, p.path)
				broken = append(broken, fmt.Sprintf("%s → %s", rel, link))
			}
		}
	}
	if len(broken) > 0 {
		return fmt.Errorf("the built site has links to nothing:\n  %s", strings.Join(broken, "\n  "))
	}
	return nil
}

// readPage is every URL a page's elements name, and every id they have.
func readPage(body []byte) (links []string, ids map[string]bool) {
	ids = map[string]bool{}
	// Reading from memory, the only error is the end of the page.
	for z := html.NewTokenizer(bytes.NewReader(body)); ; {
		switch z.Next() {
		case html.ErrorToken:
			return links, ids
		case html.StartTagToken, html.SelfClosingTagToken:
		default:
			continue
		}
		_, more := z.TagName()
		for more {
			var key, val []byte
			key, val, more = z.TagAttr()
			switch string(key) {
			case "href", "src":
				links = append(links, strings.TrimSpace(string(val)))
			case "srcset":
				links = append(links, srcsetURLs(string(val))...)
			case "id":
				ids[string(val)] = true
			}
		}
	}
}

// srcsetURLs is each image a srcset offers, less its size. A comma ends one
// only after a space or at the end of its URL, since a URL can hold commas.
func srcsetURLs(srcset string) []string {
	var urls []string
	for {
		srcset = strings.TrimLeft(srcset, ", \t\r\n\f")
		if srcset == "" {
			return urls
		}
		end := strings.IndexAny(srcset, " \t\r\n\f")
		if end < 0 {
			end = len(srcset)
		}
		url := srcset[:end]
		srcset = srcset[end:]
		trimmed := strings.TrimRight(url, ",")
		urls = append(urls, trimmed)
		if trimmed == url {
			_, srcset, _ = strings.Cut(srcset, ",")
		}
	}
}

// resolve turns one link into the file it wants and the id in it, or reports
// that it leaves the site.
func resolve(from, link string) (target, frag string, ok bool) {
	u, ok := relativeLink(link)
	if !ok {
		return "", "", false
	}
	if u.Path == "" {
		return from, u.Fragment, true
	}
	target = filepath.Join(filepath.Dir(from), filepath.FromSlash(u.Path))
	if strings.HasSuffix(u.Path, "/") || filepath.Ext(u.Path) == "" {
		target = filepath.Join(target, "index.html")
	}
	return target, u.Fragment, true
}
