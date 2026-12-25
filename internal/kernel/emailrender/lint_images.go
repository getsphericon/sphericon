package emailrender

import (
	"slices"
	"strings"

	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"
)

// footerMark stands for the two footer tags in the render the images-only check reads, so a
// paragraph that holds one can be told from the rest: a tag renders empty in the lint's own render
// (no recipient data), and the footer's link text alone would read as the message's text. Private-use
// characters, which no author types.
const footerMark = "\ue000footer\ue000"

// imagesOnly warns about a message whose visible content has images and no text of its own once
// the preheader and the footer are left out (ADR 0130, ADR 0188): it reads as nothing when images
// are off. The image's alt text is not text of the message. The finding names the first image.
func (l *linter) imagesOnly(root *html.Node, seen view) {
	if marked, ok := l.markedRoot(); ok {
		root = marked
		seen = view{pre: l.preheader(root), shown: shownClasses(root)}
	}
	var image *html.Node
	text := false
	var visit func(*html.Node)
	visit = func(n *html.Node) {
		for c := n.FirstChild; c != nil && !text; c = c.NextSibling {
			switch {
			case c.Type == html.TextNode:
				text = n.Type == html.ElementNode && strings.IndexFunc(c.Data, isNotFiller) >= 0
			case seen.skipped(c) || l.hiddenFromReader(c, seen.shown) || footer(c):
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

// markedRoot is the message rendered again with footerMark in place of {{ unsubscribe_url }} and
// either address tag, parsed; false when the body names no footer tag (or renders no better, which
// the first render ruled out). The tags are told by the body's source, as the send tells them.
func (l *linter) markedRoot() (*html.Node, bool) {
	if !UsedFooterTags(l.msg.Body).Any() {
		return nil, false
	}
	rendered, err := RenderEmail("", l.msg.Body, map[string]any{UnsubscribeURLTag: footerMark, PostalAddressTag: footerMark, PostalAddressLineTag: footerMark})
	if err != nil {
		return nil, false
	}
	root, err := html.Parse(strings.NewReader(rendered.HTML))
	if err != nil {
		return nil, false
	}
	return root, true
}

// footer reports whether n is part of the message's footer, which is no content of its own: a
// <footer> element, or a paragraph that holds one of the footer's tags (ADR 0255) and no image, as
// the Brand kit's footer is copied into a message.
func footer(n *html.Node) bool {
	if n.DataAtom == atom.Footer {
		return true
	}
	return n.DataAtom == atom.P && holdsMark(n) && !holdsImage(n)
}

// holdsMark reports whether the footer mark is in the text or an attribute of n or below it.
func holdsMark(n *html.Node) bool {
	marked := func(m *html.Node) bool {
		return m.Type == html.TextNode && strings.Contains(m.Data, footerMark) ||
			slices.ContainsFunc(m.Attr, func(a html.Attribute) bool { return strings.Contains(a.Val, footerMark) })
	}
	if marked(n) {
		return true
	}
	for m := range n.Descendants() {
		if marked(m) {
			return true
		}
	}
	return false
}

func holdsImage(n *html.Node) bool {
	for m := range n.Descendants() {
		if m.Type == html.ElementNode && m.DataAtom == atom.Img {
			return true
		}
	}
	return false
}
