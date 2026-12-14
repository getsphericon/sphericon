package emailrender_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/kernel/emailrender"
	"github.com/getsphericon/sphericon/internal/vocabulary/emailblocks"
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
			report := emailrender.Lint(emailrender.Message{Subject: "Hi", Body: `<p><a href="https://` + host + `/x">Go</a></p>`})

			require.NoError(t, report.Error)
			assert.Equal(t, []string{`<a href="https://` + host + `/x">`}, elements(report, emailrender.CodeURLShortener))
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
		"the Brand kit's footer": {
			image + `<hr><p style="font-size:12px">Acme   Inc, 1 Main St</p>`, &emailrender.Brand{FooterText: "Acme Inc, 1 Main St"},
		},
		"the Brand kit's footer in a cell": {
			`<table><tr><td>` + image + `</td></tr><tr><td><p>Acme Inc</p></td></tr></table>`, &emailrender.Brand{FooterText: "Acme Inc"},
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
		"an image and a paragraph":       {image + `<p>Half off everything this week.</p>`, nil},
		"text beside the image":          {`<td>` + image + ` Half off</td>`, nil},
		"footer text with no Brand kit":  {image + `<p>Acme Inc, 1 Main St</p>`, nil},
		"text that is not the footer":    {image + `<p>Acme Inc, 1 Main St</p>`, &emailrender.Brand{FooterText: "Initech"}},
		"text beside the Brand's footer": {image + `<p>Half off</p><p>Acme Inc</p>`, &emailrender.Brand{FooterText: "Acme Inc"}},
		"no image at all":                {`<p>Hello</p>`, nil},
		"only a hidden open pixel":       {`<img src="https://t.acme.co/o.gif" alt="" style="display:none">`, nil},
		"an empty message":               {``, nil},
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

// imageAndFooterDoc is a document of an image and the Brand kit's footer under a divider, as the
// starter Templates write it.
const imageAndFooterDoc = `[
	{"type":"image","props":{"url":"https://cdn.acme.co/sale.png","name":"Sale","previewWidth":120}},
	{"type":"divider"},
	{"type":"paragraph","content":[{"type":"text","text":"Acme Inc, 1 Main St","styles":{}}]}]`

func TestLintLeavesTheBrandKitsFooterOutOfARenderedImagesOnlyMessage(t *testing.T) {
	body, err := emailrender.Build(emailrender.Written{Style: testStyle, Doc: []byte(imageAndFooterDoc)})
	require.NoError(t, err)

	withKit := emailrender.Lint(emailrender.Message{Subject: "Hi", Body: body, Brand: &emailrender.Brand{FooterText: "Acme Inc, 1 Main St"}})
	withoutKit := emailrender.Lint(emailrender.Message{Subject: "Hi", Body: body})

	require.NoError(t, withKit.Error)
	assert.Equal(t, []string{`<img src="https://cdn.acme.co/sale.png">`}, elements(withKit, emailrender.CodeImagesOnly))
	assert.Empty(t, elements(withoutKit, emailrender.CodeImagesOnly), "with no Brand kit the footer is text of the message")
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
	doc, err := os.ReadFile(filepath.Join("..", "..", "vocabulary", "emailblocks", "testdata", "golden.json"))
	require.NoError(t, err)
	body, err := emailrender.Build(emailrender.Written{PreviewText: "Our spring sale starts today", Style: testStyle, Doc: doc})
	require.NoError(t, err)
	return body
}
