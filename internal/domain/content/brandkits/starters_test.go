package brandkits_test

import (
	"encoding/json"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/domain/content/brandkits"
	"github.com/getsphericon/sphericon/internal/kernel/emailrender"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
)

func brandedKit() brandkits.Kit {
	k := brandkits.Defaults()
	k.Saved = true
	k.AccentColor = "#ff5500"
	k.TextColor = "#102030"
	k.BackgroundColor = "#f0f4f8"
	k.HeadingFont = "Georgia, serif"
	k.BodyFont = "Verdana, sans-serif"
	k.LogoURL = "https://cdn.acme.co/logo.png"
	k.WebsiteURL = "https://acme.co/shop"
	k.ButtonTextColor = "#fefefe"
	k.ButtonRadius = 12
	k.Footer = json.RawMessage(`[{"type":"paragraph","content":[{"type":"text","text":"Acme Inc, 1 Main St","styles":{}}]},` +
		`{"type":"paragraph","content":[{"type":"link","href":"{{ unsubscribe_url }}","content":[{"type":"text","text":"Leave","styles":{}}]},` +
		`{"type":"variable","props":{"name":"postal_address"}}]}]`)
	return k
}

// rendered is the starter's subject and the body a save renders of its content.
func rendered(t *testing.T, s brandkits.Starter) (subject, body string) {
	t.Helper()
	body, err := emailrender.Build(emailrender.Written{Subject: &s.Subject, Style: s.Style, Doc: s.Doc})
	require.NoError(t, err)
	return s.Subject, body
}

func TestStartersCarryTheBrandKitInTheirStoredBodies(t *testing.T) {
	starters := brandkits.Starters(brandedKit())
	names := lo.Map(starters, func(s brandkits.Starter, _ int) string { return s.Name })
	require.Equal(t, []string{
		i18n.T(i18n.BrandkitWelcomeName, nil), i18n.T(i18n.BrandkitReceiptName, nil),
		i18n.T(i18n.BrandkitDigestName, nil), i18n.T(i18n.BrandkitButtonName, nil),
	}, names, "a welcome, a receipt, a digest and a one-button message")

	bodies := map[string]string{}
	for _, s := range starters {
		t.Run(s.Name, func(t *testing.T) {
			subject, body := rendered(t, s)
			bodies[s.Name] = body

			report := emailrender.Lint(emailrender.Message{Subject: subject, Body: body, Brand: brandedKit().Brand()})
			require.NoError(t, report.Error)
			codes := lo.Map(report.Warnings, func(w emailrender.Finding, _ int) emailrender.Code { return w.Code })
			assert.NotContains(t, codes, emailrender.CodeMissingUnsubscribeURL, "the starter's footer links the unsubscribe URL")
			assert.NotContains(t, codes, emailrender.CodeMissingPostalAddress, "and prints the Postal address")
			assert.Subset(t, []emailrender.Code{emailrender.CodeLowContrast}, codes,
				"a starter is made of its own Brand kit: only the test kit's orange button can warn")
			for _, brand := range []string{
				"#f0f4f8", "#102030", "Verdana, sans-serif", "https://cdn.acme.co/logo.png", "Acme Inc, 1 Main St",
			} {
				assert.Contains(t, body, brand)
			}
		})
	}

	// The two starters with a button carry the button style; the heading starters the heading font.
	for _, name := range []string{"Welcome", "One button"} {
		assert.Contains(t, bodies[name], "#ff5500", name)
		assert.Contains(t, bodies[name], "#fefefe", name)
		assert.Contains(t, bodies[name], "border-radius:12px", name)
		assert.Contains(t, bodies[name], `href="https://acme.co/shop"`, name+" links its button to the website")
	}
	assert.Contains(t, bodies["Welcome"], "Georgia, serif")
	assert.Contains(t, bodies["Welcome"], "{{ first_name }}")
}

// block and inline are what a test reads of a starter's document.
type block struct {
	Type    string         `json:"type"`
	Props   map[string]any `json:"props"`
	Content []inline       `json:"content"`
}

type inline struct {
	Type  string         `json:"type"`
	Text  string         `json:"text"`
	Props map[string]any `json:"props"`
}

// A starter is written in Email blocks with the kit's style (ADR 0218): its merge tags are variables,
// its logo an image and its footer a paragraph, so the editor opens it like any message.
func TestStartersAreWrittenInEmailBlocksWithTheKitsStyle(t *testing.T) {
	kit := brandedKit()
	welcome := brandkits.Starters(kit)[0]

	assert.Equal(t, kit.Style(), welcome.Style)
	var doc []block
	require.NoError(t, json.Unmarshal(welcome.Doc, &doc))
	types := lo.Map(doc, func(b block, _ int) string { return b.Type })
	assert.Equal(t, []string{"image", "heading", "paragraph", "button", "paragraph", "paragraph"}, types, "the kit's footer follows the body, with no divider")
	assert.Equal(t, "https://cdn.acme.co/logo.png", doc[0].Props["url"])
	variables := lo.FilterMap(doc[1].Content, func(c inline, _ int) (any, bool) { return c.Props["name"], c.Type == "variable" })
	assert.Equal(t, []any{"first_name"}, variables, "the heading greets by a variable, not by Liquid typed as text")
	assert.Equal(t, "https://acme.co/shop", doc[3].Props["url"])
	assert.Equal(t, "Acme Inc, 1 Main St", doc[4].Content[0].Text, "the kit's footer, copied")
	assert.Equal(t, "link", doc[5].Content[0].Type)
	assert.Equal(t, "postal_address", doc[5].Content[1].Props["name"])
}

// A kit with no footer gives the starters the default: the unsubscribe sentence with its link and
// the address, as paragraphs.
func TestStartersOfAKitWithNoFooterCarryTheDefaultFooter(t *testing.T) {
	for _, s := range brandkits.Starters(brandkits.Defaults()) {
		var doc []block
		require.NoError(t, json.Unmarshal(s.Doc, &doc))
		tail := doc[len(doc)-2:]
		assert.Equal(t, []string{"paragraph", "paragraph"}, lo.Map(tail, func(b block, _ int) string { return b.Type }), s.Name)
		assert.Contains(t, string(s.Doc), `"href":"{{ unsubscribe_url }}"`, s.Name)
		assert.Contains(t, string(s.Doc), `"name":"postal_address"`, s.Name)
	}
}

// ADR 0188: a check that fires on what the app itself produces is wrong. No starter holds hidden
// text or invisible characters, is a message of images, or links or loads off https or through a
// shortener, with a logo, a footer and a website or with none of them.
func TestStartersPassTheContentChecks(t *testing.T) {
	for _, kit := range []brandkits.Kit{brandedKit(), brandkits.Defaults()} {
		for _, s := range brandkits.Starters(kit) {
			t.Run(s.Name, func(t *testing.T) {
				subject, body := rendered(t, s)

				report := emailrender.Lint(emailrender.Message{Subject: subject, Body: body, Brand: kit.Brand()})

				require.NoError(t, report.Error)
				codes := codesOf(report)
				for _, code := range []emailrender.Code{
					emailrender.CodeHiddenText, emailrender.CodeHiddenCharacters,
					emailrender.CodeImagesOnly, emailrender.CodeInsecureURL, emailrender.CodeURLShortener,
					emailrender.CodeMissingUnsubscribeURL, emailrender.CodeMissingPostalAddress,
				} {
					assert.NotContains(t, codes, code)
				}
			})
		}
	}
}

func codesOf(report emailrender.Report) []emailrender.Code {
	return lo.Map(report.Warnings, func(w emailrender.Finding, _ int) emailrender.Code { return w.Code })
}

func TestStartersWithoutALogoOrFooterOmitThem(t *testing.T) {
	for _, s := range brandkits.Starters(brandkits.Defaults()) {
		_, body := rendered(t, s)
		assert.NotContains(t, body, "<img", s.Name)
	}
	welcome := brandkits.Starters(brandkits.Defaults())[0]
	assert.NotContains(t, string(welcome.Doc), `"divider"`, "no rule above the footer")
}
