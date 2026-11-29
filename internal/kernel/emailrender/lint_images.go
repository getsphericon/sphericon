package emailrender

import (
	"strings"

	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"
)

// imagesOnly warns about a message whose visible content has images and no text of its own once
// the preheader and the footer are left out (ADR 0130, ADR 0188): it reads as nothing when images
// are off. The image's alt text is not text of the message. The finding names the first image.
func (l *linter) imagesOnly(root *html.Node, seen view) {
	var image *html.Node
	text := false
	var visit func(*html.Node)
	visit = func(n *html.Node) {
		for c := n.FirstChild; c != nil && !text; c = c.NextSibling {
			switch {
			case c.Type == html.TextNode:
				text = n.Type == html.ElementNode && strings.IndexFunc(c.Data, isNotFiller) >= 0
			case seen.skipped(c) || l.hiddenFromReader(c, seen.shown) || l.footer(c):
			case c.DataAtom == atom.Img:
				if image == nil {
					image = c
				}
			default:
				visit(c)
			}
		}
	}
	visit(root)
	if image != nil && !text {
		l.add(Finding{
			Code: CodeImagesOnly, Message: "this message is only images, with no text of its own, so it reads as nothing when images are off",
			Element: describe(image),
		})
	}
}

// footer reports whether n is the message's footer, which is no content of its own: a <footer>
// element, or the element that holds the Brand kit's footer text and nothing else, as the starter
// Templates print it under the message (a paragraph of that text). Nothing else in a rendered
// message marks its footer: the unsubscribe footer of a marketing send is added after the lint.
func (l *linter) footer(n *html.Node) bool {
	if n.DataAtom == atom.Footer {
		return true
	}
	return l.brand != nil && l.brand.FooterText != "" && textOf(n) == l.brand.FooterText && !holdsImage(n)
}

func holdsImage(n *html.Node) bool {
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		if c.Type == html.ElementNode && (c.DataAtom == atom.Img || holdsImage(c)) {
			return true
		}
	}
	return false
}
