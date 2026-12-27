package telegramrender

import (
	"regexp"
	"strings"

	"github.com/samber/lo"
	"golang.org/x/net/html"

	"github.com/getsphericon/sphericon/libs/liquid"
	"github.com/getsphericon/sphericon/libs/liquid/liquidhtml"
	messagelinks "github.com/getsphericon/sphericon/libs/message-links"
)

// Links are the URLs a Telegram client opens from text as written, its merge tags unrendered, in
// order: the href of every anchor Sanitize keeps, and every http(s) URL written bare in the text,
// which Telegram makes a link itself (found as messagelinks.Links finds them). A URL in the text of
// a link Sanitize keeps, in code or pre, or in an element Sanitize drops is none, and so is an href
// whose scheme is written and is not http or https. A text with `{% %}` tags is read loosely, since
// a branch may leave any element out: every anchor's href and every URL of every branch. An href
// stays as written, so a merge tag in its host survives, which a render without recipient data
// would empty. written is the markup a merge tag writes, which decides per recipient what it links
// to.
func Links(text string) (links, written []string) {
	template := liquidhtml.Parse(text)
	var loose []string
	template.Walk(func(t liquidhtml.Token) {
		switch t.Kind {
		case liquidhtml.StartTag:
			for _, a := range t.Attrs {
				if t.Name == "a" && (a.Name == "href" || a.Name == "xlink:href") {
					if openable(a.Value) {
						loose = append(loose, a.Value)
					}
				}
			}
		case liquidhtml.Text:
			loose = append(loose, branchLinks(t.Text)...)
		case liquidhtml.Written:
			written = append(written, t.Text)
		case liquidhtml.EndTag, liquidhtml.Style:
			// A style sheet is no text of a message, and its markup is read as the rest.
		}
	})
	if template.Branched {
		return loose, written
	}
	nodes, err := parseBody(template.Marked)
	if err != nil {
		// Markup the renderer cannot parse is sent as text, so every URL in it is a link.
		return append(loose, messagelinks.Links(text)...), written
	}
	return keptLinks(template, nodes), written
}

// branchLinks are the bare URLs of a text: as written, and as each branch has them on its own.
func branchLinks(text string) []string {
	var apart strings.Builder
	for _, piece := range liquid.Split(text) {
		if piece.Kind == liquid.Tag {
			apart.WriteString(" ")
			continue
		}
		apart.WriteString(piece.Source)
	}
	return lo.Uniq(append(messagelinks.Links(text), messagelinks.Links(apart.String())...))
}

// keptLinks are the links of a text without branches, by the renderer's own rules.
func keptLinks(template liquidhtml.Template, nodes []*html.Node) []string {
	var out []string
	var walk func(n *html.Node, inert bool)
	walk = func(n *html.Node, inert bool) {
		switch n.Type {
		case html.TextNode:
			if !inert {
				out = append(out, messagelinks.Links(template.Restore(n.Data))...)
			}
			return
		case html.ElementNode:
			if dropped[n.Data] {
				return
			}
			kept := false
			if href, ok := hrefOf(n); ok && n.Data == "a" && !inert {
				href = template.Restore(href)
				if openable(href) {
					out = append(out, href)
				}
				_, kept = webURL(href)
				// Whether an href with a merge tag is kept depends on the recipient.
				kept = kept && liquid.FirstTag(href) == len(href)
			}
			inert = inert || kept || n.Data == "code" || n.Data == "pre"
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

// openable reports whether Telegram may open an href as written once rendered: its scheme, written
// before any merge tag, is http or https, or a merge tag comes first and may write one.
func openable(written string) bool {
	href := strings.TrimSpace(written)
	// Where the first merge tag opens, or the href's end when it has none.
	tag := liquid.FirstTag(href)
	s := strings.ToLower(writtenScheme.FindString(href[:tag]))
	return s == "http:" || s == "https:" || (s == "" && tag < len(href))
}
