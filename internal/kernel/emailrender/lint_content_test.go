package emailrender_test

import (
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/kernel/emailrender"
	"github.com/getsphericon/sphericon/libs/email-editor/emailblocks"
)

// A link or an image on plain http loads insecurely (ADR 0130, ADR 0188).
func TestLintWarnsOnALinkOrImageNotOnHTTPS(t *testing.T) {
	for name, tc := range map[string]struct{ body, element string }{
		"an image": {
			`<p>Hello</p><img src="http://cdn.acme.co/a.png" alt="">`, `<img src="http://cdn.acme.co/a.png">`,
		},
		"a link": {
			`<p><a href="http://acme.co/shop">Shop</a></p>`, `<a href="http://acme.co/shop">`,
		},
		"a scheme in upper case": {
			`<p><a href="HTTP://acme.co/shop">Shop</a></p>`, `<a href="HTTP://acme.co/shop">`,
		},
	} {
		t.Run(name, func(t *testing.T) {
			report := emailrender.Lint(emailrender.Message{Subject: "Hi", Body: tc.body})

			require.NoError(t, report.Error)
			assert.Equal(t, []string{tc.element}, elements(report, emailrender.CodeInsecureURL))
		})
	}
}

func TestLintLeavesAnAddressWithNoWebSchemeAlone(t *testing.T) {
	for name, body := range map[string]string{
		"https":                   `<p><a href="https://acme.co">Go</a></p>`,
		"a mail address":          `<p><a href="mailto:hello@acme.co">Mail</a></p>`,
		"a telephone number":      `<p><a href="tel:+15550100">Call</a></p>`,
		"a merge tag as the URL":  `<p><a href="{{ url }}">Go</a></p>`,
		"a merge tag as the host": `<p><a href="http://{{ host }}/x">Go</a></p>`,
		"a scheme-relative image": `<p>Hello</p><img src="//cdn.acme.co/a.png" alt="">`,
		"a relative link":         `<p><a href="/x">Go</a></p>`,
	} {
		t.Run(name, func(t *testing.T) {
			report := emailrender.Lint(emailrender.Message{Subject: "Hi", Body: body})

			require.NoError(t, report.Error)
			assert.Empty(t, elements(report, emailrender.CodeInsecureURL))
		})
	}
}

// A link through a URL shortener hides where it goes (ADR 0130, ADR 0188).
func TestLintWarnsOnALinkThroughAURLShortener(t *testing.T) {
	for _, host := range []string{
		"bit.ly", "t.co", "tinyurl.com", "goo.gl", "ow.ly", "is.gd", "buff.ly", "rebrand.ly", "cutt.ly",
		"shorturl.at", "tiny.cc", "rb.gy", "Bit.Ly",
	} {
		t.Run(host, func(t *testing.T) {
			link := (&url.URL{Scheme: "https", Host: host, Path: "/x"}).String()

			report := emailrender.Lint(emailrender.Message{Subject: "Hi", Body: fmt.Sprintf(`<p><a href="%s">Go</a></p>`, link)})

			require.NoError(t, report.Error)
			assert.Equal(t, []string{fmt.Sprintf(`<a href="%s">`, link)}, elements(report, emailrender.CodeURLShortener))
		})
	}
}

func TestLintLeavesALinkNotThroughAShortenerAlone(t *testing.T) {
	for name, body := range map[string]string{
		"a shortener's name inside a host": `<p><a href="https://bitly.example.org/x">Go</a></p>`,
		"a host that only ends like one":   `<p><a href="https://react.co/x">Go</a></p>`,
		"a shortener in the path":          `<p><a href="https://acme.co/bit.ly">Go</a></p>`,
		"an image on a shortener's host":   `<p>Hello</p><img src="https://bit.ly/a.png" alt="">`,
		"a merge tag as the URL":           `<p><a href="{{ short_url }}">Go</a></p>`,
	} {
		t.Run(name, func(t *testing.T) {
			report := emailrender.Lint(emailrender.Message{Subject: "Hi", Body: body})

			require.NoError(t, report.Error)
			assert.Empty(t, elements(report, emailrender.CodeURLShortener))
		})
	}
}

func TestLintWarnsOnAShortenerOnHTTPForBoth(t *testing.T) {
	report := emailrender.Lint(emailrender.Message{Subject: "Hi", Body: `<p><a href="http://bit.ly/x">Go</a></p>`})

	require.NoError(t, report.Error)
	assert.Equal(t, []string{`<a href="http://bit.ly/x">`}, elements(report, emailrender.CodeInsecureURL))
	assert.Equal(t, []string{`<a href="http://bit.ly/x">`}, elements(report, emailrender.CodeURLShortener))
}

// A message of images with no text of its own reads as nothing when images are off (ADR 0130,
// ADR 0188); the image's alt text is not text of the message.
func TestLintWarnsOnAMessageOfOneLinkedImage(t *testing.T) {
	report := emailrender.Lint(emailrender.Message{Subject: "Hi", Body: `<a href="https://acme.co/sale"><img src="https://cdn.acme.co/sale.png" alt="Sale: 50% off"></a>`})

	require.NoError(t, report.Error)
	assert.Equal(t, []string{`<img src="https://cdn.acme.co/sale.png">`}, elements(report, emailrender.CodeImagesOnly))
}

func TestLintTakesAMessageOfSeveralImagesForOneImagesOnlyFinding(t *testing.T) {
	report := emailrender.Lint(emailrender.Message{Subject: "Hi", Body: `<table><tr><td><img src="https://cdn.acme.co/1.png" alt=""></td><td><img src="https://cdn.acme.co/2.png" alt=""></td></tr></table>`})

	require.NoError(t, report.Error)
	assert.Equal(t, []string{`<img src="https://cdn.acme.co/1.png">`}, elements(report, emailrender.CodeImagesOnly))
}

func TestLintLeavesTheTextOfThePreheaderAndTheFooterOutOfAnImagesOnlyMessage(t *testing.T) {
	const image = `<img src="https://cdn.acme.co/sale.png" alt="Sale">`
	for name, tc := range map[string]struct {
		body  string
		brand *emailrender.Brand
	}{
		"the preheader": {paddedPreheader("Sale ends today") + image, nil},
		"a footer element": {
			image + `<footer><p>Acme Inc, 1 Main St</p><img src="https://cdn.acme.co/x.png" alt="X"></footer>`, nil,
		},
		"the paragraphs of the footer's tags": {
			image + `<hr><p style="font-size:12px">No more? <a href="{{ unsubscribe_url }}">Unsubscribe</a>.</p><p>{{ postal_address }}</p>`, nil,
		},
		"the footer's tags in a cell": {
			`<table><tr><td>` + image + `</td></tr><tr><td><p>{{ postal_address }}</p></td></tr></table>`, nil,
		},
		"a footer's tag in a condition": {
			image + `{% if first_name %}<p>Sent to {{ first_name }}</p>{% endif %}<p><a href="{{ unsubscribe_url }}">Leave</a></p>`, nil,
		},
	} {
		t.Run(name, func(t *testing.T) {
			report := emailrender.Lint(emailrender.Message{Subject: "Hi", Body: tc.body, Brand: tc.brand})

			require.NoError(t, report.Error)
			assert.Equal(t, []string{`<img src="https://cdn.acme.co/sale.png">`}, elements(report, emailrender.CodeImagesOnly))
		})
	}
}

func TestLintTakesAMessageWithTextOfItsOwnForMoreThanImages(t *testing.T) {
	const image = `<img src="https://cdn.acme.co/sale.png" alt="Sale">`
	for name, tc := range map[string]struct {
		body  string
		brand *emailrender.Brand
	}{
		"an image and a paragraph":         {image + `<p>Half off everything this week.</p>`, nil},
		"text beside the image":            {`<td>` + image + ` Half off</td>`, nil},
		"a paragraph with no tag":          {image + `<p>Acme Inc, 1 Main St</p>`, nil},
		"text beside the footer's tags":    {image + `<p>Half off</p><p>{{ postal_address }}</p>`, nil},
		"an image in a paragraph of a tag": {`<p><img src="https://cdn.acme.co/x.png" alt="X"> {{ postal_address }} Half off</p>`, nil},
		"no image at all":                  {`<p>Hello</p>`, nil},
		"only a hidden open pixel":         {`<img src="https://t.acme.co/o.gif" alt="" style="display:none">`, nil},
		"an empty message":                 {``, nil},
	} {
		t.Run(name, func(t *testing.T) {
			report := emailrender.Lint(emailrender.Message{Subject: "Hi", Body: tc.body, Brand: tc.brand})

			require.NoError(t, report.Error)
			assert.Empty(t, elements(report, emailrender.CodeImagesOnly))
		})
	}
}

// The lint renders with no recipient data, so text that is only a merge tag renders empty: an image
// beside it is all the lint can read.
func TestLintTakesAMergeTagAloneForNoText(t *testing.T) {
	report := emailrender.Lint(emailrender.Message{Subject: "Hi", Body: `<img src="https://cdn.acme.co/sale.png" alt="Sale"><p>{{ message }}</p>`})

	require.NoError(t, report.Error)
	assert.Equal(t, []string{`<img src="https://cdn.acme.co/sale.png">`}, elements(report, emailrender.CodeImagesOnly))
}

// ADR 0188: a check that fires on what the editor itself renders is wrong. The golden document
// links to example.com on purpose, which only the reserved-host check is about.
func TestLintFindsNoImagesOnlyOrInsecureOrShortenedLinkInTheRenderOfTheGoldenDocument(t *testing.T) {
	report := emailrender.Lint(emailrender.Message{Subject: "Hi", Body: goldenBody(t)})

	require.NoError(t, report.Error)
	assert.Empty(t, elements(report, emailrender.CodeImagesOnly))
	assert.Empty(t, elements(report, emailrender.CodeInsecureURL))
	assert.Empty(t, elements(report, emailrender.CodeURLShortener))
}

// imageAndFooterDoc is a document of an image and a footer of the two tags, as the Brand kit's
// footer is copied into a message (ADR 0255).
const imageAndFooterDoc = `[
	{"type":"image","props":{"url":"https://cdn.acme.co/sale.png","name":"Sale","previewWidth":120}},
	{"type":"paragraph","content":[{"type":"text","text":"No more? ","styles":{}},
		{"type":"link","href":"{{ unsubscribe_url }}","content":[{"type":"text","text":"Unsubscribe","styles":{}}]}]},
	{"type":"paragraph","content":[{"type":"variable","props":{"name":"postal_address"}}]}]`

func TestLintLeavesTheFootersTagsOutOfARenderedImagesOnlyMessage(t *testing.T) {
	body, err := emailrender.Build(emailrender.Written{Style: testStyle, Doc: []byte(imageAndFooterDoc)})
	require.NoError(t, err)

	report := emailrender.Lint(emailrender.Message{Subject: "Hi", Body: body})

	require.NoError(t, report.Error)
	assert.Equal(t, []string{`<img src="https://cdn.acme.co/sale.png">`}, elements(report, emailrender.CodeImagesOnly))
}

// testStyle is a message's style, as a Brand kit gives it.
var testStyle = emailblocks.Style{
	BackgroundColor: "#ffffff", TextColor: "#111827", AccentColor: "#2563eb", ButtonTextColor: "#ffffff",
	HeadingFont: "Arial, sans-serif", BodyFont: "Arial, sans-serif", ButtonRadius: 4,
}

// goldenBody is the body a save stores of the golden document of the Email blocks, which holds
// every block and style, with a preview text.
func goldenBody(t *testing.T) string {
	t.Helper()
	doc, err := os.ReadFile(filepath.Join("..", "..", "..", "libs", "email-editor", "emailblocksrender", "testdata", "golden.json"))
	require.NoError(t, err)
	body, err := emailrender.Build(emailrender.Written{PreviewText: "Our spring sale starts today", Style: testStyle, Doc: doc})
	require.NoError(t, err)
	return body
}

// The preview text is the body's preheader as the lint reads it: hidden, first, and no hidden text
// of the message.
func TestThePreviewTextIsTheBodysPreheader(t *testing.T) {
	body := goldenBody(t)
	report := emailrender.Lint(emailrender.Message{Subject: "Spring", Body: body})
	require.NoError(t, report.Error)
	codes := lo.Map(report.Warnings, func(f emailrender.Finding, _ int) emailrender.Code { return f.Code })
	assert.NotContains(t, codes, emailrender.CodeHiddenText)
	text := emailrender.FinalHTMLToText(body)
	assert.NotContains(t, text, "Our spring sale starts today", "the preheader is left out of the text part")
	assert.Contains(t, text, "Welcome to Acme")
}
