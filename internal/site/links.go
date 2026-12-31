package site

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"strings"

	"golang.org/x/net/html"
)

// checkLinks reads the built site back and follows every link that stays on it,
// to the heading it names as well as the file. A page moved in the nav, or a
// heading renamed, otherwise leaves a link that only a reader finds.
func checkLinks(out string) error {
	type page struct {
		name  string
		links []string
	}
	var pages []page
	ids := map[string]map[string]bool{} // by the name of the page holding them
	site := tree{}
	err := filepath.WalkDir(out, func(file string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(out, file)
		if err != nil {
			return err
		}
		name := filepath.ToSlash(rel)
		site[name] = entry.IsDir()
		if entry.IsDir() || path.Ext(name) != ".html" {
			return nil
		}
		body, err := os.ReadFile(file)
		if err != nil {
			return err
		}
		p := page{name: name}
		p.links, ids[name] = readPage(body)
		pages = append(pages, p)
		return nil
	})
	if err != nil {
		return err
	}

	var broken []string
	for _, p := range pages {
		for _, link := range p.links {
			u, ok := relativeLink(link)
			if !ok {
				continue // it leaves the site
			}
			target, err := site.serves(p.name, u.Path)
			// A browser takes #top to the top of any page.
			if held, isPage := ids[target]; err == nil && isPage && u.Fragment != "" && u.Fragment != "top" && !held[u.Fragment] {
				err = errors.New("no such heading")
			}
			if err != nil {
				broken = append(broken, fmt.Sprintf("%s → %s (%v)", p.name, link, err))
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

// tree is what a built site holds, by its slash-separated path from the site's
// root, and whether each is a directory. It has the names as they are written,
// which a server minds even where the volume built on ignores case.
type tree map[string]bool

// serves is the file a server answers with for the path of a link on the page
// named from.
func (t tree) serves(from, link string) (string, error) {
	if link == "" {
		return from, nil
	}
	if strings.HasPrefix(link, "/") {
		// The site is published under /perch/ and served locally at the root,
		// so no such link works in both.
		return "", errors.New("write it relative to the page")
	}
	name := path.Join(path.Dir(from), link)
	if name == ".." || strings.HasPrefix(name, "../") {
		return "", errors.New("outside the site")
	}
	isDir, ok := t[name]
	if isDir {
		name = path.Join(name, "index.html")
		isDir, ok = t[name]
		ok = ok && !isDir
	} else if strings.HasSuffix(link, "/") {
		ok = false // a file is not a directory to look in
	}
	if !ok {
		return "", errors.New("no such file")
	}
	return name, nil
}
