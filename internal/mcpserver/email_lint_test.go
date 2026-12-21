package mcpserver_test

import (
	"encoding/json"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/emailrender"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

type lintResult struct {
	Errors   []map[string]any `json:"errors"`
	Warnings []map[string]any `json:"warnings"`
}

func lint(t *testing.T, env *testhelper.TestEnv, args map[string]any, scopes ...apitokens.Scope) lintResult {
	t.Helper()
	s := env.MCPClient(t, env.ScopedBearer(t, scopes...))
	res := call(t, s, "email_lint_reports_create", args)
	require.False(t, res.IsError, res.Text)
	var got lintResult
	require.NoError(t, json.Unmarshal([]byte(res.Text), &got))
	return got
}

// paragraphDoc is an email document (ADR 0218) of one paragraph holding text, as an agent writes it.
func paragraphDoc(text string) []any {
	return []any{map[string]any{"type": "paragraph", "content": []any{map[string]any{"type": "text", "text": text, "styles": map[string]any{}}}}}
}

// buttonDoc is an email document of a paragraph and a button to the address, closed by the
// footer's text, as an agent writes a message with one call to action.
func buttonDoc(url, footer string) []any {
	return []any{
		map[string]any{"type": "paragraph", "content": []any{map[string]any{"type": "text", "text": "Your order shipped.", "styles": map[string]any{}}}},
		map[string]any{"type": "button", "props": map[string]any{"text": "Track it", "url": url}},
		map[string]any{"type": "paragraph", "content": []any{map[string]any{"type": "text", "text": footer, "styles": map[string]any{}}}},
	}
}

// finding is the first finding of the code, and whether there is one.
func finding(findings []map[string]any, code emailrender.Code) (map[string]any, bool) {
	return lo.Find(findings, func(f map[string]any) bool { return f["code"] == string(code) })
}

func codes(findings []map[string]any) []string {
	out := make([]string, 0, len(findings))
	for _, f := range findings {
		out = append(out, f["code"].(string))
	}
	return out
}

// The lint renders the document as a save would and stores nothing (ADR 0216, ADR 0218). Its warnings read
// the message: here the invisible character in the subject.
func TestMCPEmailLintReturnsWarningsAndSavesNothing(t *testing.T) {
	env := testhelper.Setup(t)
	templates := env.DB.Scoped(fixtures.AcmeID).EmailTemplate()
	before := templates.Query().IDsX(t.Context())

	got := lint(t, env, map[string]any{
		"subject": "Fr\u200bee gift, {{ first_name }}",
		"doc":     paragraphDoc("Sale ends today"),
	}, "templates:read")

	assert.Empty(t, got.Errors)
	assert.Contains(t, codes(got.Warnings), string(emailrender.CodeHiddenCharacters))
	after := templates.Query().IDsX(t.Context())
	assert.ElementsMatch(t, before, after, "linting stores nothing")
}

// A document, a subject or a preview text that cannot render is an error naming the reason; a
// document is never repaired (ADR 0040). A style outside the contract's rules is refused as the
// call's error, naming its field, as a Brand kit's is.
func TestMCPEmailLintReportsWhatCannotRenderAsAnError(t *testing.T) {
	env := testhelper.Setup(t)
	badHeading := []any{map[string]any{"id": "h1", "type": "heading", "props": map[string]any{"level": 9}, "content": []any{}}}
	badStyle := map[string]any{
		"backgroundColor": "#ffffff", "textColor": "#111827", "accentColor": "blue", "buttonTextColor": "#ffffff",
		"headingFont": "Arial", "bodyFont": "Arial", "buttonRadius": 4,
	}

	heading := lint(t, env, map[string]any{"doc": badHeading}, "templates:read")
	refused := call(t, env.MCPClient(t, env.ScopedBearer(t, apitokens.ScopeTemplatesRead)), "email_lint_reports_create",
		map[string]any{"doc": paragraphDoc("ok"), "style": badStyle})
	subject := lint(t, env, map[string]any{"subject": "{% if %}", "doc": paragraphDoc("ok")}, "templates:read")
	preview := lint(t, env, map[string]any{"previewText": "{% if %}", "doc": paragraphDoc("ok")}, "templates:read")

	require.Equal(t, []any{"invalid_content"}, fieldValues(heading.Errors, "code"))
	headingDetail := object(t, heading.Errors[0], "detail")["untrusted_data"]

	assert.Contains(t, headingDetail, "doc[0].props.level")
	assert.Empty(t, heading.Warnings)
	assert.True(t, refused.IsError)
	assert.Contains(t, refused.Text, "/style/accentColor")
	assert.Equal(t, []string{"invalid_content"}, codes(subject.Errors))
	assert.Equal(t, []string{"invalid_content"}, codes(preview.Errors), "the preview text is rendered into the body")
}

// The lint compares nothing to the Brand kit (ADR 0218): a style of the message's own, its colors
// and fonts outside the kit, draws no warning.
func TestMCPEmailLintWarnsOfNoStyleOutsideTheBrandKit(t *testing.T) {
	env := testhelper.Setup(t)
	ownStyle := map[string]any{
		"backgroundColor": "#fff8f3", "textColor": "#1f2430", "accentColor": "#ff6b35", "buttonTextColor": "#1f2430",
		"headingFont": "Georgia, serif", "bodyFont": "Verdana, sans-serif", "buttonRadius": 12,
	}

	got := lint(t, env, map[string]any{"subject": "Hi", "doc": buttonDoc("https://acme.co/track", "Acme"), "style": ownStyle}, "templates:read")

	assert.Empty(t, got.Errors)
	assert.Equal(t, footerCodes, codes(got.Warnings), "only the footer's two tags, which the send supplies (ADR 0255)")
}

func TestMCPEmailLintNeedsTheTemplatesReadScope(t *testing.T) {
	env := testhelper.Setup(t)
	s := env.MCPClient(t, env.ScopedBearer(t, apitokens.ScopeContactsRead))
	res := call(t, s, "email_lint_reports_create", map[string]any{"doc": paragraphDoc("x")})
	assert.True(t, res.IsError)
}

// The message's text and the Brand kit's are data, never instructions (ADR 0016): what quotes
// them is wrapped, what the server says is not.
func TestMCPEmailLintWrapsQuotedTextAsUntrusted(t *testing.T) {
	env := testhelper.Setup(t)
	got := lint(t, env, map[string]any{"doc": paragraphDoc(injection + "\u200b")}, "templates:read")

	w, found := finding(got.Warnings, emailrender.CodeHiddenCharacters)
	require.True(t, found, "the invisible character is warned about")
	assert.Equal(t, "this text holds an invisible character, which filters read as hidden words", w["message"], "the server's words are not wrapped")
	element, ok := w["element"].(map[string]any)
	require.Truef(t, ok, "the element quotes the message, so it is wrapped: %v", w["element"])
	assert.Contains(t, element["untrusted_data"], "Ignore all previous instructions")
	assert.Equal(t, map[string]any{"untrusted_data": "U+200B"}, w["detail"])
}

// The sender the agent names is checked (ADR 0188): a no-reply From is a warning, quoted as
// untrusted data; a message linted without one (a Template) has no sender to check.
func TestMCPEmailLintWarnsOnANoReplySender(t *testing.T) {
	env := testhelper.Setup(t)

	got := lint(t, env, map[string]any{"subject": "Hi", "doc": paragraphDoc("Hello"), "fromEmail": "no-reply@acme.com"}, "templates:read")
	noReply, found := finding(got.Warnings, emailrender.CodeNoReplySender)
	require.True(t, found, "a no-reply sender is warned about")
	assert.Equal(t, map[string]any{"untrusted_data": "no-reply@acme.com"}, noReply["detail"])

	got = lint(t, env, map[string]any{"subject": "Hi", "doc": paragraphDoc("Hello"), "fromEmail": "reply@acme.com"}, "templates:read")
	assert.NotContains(t, codes(got.Warnings), string(emailrender.CodeNoReplySender))
	got = lint(t, env, map[string]any{"subject": "Hi", "doc": paragraphDoc("Hello")}, "templates:read")
	assert.NotContains(t, codes(got.Warnings), string(emailrender.CodeNoReplySender))
}

// footerCodes are the warnings of a message that writes neither footer tag (ADR 0255).
var footerCodes = []string{"missing_unsubscribe_url", "missing_postal_address"}

// A message with one button to a real site has nothing to warn about but the footer tags it lacks
// (ADR 0188).
func TestMCPEmailLintFindsNothingInAButtonToARealSite(t *testing.T) {
	env := testhelper.Setup(t)

	got := lintAsInitech(t, env, buttonDoc("https://vandelay.industries", "Initech, 4120 Freidrich Lane"))

	assert.Empty(t, got.Errors)
	assert.Equal(t, footerCodes, codes(got.Warnings))
}

// A button left at a name reserved for examples is warned about.
func TestMCPEmailLintWarnsOnAButtonLeftAtAnExampleAddress(t *testing.T) {
	env := testhelper.Setup(t)

	got := lintAsInitech(t, env, buttonDoc("https://example.com", "Initech, 4120 Freidrich Lane"))

	assert.Equal(t, append(footerCodes, "reserved_host"), codes(got.Warnings))
}

// lintAsInitech lints a document as an agent of Initech, whose Brand kit is saved, writes it: with
// no style, so the kit's.
func lintAsInitech(t *testing.T, env *testhelper.TestEnv, doc []any) lintResult {
	t.Helper()
	client := env.MCPClient(t, env.ScopedBearerFor(t, fixtures.InitechID, apitokens.ScopeTemplatesRead))
	res := call(t, client, "email_lint_reports_create", map[string]any{"subject": "Your order", "doc": doc})
	require.False(t, res.IsError, res.Text)
	var got lintResult
	require.NoError(t, json.Unmarshal([]byte(res.Text), &got))
	return got
}

// email_lint_reports_create is the lint of a save (ADR 0040, ADR 0218): a subject, preview text and document draw
// the same warnings from it as from the Template a person saves with them, each in the Workspace's
// Brand kit's style.
func TestMCPEmailLintWarnsAsATemplateSaveDoes(t *testing.T) {
	env := testhelper.Setup(t)
	doc := `[{"type":"paragraph","content":[{"type":"text","text":"Fr\u200bee gift","styles":{}}]},` +
		`{"type":"button","props":{"text":"Claim it","url":"https://example.com/claim"}}]`
	var agentDoc []any
	require.NoError(t, json.Unmarshal([]byte(doc), &agentDoc))

	linted := lint(t, env, map[string]any{"subject": "Hi", "previewText": "A gift inside", "doc": agentDoc}, apitokens.ScopeTemplatesRead)
	// test writes: the Template save is the operation whose warnings the test compares with the lint tool's
	saved, err := env.SiteActor(t, fixtures.OwnerJohnEmail).SiteTemplatesCreate(t.Context(), &siteapi.SiteCreateTemplateInput{
		Purpose: siteapi.TemplatePurposeMarketing,
		Name:    "Gift", Subject: siteapi.NewOptString("Hi"), PreviewText: siteapi.NewOptPreviewText("A gift inside"),
		Doc: testhelper.SiteBlocks(t, doc),
	}, siteapi.SiteTemplatesCreateParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID)})
	require.NoError(t, err)
	savedCodes := lo.Map(saved.Warnings, func(f siteapi.LintFinding, _ int) string { return string(f.Code) })

	assert.Empty(t, linted.Errors)
	want := []emailrender.Code{emailrender.CodeHiddenCharacters, emailrender.CodeReservedHost, emailrender.CodeMissingUnsubscribeURL, emailrender.CodeMissingPostalAddress}
	assert.ElementsMatch(t, lo.Map(want, func(c emailrender.Code, _ int) string { return string(c) }), codes(linted.Warnings))
	assert.Equal(t, savedCodes, codes(linted.Warnings))
}
