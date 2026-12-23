// Package messagelinks finds and rewrites HTTP(S) links in plain text containing Liquid.
package messagelinks

import (
	"regexp"
	"strings"

	"github.com/getsphericon/sphericon/libs/liquid"
)

var scheme = regexp.MustCompile(`https?://`)

// linkEnd scans past Liquid tags, including spaces in them. A lone '{' ends the URL.
// The whitespace set matches links.ts because the two regexp engines disagree on \s.
func linkEnd(text string, start int) int {
	at := start
	for at < len(text) {
		if text[at] == '{' {
			if end := liquid.End(text, at); end != -1 {
				at = end
				continue
			}
		}
		if strings.IndexByte("\t\n\f\r {", text[at]) != -1 {
			break
		}
		at++
	}
	return at
}

// spans returns the [start, end) byte offsets of links in reading order, excluding punctuation.
func spans(text string) [][2]int {
	var out [][2]int
	for from := 0; from < len(text); {
		m := scheme.FindStringIndex(text[from:])
		if m == nil {
			break
		}
		start := from + m[0]
		afterScheme := from + m[1]
		from = linkEnd(text, afterScheme)
		end := start + trim(text[start:from])
		if end > afterScheme {
			out = append(out, [2]int{start, end})
		}
	}
	return out
}

// trailing is the punctuation that ends a sentence rather than a link: a phone leaves it out too.
const trailing = `.,;:!?'"`

// trim is the length of candidate once the punctuation that follows the link is cut: trailing
// sentence marks, and a `)` with no `(` to close inside the link.
func trim(candidate string) int {
	end := len(candidate)
	// No `(` is ever cut, so both counts stay those of the part kept.
	opening, closing := strings.Count(candidate, "("), strings.Count(candidate, ")")
	for end > 0 {
		c := candidate[end-1]
		switch {
		case strings.IndexByte(trailing, c) >= 0:
			end--
		case c == ')' && opening < closing:
			end--
			closing--
		default:
			return end
		}
	}
	return end
}

// Links returns the links in text in reading order.
func Links(text string) []string {
	found := spans(text)
	out := make([]string, 0, len(found))
	for _, s := range found {
		out = append(out, text[s[0]:s[1]])
	}
	return out
}

// Rewrite replaces links in order, leaving all other text intact. It stops at the first error.
func Rewrite(text string, replace func(url string) (string, error)) (string, error) {
	var b strings.Builder
	at := 0
	for _, s := range spans(text) {
		url, err := replace(text[s[0]:s[1]])
		if err != nil {
			return "", err
		}
		b.WriteString(text[at:s[0]])
		b.WriteString(url)
		at = s[1]
	}
	b.WriteString(text[at:])
	return b.String(), nil
}
