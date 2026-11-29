package contenthosts

import (
	"strings"

	"golang.org/x/net/html"
)

// email is the extraction of an email: its HTML as written, parsed as a mail client parses it
// (scripting off, so a <noscript> holds elements), every `a[href]` a link and every `img[src]` and
// candidate of a `srcset` an image. It reads the message before its merge tags render: a render
// without recipient data would drop a link inside a branch and empty a host a tag writes, which the
// review keeps as written.
func email(body string) []Ref {
	root, err := html.ParseWithOptions(strings.NewReader(body), html.ParseOptionEnableScripting(false))
	if err != nil {
		return nil
	}
	var refs []Ref
	add := func(raw string, use Use) {
		if r, ok := Read(raw, use); ok {
			refs = append(refs, r)
		}
	}
	var walk func(n *html.Node)
	walk = func(n *html.Node) {
		if n.Type == html.ElementNode {
			for _, a := range n.Attr {
				switch {
				case a.Namespace != "":
				case n.Data == "a" && a.Key == "href":
					add(a.Val, Link)
				case n.Data == "img" && a.Key == "src":
					add(a.Val, Image)
				case a.Key == "srcset":
					for _, candidate := range srcset(a.Val) {
						add(candidate, Image)
					}
				}
			}
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			walk(c)
		}
	}
	walk(root)
	return refs
}

// srcset is the URLs of a srcset's image candidates, by the HTML Standard's parsing of a srcset
// attribute (https://html.spec.whatwg.org/multipage/images.html#parsing-a-srcset-attribute): a
// URL is a run of characters up to whitespace, trailing commas end the candidate, and its
// descriptors run to the next comma outside parentheses. A merge tag in a URL belongs to it,
// whitespace and all.
func srcset(value string) []string {
	var urls []string
	i := 0
	for i < len(value) {
		for i < len(value) && (isSpace(value[i]) || value[i] == ',') {
			i++
		}
		start := i
		for i < len(value) && !isSpace(value[i]) {
			i = pastTag(value, i)
		}
		u := value[start:i]
		if trimmed := strings.TrimRight(u, ","); trimmed != u {
			u = trimmed
		} else {
			depth := 0
		descriptors:
			for i < len(value) {
				switch value[i] {
				case '(':
					depth++
				case ')':
					depth = max(0, depth-1)
				case ',':
					if depth == 0 {
						i++
						break descriptors
					}
				}
				i++
			}
		}
		if u != "" {
			urls = append(urls, u)
		}
	}
	return urls
}

// pastTag is the index after the character at i of s, or after the whole merge tag that opens at i.
func pastTag(s string, i int) int {
	for _, tag := range [][2]string{{"{{", "}}"}, {"{%", "%}"}} {
		if strings.HasPrefix(s[i:], tag[0]) {
			if end := strings.Index(s[i+2:], tag[1]); end >= 0 {
				return i + 2 + end + 2
			}
		}
	}
	return i + 1
}

// isSpace is ASCII whitespace as the HTML Standard defines it.
func isSpace(c byte) bool {
	return c == ' ' || c == '\t' || c == '\n' || c == '\f' || c == '\r'
}
