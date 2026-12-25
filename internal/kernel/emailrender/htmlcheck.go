package emailrender

import (
	"errors"
	"io"
	"slices"
	"strings"

	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"

	"github.com/getsphericon/sphericon/internal/kernel/i18n"
)

// optionalEnd are the elements whose end tag HTML lets an author leave out.
var optionalEnd = map[string]bool{
	"html": true, "head": true, "body": true, "p": true, "li": true, "dt": true, "dd": true,
	"tr": true, "td": true, "th": true, "thead": true, "tbody": true, "tfoot": true,
	"colgroup": true, "caption": true, "option": true, "optgroup": true,
}

// voidElements never have an end tag.
var voidElements = map[atom.Atom]bool{
	atom.Area: true, atom.Base: true, atom.Br: true, atom.Col: true, atom.Embed: true, atom.Hr: true, atom.Img: true,
	atom.Input: true, atom.Link: true, atom.Meta: true, atom.Source: true, atom.Track: true, atom.Wbr: true,
}

// checkHTML is the parse check of ADR 0040. HTML5 parsing never fails by itself (the
// spec recovers from everything), so "does not parse" is a tokenizer error, a tag
// or comment left open at the end, an end tag that closes nothing, or an element
// that its parent's end tag leaves open.
func checkHTML(src string) error {
	z := html.NewTokenizer(strings.NewReader(src))
	var open []string
	for {
		switch z.Next() {
		case html.ErrorToken:
			err := z.Err()
			if !errors.Is(err, io.EOF) {
				return i18n.Error(i18n.EmailrenderHtmlUnreadable, map[string]any{"Detail": err.Error()})
			}
			if raw := z.Raw(); len(raw) > 0 && raw[0] == '<' {
				return i18n.Error(i18n.EmailrenderHtmlUnterminated, nil)
			}
			if n := len(open); n > 0 {
				return i18n.Error(i18n.EmailrenderHtmlNeverClosed, map[string]any{"Tag": open[n-1]})
			}
			return nil
		case html.StartTagToken:
			name, _ := z.TagName()
			if !voidElements[atom.Lookup(name)] {
				open = append(open, string(name))
			}
		case html.EndTagToken:
			name, _ := z.TagName()
			var err error
			if open, err = closeTag(open, string(name)); err != nil {
				return err
			}
		}
	}
}

// closeTag pops the element name closes. Elements between it and the top of the stack
// are closed implicitly only when HTML allows their end tag to be omitted.
func closeTag(open []string, name string) ([]string, error) {
	for i, o := range slices.Backward(open) {
		if o != name {
			continue
		}
		for _, skipped := range open[i+1:] {
			if !optionalEnd[skipped] {
				return nil, i18n.Error(i18n.EmailrenderHtmlNeverClosedBefore, map[string]any{"Tag": skipped, "Before": name})
			}
		}
		return open[:i], nil
	}
	return nil, i18n.Error(i18n.EmailrenderHtmlClosesNothing, map[string]any{"Tag": name})
}
