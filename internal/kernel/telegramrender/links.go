package telegramrender

import (
	"regexp"
	"strings"

	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"

	// easement:disable-next-line dependency -- leaves with #2663 (ADR 0253)
	"github.com/getsphericon/sphericon/internal/kernel/smsrender"
)

// Links are the URLs a Telegram client opens from text as written, its merge tags unrendered, in
// order: the href of every anchor Sanitize keeps, and every http(s) URL written bare in the text,
// which Telegram makes a link itself (found as smsrender.Links finds them). A URL in a link's own
// text, in code or pre, or in an element Sanitize drops is none, and so is an href whose scheme is
// written and is not http or https. An href stays as written, so a merge tag in its host survives,
// which a render without recipient data would empty.
func Links(text string) []string {
	nodes, err := html.ParseFragment(strings.NewReader(text), &html.Node{Type: html.ElementNode, Data: "body", DataAtom: atom.Body})
	if err != nil {
		return nil
	}
	var out []string
	var walk func(n *html.Node, inert bool)
	walk = func(n *html.Node, inert bool) {
		switch n.Type {
		case html.TextNode:
			if !inert {
				out = append(out, smsrender.Links(n.Data)...)
			}
			return
		case html.ElementNode:
			if dropped[n.Data] {
				return
			}
			if n.Data == "a" && !inert {
				if href, ok := webHref(n); ok {
					out = append(out, href)
				}
			}
			inert = inert || n.Data == "a" || n.Data == "code" || n.Data == "pre"
		case html.ErrorNode, html.DocumentNode, html.CommentNode, html.DoctypeNode, html.RawNode:
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			walk(c, inert)
		}
	}
	for _, n := range nodes {
		walk(n, false)
	}
	return out
}

// writtenScheme is a URL's scheme and its colon (RFC 3986).
var writtenScheme = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9+.-]*:`)

// webHref is the href of an anchor as written when Telegram may open it once rendered: its scheme,
// written before any merge tag, is http or https, or a merge tag comes first and may write one.
func webHref(n *html.Node) (string, bool) {
	for _, a := range n.Attr {
		if a.Key != "href" || a.Namespace != "" {
			continue
		}
		href := strings.TrimSpace(a.Val)
		tag := len(href)
		for _, open := range []string{"{{", "{%"} {
			if i := strings.Index(href, open); i >= 0 {
				tag = min(tag, i)
			}
		}
		s := strings.ToLower(writtenScheme.FindString(href[:tag]))
		return a.Val, s == "http:" || s == "https:" || (s == "" && tag < len(href))
	}
	return "", false
}
