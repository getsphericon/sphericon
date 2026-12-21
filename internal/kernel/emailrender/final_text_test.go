package emailrender_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"pgregory.net/rapid"

	"github.com/getsphericon/sphericon/internal/kernel/emailrender"
)

// hidingStyles are the inline styles that take an element out of the reader's view.
var hidingStyles = []string{
	"display:none",
	"display: none !important",
	"visibility:hidden",
	"mso-hide:all",
	"opacity:0",
	"max-height:0;overflow:hidden",
	"color:red;MAX-HEIGHT : 0px;overflow:hidden",
	"DISPLAY:NONE",
	"color red;display:none",
	"bogus;max-height:0;overflow:hidden",
	"display:none !important;display:block",
	"color:red);display:none",
	"color:red];max-height:0;overflow:hidden",
	"color:red};display:none",
}

func TestFinalHTMLToTextDropsHiddenElements(t *testing.T) {
	for _, style := range hidingStyles {
		t.Run(style, func(t *testing.T) {
			text := emailrender.FinalHTMLToText(`<div style="` + style + `">SECRET</div><p>Shown</p>`)

			assert.NotContains(t, text, "SECRET")
			assert.Contains(t, text, "Shown")
		})
	}
}

// A ";" inside a url() or a quoted value is part of that value, not the end of a declaration:
// what follows it declares nothing.
func TestFinalHTMLToTextKeepsAnElementWhoseValueHoldsAHidingDeclaration(t *testing.T) {
	for _, style := range []string{
		`background:url("x;display:none;")`,
		`background:url(x;display:none;)`,
		`font-family:"a;display:none;"`,
		`font-family:'a;max-height:0;overflow:hidden;'`,
	} {
		t.Run(style, func(t *testing.T) {
			markup := `<div style='` + strings.ReplaceAll(style, "'", "&#39;") + `'>Shown</div>`

			text := emailrender.FinalHTMLToText(markup)

			assert.Contains(t, text, "Shown")
		})
	}
}

func TestFinalHTMLToTextNeverReadsAHidingStyleQuotedInsideAValue(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		style := rapid.SampledFrom(hidingStyles).Draw(t, "style")
		wrapper := rapid.SampledFrom([]string{`font-family:"%s;"`, `font-family:'%s;'`, `background:url("%s;")`}).Draw(t, "wrapper")
		markup := `<div style='` + strings.ReplaceAll(fmt.Sprintf(wrapper, style), "'", "&#39;") + `'>Shown</div>`

		text := emailrender.FinalHTMLToText(markup)

		assert.Contains(t, text, "Shown")
	})
}

// The declaration that applies is the last one of a property, unless an earlier one is
// !important (that case is in hidingStyles).
func TestFinalHTMLToTextKeepsAnElementWhoseLastDeclarationShowsIt(t *testing.T) {
	for _, style := range []string{"display:none;display:block", "display:none;display:block !important"} {
		t.Run(style, func(t *testing.T) {
			text := emailrender.FinalHTMLToText(`<div style="` + style + `">Shown</div>`)

			assert.Contains(t, text, "Shown")
		})
	}
}

func TestFinalHTMLToTextKeepsVisibleStyledElements(t *testing.T) {
	text := emailrender.FinalHTMLToText(`<p style="font-size:16px;opacity:0.5;max-height:40px">Visible</p>`)

	assert.Contains(t, text, "Visible")
}

// A layout table sets font-size:0 to close the gaps between its columns, and the text inside
// sets its own size: it is the body of the mail, not hidden. A zero max-height that clips
// nothing hides nothing either.
func TestFinalHTMLToTextKeepsTextInsideAZeroSizeWrapper(t *testing.T) {
	for _, style := range []string{"font-size:0", "font-size: 0px", "max-height:0"} {
		t.Run(style, func(t *testing.T) {
			text := emailrender.FinalHTMLToText(`<div style="` + style + `"><p style="font-size:16px">Body</p></div>`)

			assert.Contains(t, text, "Body")
		})
	}
}

func TestFinalHTMLToTextDropsStyleAndHeadContent(t *testing.T) {
	text := emailrender.FinalHTMLToText(`<html><head><title>HEADTITLE</title><style>p{color:red}</style></head>` +
		`<body><style>a{color:blue}</style><p>Shown</p></body></html>`)

	assert.NotContains(t, text, "HEADTITLE")
	assert.NotContains(t, text, "color:")
	assert.Contains(t, text, "Shown")
}

func TestFinalHTMLToTextRendersALinkAsItsTextAndURL(t *testing.T) {
	text := emailrender.FinalHTMLToText(`<a href="https://example.com/x">Click</a>`)

	assert.Contains(t, text, "Click")
	assert.Contains(t, text, "https://example.com/x")
}

// A rendered body carries no whitespace between its blocks, and a hand-written body need not
// either: a text part reads the same words whether the markup is indented or compact, and a link's
// URL never runs into what follows it.
func TestTextPartSeparatesBlocksWithoutWhitespaceInTheMarkup(t *testing.T) {
	compact := `<table><tr><td><a href="https://a.example">Get started</a></td></tr></table>` +
		`<table><tr><td><a href="https://b.example">Read more</a></td></tr></table>` +
		`<table><tr><td>Left</td><td>Right</td></tr></table><div>Above</div><div>Below</div><hr><p>tail</p>`
	indented := `<table>
  <tr><td><a href="https://a.example">Get started</a></td></tr>
</table>
<table>
  <tr><td><a href="https://b.example">Read more</a></td></tr>
</table>
<table>
  <tr>
    <td>Left</td>
    <td>Right</td>
  </tr>
</table>
<div>Above</div>
<div>Below</div>
<hr>
<p>tail</p>`

	for _, tc := range []struct {
		name   string
		derive func(string) string
		links  []string
	}{
		{"HTMLToText", emailrender.HTMLToText, []string{"https://a.example", "https://b.example"}},
		{"FinalHTMLToText", emailrender.FinalHTMLToText, []string{"<https://a.example>", "<https://b.example>"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := strings.Fields(tc.derive(compact))

			assert.Equal(t, strings.Fields(tc.derive(indented)), got)
			for _, word := range append(tc.links, "Left", "Right", "Above", "Below", "tail") {
				assert.Contains(t, got, word)
			}
		})
	}
}

func TestFinalHTMLToTextNeverShowsHiddenText(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		style := rapid.SampledFrom(hidingStyles).Draw(t, "style")
		hidden := rapid.StringMatching(`[A-Z]{12}`).Draw(t, "hidden")
		shown := rapid.StringMatching(`[a-z]{12}`).Draw(t, "shown")
		tag := rapid.SampledFrom([]string{"div", "span", "p"}).Draw(t, "tag")
		inner := rapid.SampledFrom([]string{"", "<b>", "<a href=\"https://example.com\">"}).Draw(t, "wrap")

		markup := "<" + tag + ` style="` + style + `">` + inner + hidden + "</" + tag + "><p>" + shown + "</p>"
		text := emailrender.FinalHTMLToText(markup)

		assert.NotContains(t, text, hidden)
		assert.Contains(t, text, shown)
	})
}

const hiddenMarker = "HIDDENMARKER"

func FuzzFinalHTMLToText(f *testing.F) {
	f.Add(`<p>Hi</p><div style="display:none">x</div><a href="https://example.com">a</a>`)
	f.Add(`<style>p{}</style><img src="x" style="opacity:0">`)
	f.Add(`<div style=";;::"`)
	f.Add(`<div style='background:url("x;display:none;");font-family:"a;b"'>y</div>`)
	f.Add(`<p style="color:red);x]:y};display:none !important">x</p><p style="@media{;a:(;b">z</p>`)
	f.Fuzz(func(t *testing.T, markup string) {
		// Whatever the bytes, the derivation returns (no panic) and never leaves a hidden marker in.
		text := emailrender.FinalHTMLToText(`<div style="display:none">` + hiddenMarker + `</div>` + markup)

		assert.NotContains(t, text, hiddenMarker)
	})
}

// A list keeps its items apart in the text part, each on a line of its own behind a dash, as the
// reader sees it in the HTML.
func TestHTMLToTextMarksTheItemsOfAList(t *testing.T) {
	for name, markup := range map[string]string{
		"a bulleted list": `<p>Bring</p><ul><li>Tea</li><li>Cake</li></ul><p>Thanks</p>`,
		"a numbered list": `<p>Bring</p><ol><li>Tea</li><li>Cake</li></ol><p>Thanks</p>`,
	} {
		t.Run(name, func(t *testing.T) {
			text := emailrender.HTMLToText(markup)
			final := emailrender.FinalHTMLToText(markup)
			trimmed := strings.TrimSpace(text)

			assert.Equal(t, "Bring\r\n\r\n\r\n- Tea\r\n- Cake\r\n\r\n\r\nThanks", trimmed)
			assert.Equal(t, text, final)
		})
	}
}
