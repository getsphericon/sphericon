package emailrender

import (
	"strings"

	"github.com/tdewolff/parse/v2"
	"github.com/tdewolff/parse/v2/css"
)

// parseStyle parses an inline style into property -> value (lower-case property), with
// tdewolff/parse's CSS parser, which keeps a value that holds a ";", a comma or parentheses
// (a url(), a quoted string, a function) whole. A malformed declaration is skipped and the
// parse goes on with the next one; a stray ")", "]" or "}" loses only its own declaration. A property declared twice keeps the declaration that
// applies: the later one, unless only the earlier one is !important. The value is returned
// without its "!important".
func parseStyle(style string) map[string]string {
	out := map[string]string{}
	important := map[string]bool{}
	p := css.NewParser(parse.NewInputString(style), true)
	for {
		gt, _, data := p.Next()
		if gt == css.ErrorGrammar && !p.HasParseError() {
			break // the end of the style; the parser reports it as an error grammar
		}
		if gt != css.DeclarationGrammar {
			continue
		}
		prop := strings.ToLower(string(data))
		values, isImportant := withoutImportant(p.Values())
		if important[prop] && !isImportant {
			continue
		}
		out[prop], important[prop] = valueOf(values), isImportant
	}
	return out
}

// valueOf is a declaration's value as written, its tokens joined, without surrounding spaces.
func valueOf(values []css.Token) string {
	var value strings.Builder
	for _, t := range values {
		value.Write(t.Data)
	}
	return strings.TrimSpace(value.String())
}

// withoutImportant drops the "!important" a declaration's value ends in (the parser has already
// dropped the whitespace around the "!") and reports whether it was there.
func withoutImportant(values []css.Token) ([]css.Token, bool) {
	n := len(values)
	marked := n >= 2 && values[n-2].TokenType == css.DelimToken && string(values[n-2].Data) == "!" &&
		values[n-1].TokenType == css.IdentToken && strings.EqualFold(string(values[n-1].Data), "important")
	if !marked {
		return values, false
	}
	return values[:n-2], true
}
