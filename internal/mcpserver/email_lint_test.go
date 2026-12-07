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

// paragraphDoc is an email document of one paragraph holding text, as an agent writes it.
func paragraphDoc(text string) map[string]any {
	return map[string]any{"type": "doc", "content": []any{map[string]any{
		"type": "paragraph", "content": []any{map[string]any{"type": "text", "text": text}},
	}}}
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

// The lint renders the document as a save would and stores nothing (ADR 0216). Its warnings read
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

func TestMCPEmailLintReportsWhatCannotRenderAsAnError(t *testing.T) {
	env := testhelper.Setup(t)
	badHeading := map[string]any{"type": "doc", "content": []any{map[string]any{
		"type": "heading", "attrs": map[string]any{"level": 9}, "content": []any{map[string]any{"type": "text", "text": "x"}},
	}}}

	got := lint(t, env, map[string]any{"doc": badHeading}, "templates:read")
	findingCodes := fieldValues(got.Errors, "code")
	require.Equal(t, []any{"invalid_content"}, findingCodes)
	assert.Equal(t, "invalid_content", got.Errors[0]["code"])
	assert.Empty(t, got.Warnings)

	got = lint(t, env, map[string]any{"subject": "{% if %}", "doc": paragraphDoc("ok")}, "templates:read")
	assert.Equal(t, []string{"invalid_content"}, codes(got.Errors))
}

func TestMCPEmailLintNeedsTheTemplatesReadScope(t *testing.T) {
	env := testhelper.Setup(t)
	s := env.MCPClient(t, env.ScopedBearer(t, apitokens.ScopeContactsRead))
	res := call(t, s, "email_lint", map[string]any{"doc": paragraphDoc("x")})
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

// setupWithTheEditorsExport is a test environment whose save paths and lint render a document with
// the editor's own export (RendererEnv), for a lint of what the export makes of a starter: the
// stand-in renderer of the other tests writes no link and no style.
func setupWithTheEditorsExport(t *testing.T) *testhelper.TestEnv {
	t.Helper()
	t.Setenv(testhelper.RendererEnv, "goja")
	return testhelper.Setup(t)
}

// lintVandelayStarter lints a starter Template as an agent of Vandelay would write it: its subject
// and its document, which the lint renders as a save would.
func lintVandelayStarter(t *testing.T, env *testhelper.TestEnv, tpl *ent.EmailTemplate) lintResult {
	t.Helper()
	client := env.MCPClient(t, env.ScopedBearerFor(t, fixtures.VandelayID, apitokens.ScopeTemplatesRead))
	res := call(t, client, "email_lint", map[string]any{"subject": tpl.Subject, "doc": tpl.Doc})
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
	env := setupWithTheEditorsExport(t)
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
	env := setupWithTheEditorsExport(t)
	button := oneButtonStarter(t, startersOfAFirstSave(t, env, ""))

	got := lintVandelayStarter(t, env, button)

	assert.Equal(t, []string{"reserved_host"}, codes(got.Warnings))
}
