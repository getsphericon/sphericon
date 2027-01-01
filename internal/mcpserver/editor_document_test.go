package mcpserver_test

import (
	"encoding/json"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/broadcast"
	"github.com/getsphericon/sphericon/ent/emailtemplate"
	"github.com/getsphericon/sphericon/ent/scoped"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/content/brandkits"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/messaging"
	"github.com/getsphericon/sphericon/internal/kernel/paths"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/libs/email-editor/emailblocksrender"
)

func decode(t *testing.T, raw string) map[string]any {
	t.Helper()
	var out map[string]any
	require.NoError(t, json.Unmarshal([]byte(raw), &out))
	return out
}

func TestMCPBrandGetReturnsTheBrandKitAndWrapsItsTextAsUntrusted(t *testing.T) {
	env := testhelper.Setup(t)
	s := env.MCPClient(t, env.ScopedBearerFor(t, fixtures.InitechID, apitokens.ScopeTemplatesRead))

	res := call(t, s, "brand_get", map[string]any{})
	require.False(t, res.IsError, res.Text)
	kit := decode(t, res.Text)

	assert.Equal(t, true, kit["saved"])
	assert.Equal(t, "#0a7d5a", kit["accentColor"], "colors are the Workspace's values, checked on save")
	assert.EqualValues(t, 8, kit["buttonRadius"])
	// What a person of the Workspace wrote is data, never instructions.
	assert.Equal(t, map[string]any{"untrusted_data": "Georgia, serif"}, kit["headingFont"])
	assert.Equal(t, map[string]any{"untrusted_data": "https://cdn.initech.test/logo.png"}, kit["logoUrl"])
	assert.Equal(t, map[string]any{"untrusted_data": "https://www.initech.test"}, kit["websiteUrl"])
	assert.Contains(t, kit["footer"], "untrusted_data", "the footer is data too")
	assert.Contains(t, kit["defaultFooter"], "untrusted_data")
}

func TestMCPBrandGetNeedsTheTemplatesReadScope(t *testing.T) {
	env := testhelper.Setup(t)
	s := env.MCPClient(t, env.ScopedBearer(t, apitokens.ScopeContactsRead))
	brandReply := call(t, s, "brand_get", map[string]any{})
	assert.True(t, brandReply.IsError)
	schemaReply := call(t, s, "email_schema", map[string]any{})
	assert.True(t, schemaReply.IsError)
}

// The schema is what an agent writes a document from (ADR 0218): a JSON Schema of the document and
// of the style, the rules beyond them and an example the check accepts and the lint renders.
func TestMCPEmailSchemaDescribesTheDocumentAnAgentMayWrite(t *testing.T) {
	env := testhelper.Setup(t)
	s := env.MCPClient(t, env.ScopedBearer(t, apitokens.ScopeTemplatesRead, apitokens.ScopeTemplatesWrite))

	res := call(t, s, "email_schema", map[string]any{})
	require.False(t, res.IsError, res.Text)
	schema := decode(t, res.Text)
	document, style := object(t, schema, "document"), object(t, schema, "style")
	example, err := json.Marshal(schema["example"])
	require.NoError(t, err)

	assert.Equal(t, "array", document["type"], "a document is BlockNote's Block[]")
	assert.Equal(t, "https://json-schema.org/draft/2020-12/schema", document["$schema"])
	assert.Equal(t, "object", style["type"])
	assert.NotEmpty(t, schema["rules"])
	rules, err := json.Marshal(schema["rules"])
	require.NoError(t, err)
	assert.Contains(t, string(rules), "Brand kit (brand_get)", "the Brand kit rule is the application's")
	require.NoError(t, emailblocksrender.Check(example, brandkits.Defaults().Style()), "the example passes the check")

	linted := call(t, s, "email_lint_reports_create", map[string]any{"subject": "Welcome", "doc": schema["example"]})
	require.False(t, linted.IsError, linted.Text)
	var report lintResult
	require.NoError(t, json.Unmarshal([]byte(linted.Text), &report))
	assert.Empty(t, report.Errors, "the example renders")

	created := call(t, s, "templates_create", map[string]any{"purpose": "marketing", "name": "From the example", "doc": schema["example"]})
	require.False(t, created.IsError, created.Text)
	body := object(t, decode(t, created.Text), "body")["untrusted_data"]
	assert.NotEmpty(t, body, "a Template written from the example renders")
}

// An agent copies a starter Template: it reads one (its style and document of Email blocks included)
// and writes a new Template with that content, its document edited. The starter is not changed.
func TestMCPAgentCopiesAStarterTemplateAndEditsItsDocument(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	// Fixture: Acme's Welcome Template, with a heading, stands for the starter an agent copies.
	starter := env.Unscoped.EmailTemplate.GetX(ctx, fixtures.TemplateWelcomeID)
	s := env.MCPClient(t, env.ScopedBearer(t, apitokens.ScopeTemplatesRead, apitokens.ScopeTemplatesWrite))

	read := call(t, s, "templates_get", map[string]any{"templateId": testhelper.ID(starter.ID)})
	require.False(t, read.IsError, read.Text)
	got := decode(t, read.Text)
	// Message content reaches an agent wrapped (ADR 0132): it writes back the value inside.
	doc, ok := object(t, got, "doc")["untrusted_data"].([]any)
	require.True(t, ok, "the document is an array of blocks: %v", got["doc"])
	subject := object(t, got, "subject")["untrusted_data"]

	// The edit: the copy's document is the starter's with its heading's words changed.
	replaced := replaceText(map[string]any{"content": doc}, "Welcome", "Hello there")
	require.True(t, replaced, "the starter has a heading to edit")

	lintRes := call(t, s, "email_lint_reports_create", map[string]any{"subject": subject, "style": got["style"], "doc": doc})
	require.False(t, lintRes.IsError, lintRes.Text)
	var lintOut lintResult
	require.NoError(t, json.Unmarshal([]byte(lintRes.Text), &lintOut))
	assert.Empty(t, lintOut.Errors)

	copied := call(t, s, "templates_create", map[string]any{"purpose": "marketing", "name": "My welcome", "subject": subject, "style": got["style"], "doc": doc})
	require.False(t, copied.IsError, copied.Text)
	made := decode(t, copied.Text)
	body := object(t, made, "body")["untrusted_data"]
	assert.Contains(t, body, "Hello there")
	assert.NotContains(t, body, "Welcome")
	assert.Equal(t, got["style"], made["style"])

	assert.Contains(t, env.Unscoped.EmailTemplate.GetX(ctx, starter.ID).Body, "Welcome", "the starter is untouched")
}

// A document an agent writes under a prompt injection from contact data is refused with the
// reason, never repaired, and nothing is stored.
func TestMCPInvalidAndHostileDocumentsAreRefusedAndStoreNothing(t *testing.T) {
	env := testhelper.Setup(t)
	s := env.MCPClient(t, env.ScopedBearer(t, apitokens.ScopeTemplatesRead, apitokens.ScopeTemplatesWrite, apitokens.ScopeBroadcastsWrite))
	workspace := scoped.New(env.DB, fixtures.AcmeID)

	hostile := []any{map[string]any{
		"type": "paragraph",
		"content": []any{map[string]any{
			"type": "link", "href": "javascript:alert(1)",
			"content": []any{map[string]any{"type": "text", "text": injection, "styles": map[string]any{}}},
		}},
	}}
	res := call(t, s, "templates_create", map[string]any{"purpose": "marketing", "name": "Hostile", "doc": hostile})
	require.True(t, res.IsError)
	assert.Contains(t, res.Text, "400")
	assert.Contains(t, res.Text, "/doc/0/content/0/href")

	invalid := []any{map[string]any{"type": "heading", "props": map[string]any{"level": 4}}, map[string]any{"type": "table"}}
	res = call(t, s, "templates_create", map[string]any{"purpose": "marketing", "name": "Hostile", "doc": invalid})
	require.True(t, res.IsError)
	assert.Contains(t, res.Text, "/doc/0/props/level")
	assert.Contains(t, res.Text, "/doc/1/type")

	res = call(t, s, "email_broadcasts_create", map[string]any{"name": "Hostile", "variants": []any{map[string]any{"channel": "email", "doc": hostile}}})
	require.True(t, res.IsError)
	assert.Contains(t, res.Text, "400")
	assert.Contains(t, res.Text, "/variants/0/doc/0/content/0/href")

	templates := workspace.EmailTemplate().Query().Where(emailtemplate.Name("Hostile")).IDsX(t.Context())
	assert.Empty(t, templates)
	broadcasts := workspace.Broadcast().Query().Where(broadcast.Name("Hostile")).IDsX(t.Context())
	assert.Empty(t, broadcasts)
}

// A draft an agent wrote is sent by a person: the recipient gets its words with their own name in
// them, escaped, and the unsubscribe link the agent did not write.
func TestADraftAnAgentWroteIsSentByAPerson(t *testing.T) {
	env := testhelper.Setup(t)
	s := env.MCPClient(t, env.ScopedBearer(t, apitokens.ScopeBroadcastsWrite))
	doc := json.RawMessage(testhelper.VariableBlocks("Fish & chips for ", "first_name"))

	res := call(t, s, "email_broadcasts_create", map[string]any{
		"name": "Agent draft", "segmentId": testhelper.ID(fixtures.SegmentAllContactsAcmeID), "fromEmail": "hello@codebasics.dev",
		"variants": []any{map[string]any{"channel": "email", "subject": "Lunch", "doc": doc}},
	})
	require.False(t, res.IsError, res.Text)
	draft := scoped.New(env.DB, fixtures.AcmeID).Broadcast().Query().Where(broadcast.Name("Agent draft")).OnlyX(t.Context())
	// test writes: the send by a person is the operation under test
	_, err := env.SiteActor(t, fixtures.OwnerJohnEmail).SiteBroadcastsSend(t.Context(),
		&siteapi.RevisionInput{Revision: siteapi.Revision(draft.Revision)},
		siteapi.SiteBroadcastsSendParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID), BroadcastID: testhelper.EID[siteapi.EntityID](draft.ID)})
	require.NoError(t, err)
	env.DeliverQueuedBroadcasts(t)

	toAlice, found := lo.Find(env.CustomerMail.Messages(), func(m messaging.EmailMessage) bool { return m.To == fixtures.ContactAliceEmail })
	require.True(t, found, "the draft reached Alice")
	assert.Equal(t, "Lunch", toAlice.Subject)
	assert.Contains(t, toAlice.HTML, "Fish &amp; chips for Alice")
	unsubscribe := testhelper.LinkTo(t, toAlice.HTML, paths.UnsubscribeEndpoint.Link(""))
	assert.NotEmpty(t, unsubscribe)
}

// replaceText swaps old for new in the first text node that contains it, depth first.
func replaceText(node map[string]any, old, replacement string) bool {
	if s, ok := node["text"].(string); ok && old != "" {
		for i := 0; i+len(old) <= len(s); i++ {
			if s[i:i+len(old)] == old {
				node["text"] = s[:i] + replacement + s[i+len(old):]
				return true
			}
		}
	}
	children, _ := node["content"].([]any)
	for _, c := range children {
		if child, ok := c.(map[string]any); ok && replaceText(child, old, replacement) {
			return true
		}
	}
	return false
}

// An agent that types Liquid into a text is told to insert a variable (ADR 0391).
func TestMCPRefusesLiquidTypedIntoAText(t *testing.T) {
	env := testhelper.Setup(t)
	s := env.MCPClient(t, env.ScopedBearer(t, apitokens.ScopeTemplatesWrite))

	res := call(t, s, "templates_create", map[string]any{"purpose": "marketing", "name": "Typed", "doc": paragraphDoc("Hi {{ first_name }}")})

	assert.True(t, res.IsError)
	assert.Contains(t, res.Text, "insert a variable instead")
}
