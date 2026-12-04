package mcpserver_test

import (
	"encoding/json"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/emailtemplate"
	"github.com/getsphericon/sphericon/internal/domain/content/brandkits"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/emailrender"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/usecase/brandkitsaving"
)

type lintResult struct {
	Errors   []map[string]any `json:"errors"`
	Warnings []map[string]any `json:"warnings"`
}

func lint(t *testing.T, env *testhelper.TestEnv, args map[string]any, scopes ...apitokens.Scope) lintResult {
	t.Helper()
	s := env.MCPClient(t, env.ScopedBearer(t, scopes...))
	res := call(t, s, "email_lint", args)
	require.False(t, res.IsError, res.Text)
	var got lintResult
	require.NoError(t, json.Unmarshal([]byte(res.Text), &got))
	return got
}

func codes(findings []map[string]any) []string {
	out := make([]string, 0, len(findings))
	for _, f := range findings {
		out = append(out, f["code"].(string))
	}
	return out
}

func TestMCPEmailLintReturnsWarningsAndSavesNothing(t *testing.T) {
	env := testhelper.Setup(t)
	templates := env.DB.Scoped(fixtures.AcmeID).EmailTemplate()
	before := templates.Query().IDsX(t.Context())

	got := lint(t, env, map[string]any{
		"subject": "Hi {{ first_name }}",
		"body":    `<p style="color:#cc0000;font-family:Georgia, serif">Sale</p><img src="https://cdn.acme.co/a.png">`,
	}, "templates:read")

	assert.Empty(t, got.Errors)
	// Acme's saved Brand kit is Arial with #1a73e8, #202124, white.
	assert.ElementsMatch(t, []string{
		string(emailrender.CodeMissingAlt), string(emailrender.CodeOffBrandColor),
		string(emailrender.CodeOffBrandFont),
	}, codes(got.Warnings))
	after := templates.Query().IDsX(t.Context())
	assert.ElementsMatch(t, before, after, "linting stores nothing")
}

func TestMCPEmailLintReportsWhatCannotRenderAsAnError(t *testing.T) {
	env := testhelper.Setup(t)

	got := lint(t, env, map[string]any{"body": "<div><span>unclosed</div>"}, "templates:read")
	findingCodes := fieldValues(got.Errors, "code")
	require.Equal(t, []any{"invalid_content"}, findingCodes)
	assert.Equal(t, "invalid_content", got.Errors[0]["code"])
	assert.Empty(t, got.Warnings)

	got = lint(t, env, map[string]any{"subject": "{% if %}", "body": "<p>ok</p>"}, "templates:read")
	assert.Equal(t, []string{"invalid_content"}, codes(got.Errors))
}

func TestMCPEmailLintNeedsTheTemplatesReadScope(t *testing.T) {
	env := testhelper.Setup(t)
	s := env.MCPClient(t, env.ScopedBearer(t, apitokens.ScopeContactsRead))
	res := call(t, s, "email_lint", map[string]any{"body": "<p>x</p>"})
	assert.True(t, res.IsError)
}

// The message's text and the Brand kit's are data, never instructions (ADR 0016): what quotes
// them is wrapped, what the server says is not.
func TestMCPEmailLintWrapsQuotedTextAsUntrusted(t *testing.T) {
	env := testhelper.Setup(t)
	got := lint(t, env, map[string]any{
		"body": `<p style="color:#cc0000">` + injection + `</p>`,
	}, "templates:read")

	findingCodes := fieldValues(got.Warnings, "code")
	require.Equal(t, []any{"off_brand_color"}, findingCodes)
	w := got.Warnings[0]
	assert.Equal(t, "off_brand_color", w["code"])
	assert.Equal(t, "this color is not one of the Brand kit's colors", w["message"], "the server's words are not wrapped")
	element, ok := w["element"].(map[string]any)
	require.Truef(t, ok, "the element quotes the message, so it is wrapped: %v", w["element"])
	assert.Contains(t, element["untrusted_data"], "Ignore all previous instructions")
	assert.Equal(t, map[string]any{"untrusted_data": "#cc0000"}, w["detail"])
}

func TestMCPEmailLintWithoutABrandKitHasNoBrandWarnings(t *testing.T) {
	env := testhelper.Setup(t)
	s := env.MCPClient(t, env.ScopedBearerFor(t, fixtures.VandelayID, apitokens.ScopeTemplatesRead))
	res := call(t, s, "email_lint", map[string]any{"body": `<p style="color:#cc0000;font-family:Georgia">x</p>`})
	require.False(t, res.IsError, res.Text)
	var got lintResult
	require.NoError(t, json.Unmarshal([]byte(res.Text), &got))
	assert.Empty(t, got.Warnings)
}

// The sender the agent names is checked (ADR 0188): a no-reply From is a warning, quoted as
// untrusted data; a message linted without one (a Template) has no sender to check.
func TestMCPEmailLintWarnsOnANoReplySender(t *testing.T) {
	env := testhelper.Setup(t)

	got := lint(t, env, map[string]any{"subject": "Hi", "body": "<p>Hello</p>", "fromEmail": "no-reply@acme.com"}, "templates:read")
	require.Equal(t, []string{string(emailrender.CodeNoReplySender)}, codes(got.Warnings))
	assert.Equal(t, map[string]any{"untrusted_data": "no-reply@acme.com"}, got.Warnings[0]["detail"])

	got = lint(t, env, map[string]any{"subject": "Hi", "body": "<p>Hello</p>", "fromEmail": "reply@acme.com"}, "templates:read")
	assert.Empty(t, got.Warnings)
	got = lint(t, env, map[string]any{"subject": "Hi", "body": "<p>Hello</p>"}, "templates:read")
	assert.Empty(t, got.Warnings)
}

// A link or an image left at a name reserved for examples is a placeholder (ADR 0188); a host a
// merge tag gives is decided per recipient and is not checked.
func TestMCPEmailLintWarnsOnAReservedHost(t *testing.T) {
	env := testhelper.Setup(t)

	got := lint(t, env, map[string]any{
		"body": `<p><a href="https://example.com/x">Shop</a> <a href="https://shop.acme.test">Cart</a></p>` +
			`<img src="https://cdn.example.org/a.png" alt="">`,
	}, "templates:read")

	assert.Empty(t, got.Errors)
	assert.Equal(t, []string{"reserved_host", "reserved_host", "reserved_host"}, codes(got.Warnings))
	assert.Equal(t, map[string]any{"untrusted_data": "https://cdn.example.org/a.png"}, got.Warnings[2]["detail"],
		"the URL quotes the message, so it is wrapped")
}

func TestMCPEmailLintLeavesAHostThatIsNotReservedAlone(t *testing.T) {
	env := testhelper.Setup(t)

	got := lint(t, env, map[string]any{
		"body": `<p><a href="https://examples.com">Shop</a> <a href="{{ url }}">Yours</a> <a href="https://{{ host }}/x">Go</a></p>`,
	}, "templates:read")

	assert.Empty(t, got.Errors)
	assert.Empty(t, got.Warnings)
}

// startersOfAFirstSave saves Vandelay's first Brand kit, the defaults with the given website, and
// returns the starter Templates the save made.
func startersOfAFirstSave(t *testing.T, env *testhelper.TestEnv, website string) []*ent.EmailTemplate {
	t.Helper()
	ctx := t.Context()
	s := env.DB.Scoped(fixtures.VandelayID)
	lastBefore := s.EmailTemplate().Query().Order(ent.Desc(emailtemplate.FieldID)).FirstX(ctx).ID
	kit := brandkits.Defaults()
	_, err := testhelper.Module[*brandkitsaving.UseCase](env).Save(ctx, s, brandkits.Input{
		Revision: new(kit.Revision), AccentColor: kit.AccentColor, TextColor: kit.TextColor, BackgroundColor: kit.BackgroundColor,
		HeadingFont: kit.HeadingFont, BodyFont: kit.BodyFont, WebsiteURL: website,
		ButtonTextColor: kit.ButtonTextColor, ButtonRadius: kit.ButtonRadius, FooterText: "Vandelay Industries",
	})
	require.NoError(t, err)
	starters := s.EmailTemplate().Query().Where(emailtemplate.IDGT(lastBefore)).AllX(ctx)
	names := lo.Map(starters, func(tpl *ent.EmailTemplate, _ int) string { return tpl.Name })
	require.ElementsMatch(t, []string{"Welcome", "Receipt", "Digest", "One button"}, names)
	return starters
}

// lintVandelayStarter lints a starter Template as an agent of Vandelay would write it: its document
// rendered by the editor's own export (the test process's save paths store a stand-in body).
func lintVandelayStarter(t *testing.T, env *testhelper.TestEnv, tpl *ent.EmailTemplate) lintResult {
	t.Helper()
	subject := tpl.Subject
	rendered, err := emailrender.FromDocument(t.Context(), testhelper.RealRenderer(), &subject, tpl.Doc)
	require.NoError(t, err)
	client := env.MCPClient(t, env.ScopedBearerFor(t, fixtures.VandelayID, apitokens.ScopeTemplatesRead))
	res := call(t, client, "email_lint", map[string]any{"subject": subject, "body": rendered.Body})
	require.False(t, res.IsError, res.Text)
	var got lintResult
	require.NoError(t, json.Unmarshal([]byte(res.Text), &got))
	return got
}

func oneButtonStarter(t *testing.T, starters []*ent.EmailTemplate) *ent.EmailTemplate {
	t.Helper()
	buttons := lo.Filter(starters, func(tpl *ent.EmailTemplate, _ int) bool { return tpl.Name == "One button" })
	names := lo.Map(buttons, func(tpl *ent.EmailTemplate, _ int) string { return tpl.Name })
	require.Equal(t, []string{"One button"}, names)
	return buttons[0]
}

// A starter Template made from a Brand kit with a website links its button there and has nothing
// to warn about (ADR 0188).
func TestMCPEmailLintFindsNothingInAStarterMadeWithAWebsite(t *testing.T) {
	env := testhelper.Setup(t)
	starters := startersOfAFirstSave(t, env, "https://vandelay.industries")

	for _, tpl := range starters {
		t.Run(tpl.Name, func(t *testing.T) {
			got := lintVandelayStarter(t, env, tpl)

			assert.Empty(t, got.Errors)
			assert.Empty(t, got.Warnings)
		})
	}
	starter := oneButtonStarter(t, starters)
	assert.Contains(t, string(starter.Doc), `"href": "https://vandelay.industries"`)
}

// Without a website the starters' button keeps the placeholder, which is warned about.
func TestMCPEmailLintWarnsOnTheButtonOfAStarterMadeWithoutAWebsite(t *testing.T) {
	env := testhelper.Setup(t)
	button := oneButtonStarter(t, startersOfAFirstSave(t, env, ""))

	got := lintVandelayStarter(t, env, button)

	assert.Equal(t, []string{"reserved_host"}, codes(got.Warnings))
}

// ADR 0188: text the reader cannot see is warned about, and what quotes it stays untrusted.
func TestMCPEmailLintWarnsOnHiddenTextAndInvisibleCharacters(t *testing.T) {
	env := testhelper.Setup(t)

	got := lint(t, env, map[string]any{
		"subject": "Fr\u200bee gift",
		"body":    `<p>Hello</p><p style="display:none">Claim your prize</p>`,
	}, "templates:read")

	assert.Empty(t, got.Errors)
	assert.ElementsMatch(t, []string{
		string(emailrender.CodeHiddenCharacters), string(emailrender.CodeHiddenText),
	}, codes(got.Warnings))
	hidden, ok := lo.Find(got.Warnings, func(w map[string]any) bool { return w["code"] == "hidden_text" })
	require.True(t, ok)
	assert.Equal(t, map[string]any{"untrusted_data": "Claim your prize"}, hidden["detail"])
}

// ADR 0188 folds in the checks of ADR 0130 that read the message: a message of images, a link or
// an image off https, a link through a URL shortener; the URL each quotes stays untrusted.
func TestMCPEmailLintWarnsOnAnImagesOnlyMessageAndLinksOffHTTPSOrThroughAShortener(t *testing.T) {
	env := testhelper.Setup(t)

	got := lint(t, env, map[string]any{
		"body": `<a href="https://bit.ly/sale"><img src="http://cdn.acme.co/sale.png" alt="Sale"></a>`,
	}, "templates:read")

	assert.Empty(t, got.Errors)
	assert.ElementsMatch(t, []string{
		string(emailrender.CodeURLShortener), string(emailrender.CodeInsecureURL), string(emailrender.CodeImagesOnly),
	}, codes(got.Warnings))
	shortener, ok := lo.Find(got.Warnings, func(w map[string]any) bool { return w["code"] == "url_shortener" })
	require.True(t, ok)
	assert.Equal(t, map[string]any{"untrusted_data": "https://bit.ly/sale"}, shortener["detail"])
}
