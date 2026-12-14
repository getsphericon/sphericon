package emailrender_test

import (
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/kernel/emailrender"
)

func details(report emailrender.Report, code emailrender.Code) []string {
	return lo.FilterMap(report.Warnings, func(f emailrender.Finding, _ int) (string, bool) {
		return f.Detail, f.Code == code
	})
}

func TestLintReadsEveryFormOfACSSColorForContrast(t *testing.T) {
	for name, body := range map[string]string{
		"a color name":       `<p style="color:yellow">Pale</p>`,
		"hsl()":              `<p style="color:hsl(0, 0%, 93%)">Pale</p>`,
		"an 8-digit hash":    `<p style="color:#eeeeeeff">Pale</p>`,
		"a 4-digit hash":     `<p style="color:#eeef">Pale</p>`,
		"space-separated":    `<p style="color:rgb(238 238 238 / 50%)">Pale</p>`,
		"an upper-case name": `<p style="COLOR:LightYellow">Pale</p>`,
		"!important":         `<p style="color:yellow !important">Pale</p>`,
	} {
		t.Run(name, func(t *testing.T) {
			report := emailrender.Lint(emailrender.Message{Subject: "Hi", Body: body})
			require.NoError(t, report.Error)
			elements := lo.FilterMap(report.Warnings, func(f emailrender.Finding, _ int) (string, bool) {
				return f.Element, f.Code == emailrender.CodeLowContrast
			})
			assert.Equal(t, []string{`<p> "Pale"`}, elements)
		})
	}
}

func TestLintReadsTheColorAfterAMalformedDeclaration(t *testing.T) {
	report := emailrender.Lint(emailrender.Message{Subject: "Hi", Body: `<p style="bogus;color:yellow">Pale</p>`})
	lowContrast := details(report, emailrender.CodeLowContrast)

	require.NoError(t, report.Error)
	assert.Equal(t, []string{"1.1:1, needs 4.5:1"}, lowContrast, "the malformed declaration is skipped, not the rest of the style")
}

func TestLintSkipsATransparentBackground(t *testing.T) {
	report := emailrender.Lint(emailrender.Message{Subject: "Hi", Body: `<div style="background:#000000"><p style="background-color:rgba(0, 0, 0, 0);color:#ffffff">Light on dark</p></div>`})

	require.NoError(t, report.Error)
	assert.Empty(t, details(report, emailrender.CodeLowContrast), "the black behind the transparent paragraph is what the text is read against")
}

// Text that names no color is read in the Brand kit's text color on its background (ADR 0040).
func TestLintReadsContrastAgainstTheBrandKitsColors(t *testing.T) {
	body := `<p>Pale</p>`

	plain := emailrender.Lint(emailrender.Message{Subject: "Hi", Body: body})
	branded := emailrender.Lint(emailrender.Message{Subject: "Hi", Body: body, Brand: &emailrender.Brand{TextColor: "#eeeeee", BackgroundColor: "#ffffff"}})

	require.NoError(t, branded.Error)
	assert.Empty(t, details(plain, emailrender.CodeLowContrast), "black on white without a Brand kit")
	assert.Equal(t, []string{"1.2:1, needs 4.5:1"}, details(branded, emailrender.CodeLowContrast))
}

// The lint compares nothing to the Brand kit (ADR 0218): a message's colors and fonts are its own.
func TestLintWarnsOfNoColorOrFontOutsideTheBrandKit(t *testing.T) {
	brand := &emailrender.Brand{TextColor: "#202124", BackgroundColor: "#ffffff"}

	report := emailrender.Lint(emailrender.Message{Subject: "Hi", Body: `<table><tbody><tr><td style="background:#0b6e99;color:#ffffff;font-family:Georgia, serif">Blue</td></tr></tbody></table>`, Brand: brand})

	require.NoError(t, report.Error)
	assert.Empty(t, withoutFooterWarnings(report.Warnings), "no finding but the footer tags the send supplies")
}
