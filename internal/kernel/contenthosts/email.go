package contenthosts

import (
	"regexp"
	"strconv"
	"strings"

	"github.com/getsphericon/sphericon/internal/kernel/liquidhtml"
	"github.com/getsphericon/sphericon/libs/liquid"
)

// email is the extraction of an email: every URL its markup links to or loads from, read from the
// HTML as written with its merge tags set aside (liquidhtml). It reads the message before its merge
// tags render: a render without recipient data would drop a link inside a branch and empty a host a
// tag writes, which the review keeps as written. Markup a merge tag writes is listed as written,
// decided per recipient.
func email(body string) []Ref {
	var refs []Ref
	add := func(raw string, use Use) {
		if r, ok := Read(raw, use); ok {
			refs = append(refs, r)
		}
	}
	liquidhtml.Parse(body).Walk(func(t liquidhtml.Token) {
		switch t.Kind {
		case liquidhtml.StartTag:
			element(t, add)
		case liquidhtml.Style:
			for _, u := range cssURLs(t.Text) {
				add(u, Image)
			}
		case liquidhtml.EndTag, liquidhtml.Text:
		case liquidhtml.Written:
			refs = append(refs, Ref{Use: Link, PerRecipient: true, URL: t.Text})
		}
	})
	return refs
}

// loaded are the elements whose href the client loads rather than follows.
var loaded = map[string]bool{"link": true, "image": true, "use": true, "feimage": true}

// refreshURL is the URL of a `meta` refresh.
var refreshURL = regexp.MustCompile(`(?i)^\s*[0-9.]*\s*[;,]\s*(?:url\s*=\s*)?['"]?([^'"]*)`)

// element adds the URLs one element's attributes hold.
func element(t liquidhtml.Token, add func(string, Use)) {
	refresh := false
	for _, a := range t.Attrs {
		refresh = refresh || (a.Name == "http-equiv" && strings.EqualFold(a.Value, "refresh"))
	}
	for _, a := range t.Attrs {
		// A namespaced href (`xlink:href`, VML's `o:href`) is read as the plain one.
		switch a.Name[strings.LastIndex(a.Name, ":")+1:] {
		case "href":
			use := Link
			if loaded[t.Name] {
				use = Image
			}
			add(a.Value, use)
		case "action", "formaction":
			add(a.Value, Link)
		case "src", "background", "poster":
			add(a.Value, Image)
		case "data":
			if t.Name == "object" {
				add(a.Value, Image)
			}
		case "srcset", "imagesrcset":
			for _, candidate := range srcset(a.Value) {
				add(candidate, Image)
			}
		case "style":
			for _, u := range cssURLs(a.Value) {
				add(u, Image)
			}
		case "content":
			if m := refreshURL.FindStringSubmatch(a.Value); refresh && m != nil {
				add(m[1], Link)
			}
		}
	}
}

var (
	cssEscape = regexp.MustCompile(`\\([0-9a-fA-F]{1,6})[ \t\n\f\r]?|\\([^\n\f\r])`)
	// cssURL is the argument of a url().
	cssURL = regexp.MustCompile(`(?i)url\(\s*(?:"([^"]*)"|'([^']*)'|([^)"']*))`)
	// cssWhole are the whole URLs a quoted string holds, as @import and image-set() take one, and
	// those an unquoted url() does, whatever quote stands before it.
	cssWhole = []*regexp.Regexp{
		regexp.MustCompile(`(?i)"((?:https?:)?//[^"]*)"|'((?:https?:)?//[^']*)'`),
		regexp.MustCompile(`(?i)url\(\s*((?:https?:)?//[^\s)"']*)`),
	}
)

// cssURLs are the URLs a style sheet or a style attribute loads from, its escapes read. A comment
// is read as the rest: what looks like one may stand in a string, or be opened by a branch.
func cssURLs(css string) []string {
	// A merge tag in an unquoted url() may hold the `)` or the quote that would end it.
	set := liquidhtml.Parse(css)
	marked := cssEscape.ReplaceAllStringFunc(set.Marked, func(m string) string {
		g := cssEscape.FindStringSubmatch(m)
		if g[1] == "" {
			return g[2]
		}
		r, err := strconv.ParseInt(g[1], 16, 32)
		if err != nil {
			return m
		}
		return string(rune(r))
	})
	var urls []string
	for _, pattern := range append([]*regexp.Regexp{cssURL}, cssWhole...) {
		for _, m := range pattern.FindAllStringSubmatch(marked, -1) {
			urls = append(urls, set.Restore(strings.Join(m[1:], "")))
		}
	}
	return urls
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
	if end := liquid.End(s, i); end != -1 {
		return end
	}
	return i + 1
}

// isSpace is ASCII whitespace as the HTML Standard defines it.
func isSpace(c byte) bool {
	return c == ' ' || c == '\t' || c == '\n' || c == '\f' || c == '\r'
}
