// Package signupline holds the rule of a Sign-up item's line (ADR 0407): one line of Markdown, of
// text and https links only. It is a stateless package (ADR 0312). A line that breaks the rule is
// refused, never cleaned: what is saved is what a person sees and what a Consent record proves.
package signupline

import (
	"bytes"
	"net/url"
	"strings"
	"unicode"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/text"
	"github.com/yuin/goldmark/util"

	"github.com/getsphericon/sphericon/internal/kernel/bounds/signupitemversionbounds"
	"github.com/getsphericon/sphericon/internal/kernel/fieldname"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
)

// The refusals of a line, on its field.
var (
	// ErrBlank is a line that shows nothing.
	ErrBlank = validation.RefuseField(fieldname.Line, "signupline: blank", i18n.ErrorsSignupItemLineBlank)
	// ErrLineBreak is a line broken in two.
	ErrLineBreak = validation.RefuseField(fieldname.Line, "signupline: line break", i18n.ErrorsSignupItemLineBreak)
	// ErrMarkup is any Markdown but text and links with words of their own.
	ErrMarkup = validation.RefuseField(fieldname.Line, "signupline: not text and links alone", i18n.ErrorsSignupItemLineMarkup)
	// ErrLink is a link to anything but a full https address.
	ErrLink = validation.RefuseField(fieldname.Line, "signupline: not an https link", i18n.ErrorsSignupItemLineLink)
)

// lineBreaks are the characters that end a line: the ASCII ones and Unicode's own.
const lineBreaks = "\n\v\f\r\u0085\u2028\u2029"

// Check is the line as it is stored, raw without the spaces around it, or why it is refused.
func Check(raw string) (string, error) {
	line := strings.TrimSpace(raw)
	if line == "" {
		return "", ErrBlank
	}
	if strings.ContainsAny(line, lineBreaks) {
		return "", ErrLineBreak
	}
	if err := validation.MaxLength(fieldname.Line, line, signupitemversionbounds.SignupItemLineMaxLength); err != nil {
		return "", err
	}
	source := []byte(line)
	document := goldmark.DefaultParser().Parse(text.NewReader(source))
	paragraph, ok := document.FirstChild().(*ast.Paragraph)
	if !ok || document.ChildCount() != 1 {
		return "", ErrMarkup
	}
	visible := false
	for node := paragraph.FirstChild(); node != nil; node = node.NextSibling() {
		if err := checkInline(node, source); err != nil {
			return "", err
		}
		visible = visible || showsWords(node, source)
	}
	if !visible {
		return "", ErrBlank
	}
	return line, nil
}

// checkInline takes a text, and a link to an https address that shows words and nothing else.
func checkInline(node ast.Node, source []byte) error {
	switch n := node.(type) {
	case *ast.Text:
		return nil
	case *ast.Link:
		for child := n.FirstChild(); child != nil; child = child.NextSibling() {
			if _, ok := child.(*ast.Text); !ok {
				return ErrMarkup
			}
		}
		// Nobody sees a title without pointing at the link, nor a link without words.
		if len(n.Title) > 0 || !showsWords(n, source) {
			return ErrMarkup
		}
		address, err := url.Parse(string(resolved(n.Destination)))
		if err != nil || address.Scheme != "https" || address.Hostname() == "" {
			return ErrLink
		}
		return nil
	default:
		return ErrMarkup
	}
}

// showsWords reports whether a text, or a link over its texts, shows anything but spaces.
func showsWords(node ast.Node, source []byte) bool {
	if n, ok := node.(*ast.Text); ok {
		return bytes.ContainsFunc(resolved(n.Segment.Value(source)), func(r rune) bool {
			return r != ' ' && unicode.IsPrint(r)
		})
	}
	for child := node.FirstChild(); child != nil; child = child.NextSibling() {
		if showsWords(child, source) {
			return true
		}
	}
	return false
}

// resolved is a piece of Markdown with its entities (`&nbsp;`) as the characters a browser shows.
func resolved(markdown []byte) []byte {
	return util.ResolveNumericReferences(util.ResolveEntityNames(markdown))
}
