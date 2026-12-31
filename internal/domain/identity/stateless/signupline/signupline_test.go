package signupline_test

import (
	"errors"
	"slices"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/domain/identity/stateless/signupline"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
)

func TestALineOfTextAndHTTPSLinksIsTaken(t *testing.T) {
	lines := map[string]string{
		"text alone":             "We keep your address and the answers you give here.",
		"one link":               "I agree to the [Terms of service](https://example.com/terms/2026-12-27)",
		"several links":          "I consent to the [processing of my data](https://example.com/consent) and its [transfer abroad](https://example.com/transfer)",
		"an address in brackets": "[Terms](<https://example.com/terms>)",
		"an escaped character":   `Terms \*2026\*`,
		"a scheme in capitals":   "[Terms](HTTPS://example.com/terms)",
		"beyond ASCII":           "I accept the [café terms ☃](https://bücher.example/é)",
	}
	for name, line := range lines {
		t.Run(name, func(t *testing.T) {
			got, err := signupline.Check(line)

			require.NoError(t, err)
			assert.Equal(t, line, got)
		})
	}
}

func TestTheSpacesAroundALineAreNotPartOfIt(t *testing.T) {
	got, err := signupline.Check("  I agree to the terms \n")

	require.NoError(t, err)
	assert.Equal(t, "I agree to the terms", got)
}

func TestAnythingButTextAndHTTPSLinksOnOneLineIsRefusedWithItsReason(t *testing.T) {
	cases := map[string]struct {
		line    string
		refusal error
	}{
		"nothing":                  {"", signupline.ErrBlank},
		"spaces":                   {"  \t ", signupline.ErrBlank},
		"an entity of a space":     {"&nbsp;", signupline.ErrBlank},
		"a zero-width space":       {"\u200b", signupline.ErrBlank},
		"a line break":             {"I agree\nto the terms", signupline.ErrLineBreak},
		"a carriage return":        {"I agree\rto the terms", signupline.ErrLineBreak},
		"a line separator":         {"I agree\u2028to the terms", signupline.ErrLineBreak},
		"emphasis":                 {"I agree to the *terms*", signupline.ErrMarkup},
		"strong emphasis":          {"I agree to the **terms**", signupline.ErrMarkup},
		"code":                     {"I agree to the `terms`", signupline.ErrMarkup},
		"a heading":                {"# Terms", signupline.ErrMarkup},
		"a list":                   {"- I agree", signupline.ErrMarkup},
		"a numbered list":          {"1. I agree", signupline.ErrMarkup},
		"a quotation":              {"> I agree", signupline.ErrMarkup},
		"an image":                 {"![Terms](https://example.com/terms.png)", signupline.ErrMarkup},
		"HTML":                     {"I agree to the <b>terms</b>", signupline.ErrMarkup},
		"an HTML block":            {"<div>I agree</div>", signupline.ErrMarkup},
		"an address with no words": {"<https://example.com/terms>", signupline.ErrMarkup},
		"a link with no words":     {"I agree [](https://example.com/terms)", signupline.ErrMarkup},
		"a link that shows space":  {"I agree [&nbsp;](https://example.com/terms)", signupline.ErrMarkup},
		"emphasis in a link":       {"[*Terms*](https://example.com/terms)", signupline.ErrMarkup},
		"a title of a link":        {`[Terms](https://example.com/terms "Read them")`, signupline.ErrMarkup},
		"a definition of a link":   {"[terms]: https://example.com/terms", signupline.ErrMarkup},
		"http":                     {"[Terms](http://example.com/terms)", signupline.ErrLink},
		"mailto":                   {"[Write to us](mailto:legal@example.com)", signupline.ErrLink},
		"javascript":               {"[Terms](javascript:alert(1))", signupline.ErrLink},
		"a relative link":          {"[Terms](/terms)", signupline.ErrLink},
		"a link with no scheme":    {"[Terms](//example.com/terms)", signupline.ErrLink},
		"a link with no host":      {"[Terms](https:///terms)", signupline.ErrLink},
		"a link with a port alone": {"[Terms](https://:443/terms)", signupline.ErrLink},
		"an entity for a host":     {"[Terms](https://&sol;)", signupline.ErrLink},
		"an empty link":            {"[Terms]()", signupline.ErrLink},
		"a second link not https":  {"[Terms](https://example.com/terms), [privacy](http://example.com/privacy)", signupline.ErrLink},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			_, err := signupline.Check(c.line)

			require.ErrorIs(t, err, c.refusal)
		})
	}
}

// The addresses count: a line is at most as long as the contract says, in characters.
func TestALineLongerThanTheContractAllowsIsRefused(t *testing.T) {
	// "Términé" is 7 characters and 9 bytes.
	prefix, suffix := "[Términé](https://example.com/", ")"
	address := func(characters int) string {
		return prefix + strings.Repeat("a", characters-utf8.RuneCountInString(prefix+suffix)) + suffix
	}

	_, longest := signupline.Check(address(1000))
	_, over := signupline.Check(address(1001))

	require.NoError(t, longest)
	require.ErrorIs(t, over, validation.ErrTooLong)
}

// FuzzCheck reads any line a Staff member writes: it is taken as it was typed but for the spaces
// around it, or refused for one of the rule's reasons, and never both.
func FuzzCheck(f *testing.F) {
	for _, seed := range []string{
		"I agree to the [Terms](https://example.com/terms)", "[Terms](http://example.com)", "**now**", " \n ", "&nbsp;",
		"[Terms](<https://example.com/a b>)", "![a](https://example.com)", "- item", "[a]: https://example.com", "\xff\x00",
	} {
		f.Add(seed)
	}
	refusals := []error{signupline.ErrBlank, signupline.ErrLineBreak, signupline.ErrMarkup, signupline.ErrLink, validation.ErrTooLong}
	f.Fuzz(func(t *testing.T, raw string) {
		line, err := signupline.Check(raw)

		taken := err == nil && line == strings.TrimSpace(raw)
		refused := line == "" && slices.ContainsFunc(refusals, func(reason error) bool { return errors.Is(err, reason) })
		assert.NotEqual(t, taken, refused, "%q: line %q, error %v", raw, line, err)
	})
}
