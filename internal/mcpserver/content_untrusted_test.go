package mcpserver_test

import (
	"encoding/json"
	"maps"
	"slices"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// wrapped is the marker an untrusted value reaches an agent in (ADR 0016).
func wrapped(v any) map[string]any { return map[string]any{"untrusted_data": v} }

// keys is the sorted keys of an object.
func keys(of map[string]any) []string { return slices.Sorted(maps.Keys(of)) }

// object reads the JSON object a tool result holds under key.
func object(t *testing.T, of map[string]any, key string) map[string]any {
	t.Helper()
	got, ok := of[key].(map[string]any)
	require.True(t, ok, "%s is an object: %v", key, of[key])
	return got
}

// item reads the JSON object at index i of the array a tool result holds under key.
func item(t *testing.T, of map[string]any, key string, i int) map[string]any {
	t.Helper()
	list, ok := of[key].([]any)
	require.True(t, ok, "%s is an array: %v", key, of[key])
	entry, err := lo.Nth(list, i)
	require.NoError(t, err, "%s has an item %d", key, i)
	got, ok := entry.(map[string]any)
	require.True(t, ok, "%s.%d is an object", key, i)
	return got
}

// Message content is written for recipients, never for an agent (ADR 0132): a Template's subject,
// body and document reach an agent wrapped, its name as it is. Fixtures: Acme's authored Template.
func TestMCPWrapsATemplatesContent(t *testing.T) {
	env := testhelper.Setup(t)
	s := env.MCPClient(t, env.ScopedBearer(t, apitokens.ScopeTemplatesRead))

	res := call(t, s, "templates_get", map[string]any{"templateId": testhelper.ID(fixtures.TemplateAuthoredID)})

	require.False(t, res.IsError, res.Text)
	tpl := decode(t, res.Text)
	wrappedSubject := object(t, tpl, "subject")
	assert.Equal(t, []string{"untrusted_data"}, keys(wrappedSubject))
	wrappedBody := object(t, tpl, "body")
	assert.Equal(t, []string{"untrusted_data"}, keys(wrappedBody))
	wrappedPreview := object(t, tpl, "previewText")
	assert.Equal(t, []string{"untrusted_data"}, keys(wrappedPreview))
	document := object(t, tpl, "doc")["untrusted_data"]
	assert.IsType(t, []any{}, document, "the document is the Template's Email blocks")
	assert.IsType(t, "", tpl["name"], "the name is the Workspace's own")
}

// An email Broadcast's subject, preview text, sender name, body and document reach an agent
// wrapped; its style is not Workspace-written text. Fixtures: Acme's authored Broadcast.
func TestMCPWrapsAnEmailBroadcastsContent(t *testing.T) {
	env := testhelper.Setup(t)
	s := env.MCPClient(t, env.ScopedBearer(t, apitokens.ScopeBroadcastsRead))

	res := call(t, s, "email_broadcasts_get", map[string]any{"broadcastId": testhelper.ID(fixtures.BroadcastAuthoredID)})

	require.False(t, res.IsError, res.Text)
	content := item(t, decode(t, res.Text), "variants", 0)
	assert.Equal(t, "email", content["channel"])
	assert.Equal(t, wrapped("What is new at CodeBasics"), content["subject"])
	assert.Equal(t, wrapped("CodeBasics"), content["fromName"])
	from := decode(t, res.Text)["fromEmail"]
	assert.Equal(t, "hello@codebasics.dev", from, "the sender address is on a verified domain")
	wrappedBody := object(t, content, "body")
	assert.Equal(t, []string{"untrusted_data"}, keys(wrappedBody))
	assert.Equal(t, wrapped("Three new courses, hands-on projects inside"), content["previewText"])
	document := object(t, content, "doc")["untrusted_data"]
	assert.IsType(t, []any{}, document, "the document is the Broadcast's Email blocks")
	accent := object(t, content, "style")["accentColor"]
	assert.Equal(t, "#2563eb", accent, "the style is not wrapped")
}

// A Telegram Broadcast's text, image, unsubscribe label and buttons reach an agent wrapped, each
// once. Fixtures: Lacuna's rich Telegram draft.
func TestMCPWrapsATelegramBroadcastsContent(t *testing.T) {
	env := testhelper.Setup(t)
	s := env.MCPClient(t, env.ScopedBearerFor(t, fixtures.LacunaID, apitokens.ScopeBroadcastsRead))

	res := call(t, s, "telegram_broadcasts_get", map[string]any{"broadcastId": testhelper.ID(fixtures.BroadcastLacunaTelegramRichID)})

	require.False(t, res.IsError, res.Text)
	content := item(t, decode(t, res.Text), "variants", 0)
	assert.Equal(t, wrapped("Look <b>here</b>"), content["text"])
	assert.Equal(t, wrapped("https://cdn.example.com/a.png"), content["imageUrl"])
	assert.Equal(t, wrapped("Stop news"), content["unsubscribeButton"])
	firstButton := item(t, content, "buttons", 0)
	assert.Equal(t, map[string]any{"label": wrapped("Open"), "url": wrapped("https://example.com/a")}, firstButton)
	assert.Equal(t, true, content["linkPreview"])
}

// An SMS Broadcast's text reaches an agent wrapped once. Fixtures: Acme's SMS draft.
func TestMCPWrapsAnSMSBroadcastsText(t *testing.T) {
	env := testhelper.Setup(t)
	s := env.MCPClient(t, env.ScopedBearer(t, apitokens.ScopeBroadcastsRead))

	res := call(t, s, "sms_broadcasts_get", map[string]any{"broadcastId": testhelper.ID(fixtures.BroadcastSmsDraftID)})

	require.False(t, res.IsError, res.Text)
	content := item(t, decode(t, res.Text), "variants", 0)
	assert.Equal(t, wrapped("Hello"), content["text"])
	assert.Equal(t, true, content["linkTracking"])
}

// The send Steps' content reaches an agent wrapped, the Step that wrote it being another agent's
// draft as likely as a person's: an email Step's subject, preview text, body and document, a Telegram Step's text,
// image, unsubscribe label and buttons, an SMS Step's text.
func TestMCPWrapsTheContentOfSendSteps(t *testing.T) {
	env := testhelper.Setup(t)
	s := env.MCPClient(t, env.ScopedBearer(t, apitokens.ScopeAutomationsRead, apitokens.ScopeAutomationsWrite))
	var doc []any
	require.NoError(t, json.Unmarshal([]byte(`[{"type":"paragraph","content":[{"type":"text","text":"`+injection+`","styles":{}}]}]`), &doc))
	steps := map[string]any{"steps": []any{
		map[string]any{"type": "email", "subject": injection, "previewText": injection, "doc": doc},
		map[string]any{
			"type": "telegram", "text": injection, "imageUrl": "https://cdn.example.com/a.png", "unsubscribeButton": "Stop",
			"buttons": []any{map[string]any{"label": "Open", "url": "https://example.com/a"}},
		},
		map[string]any{"type": "sms", "text": injection},
	}}

	res := call(t, s, "automations_create", map[string]any{
		"name": "Drafted by another agent", "trigger": map[string]any{"kind": "event", "selection": map[string]any{"kind": "customer", "action": "signed_up"}}, "steps": steps,
	})

	require.False(t, res.IsError, res.Text)
	draft := object(t, object(t, decode(t, res.Text), "draft"), "steps")
	email := item(t, draft, "steps", 0)
	assert.Equal(t, wrapped(injection), email["subject"])
	assert.Equal(t, wrapped(injection), email["previewText"])
	wrappedBody := object(t, email, "body")
	assert.Equal(t, []string{"untrusted_data"}, keys(wrappedBody))
	assert.Equal(t, wrapped(doc), email["doc"])
	telegram := item(t, draft, "steps", 1)
	assert.Equal(t, wrapped(injection), telegram["text"])
	assert.Equal(t, wrapped("https://cdn.example.com/a.png"), telegram["imageUrl"])
	assert.Equal(t, wrapped("Stop"), telegram["unsubscribeButton"])
	firstButton := item(t, telegram, "buttons", 0)
	assert.Equal(t, map[string]any{"label": wrapped("Open"), "url": wrapped("https://example.com/a")}, firstButton)
	sms := item(t, draft, "steps", 2)
	assert.Equal(t, wrapped(injection), sms["text"])
	assert.Equal(t, "sms", sms["type"])
}

// The start of the answer an HTTP step's receiver gave is a third party's text (ADR 0132): an agent
// reads it wrapped. Fixtures: the Enrollment of Notify Slack whose receiver answered 503.
func TestMCPWrapsTheExcerptAnHTTPStepKeptOfAFailure(t *testing.T) {
	env := testhelper.Setup(t)
	s := env.MCPClient(t, env.ScopedBearer(t, apitokens.ScopeContactsRead, apitokens.ScopeEnrollmentsRead))

	res := call(t, s, "enrollments_get", map[string]any{
		"enrollmentId": testhelper.ID(fixtures.AutomationRunHTTPFailedID),
	})

	require.False(t, res.IsError, res.Text)
	failure := object(t, decode(t, res.Text), "failure")
	assert.Equal(t, wrapped("upstream unavailable, try again later"), failure["excerpt"])
	assert.Equal(t, "http_status", failure["kind"])
}

// A Rule Firing's copy of its Event (the action and the source id an ingest door wrote) and an
// HTTP Action's detail, which carries the start of the receiver's answer, reach an agent wrapped.
// Fixtures: Babel's Firing of the partner hook, every one of them an instruction.
func TestMCPWrapsARuleFiringsEventCopyAndTheAnswerItsHTTPActionKept(t *testing.T) {
	env := testhelper.Setup(t)
	s := env.MCPClient(t, env.ScopedBearerFor(t, fixtures.BabelID, apitokens.ScopeAutomationsRead))

	res := call(t, s, "rule_firings_list", map[string]any{"ruleId": testhelper.ID(fixtures.RuleBabelHookID)})

	require.False(t, res.IsError, res.Text)
	firing := item(t, decode(t, res.Text), "items", 0)
	assert.Equal(t, wrapped(injection), firing["action"])
	assert.Equal(t, wrapped(injection), firing["eventSourceId"])
	actionResult := item(t, firing, "results", 0)
	assert.Equal(t, map[string]any{"type": "http", "status": "failed", "detail": wrapped("http_status 500: " + injection)}, actionResult)
}

// A Template reads back as stored through /ui and /api, which no mark changes; only an agent reads
// it wrapped.
func TestATemplateReadsBackAsStoredOutsideMCP(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	site := env.SiteActor(t, fixtures.OwnerJohnEmail)
	workspaceID := testhelper.EID[siteapi.EntityID](fixtures.AcmeID)
	id := testhelper.EID[siteapi.EntityID](fixtures.TemplateWelcomeID)
	const subject = fixtures.TemplateWelcomeSubject
	const text = "Welcome!"

	inApp, err := site.SiteTemplatesGet(ctx, siteapi.SiteTemplatesGetParams{WorkspaceID: workspaceID, TemplateID: id})
	require.NoError(t, err)
	overAPI, err := env.ExternalScoped(t, apitokens.ScopeTemplatesRead).TemplatesGet(ctx, externalapi.TemplatesGetParams{TemplateID: testhelper.EID[externalapi.EntityID](fixtures.TemplateWelcomeID)})
	require.NoError(t, err)
	res := call(t, env.MCPClient(t, env.ScopedBearer(t, apitokens.ScopeTemplatesRead)), "templates_get", map[string]any{"templateId": testhelper.ID(fixtures.TemplateWelcomeID)})
	require.False(t, res.IsError, res.Text)
	byAgent := decode(t, res.Text)

	stored := env.Unscoped.EmailTemplate.GetX(ctx, fixtures.TemplateWelcomeID).Body
	assert.Contains(t, stored, text, "the body is the render of the document")
	assert.Equal(t, subject, inApp.Subject)
	assert.Equal(t, stored, inApp.Body)
	assert.Equal(t, subject, overAPI.Response.Subject)
	assert.Equal(t, stored, overAPI.Response.Body)
	assert.Equal(t, wrapped(subject), byAgent["subject"])
	assert.Equal(t, wrapped(stored), byAgent["body"])
}

// A message's subject was filled with what a Contact wrote, so an agent that lists a Contact's
// messages reads it wrapped (ADR 0132). Fixtures: Liam's welcome email.
func TestMCPWrapsTheSubjectOfAContactsMessages(t *testing.T) {
	env := testhelper.Setup(t)
	s := env.MCPClient(t, env.ScopedBearer(t, apitokens.ScopeMessagesRead))

	res := call(t, s, "messages_list_for_contact", map[string]any{"contactId": testhelper.ID(fixtures.ContactLiamID)})

	require.False(t, res.IsError, res.Text)
	items, ok := decode(t, res.Text)["items"].([]any)
	require.True(t, ok)
	welcome, found := lo.Find(items, func(m any) bool {
		row, isObject := m.(map[string]any)
		return isObject && row["id"] == testhelper.ID(fixtures.OutboundMessageWelcomeID)
	})
	require.True(t, found, "the welcome email is listed: %s", res.Text)
	row, ok := welcome.(map[string]any)
	require.True(t, ok)
	wrappedSubject := object(t, row, "subject")
	assert.Equal(t, []string{"untrusted_data"}, keys(wrappedSubject))
}

// The type of a Webhook delivery is the action of its Event, which a visitor can write (ADR 0132):
// an agent reads it wrapped.
func TestMCPWrapsTheEventTypeOfAWebhookAttempt(t *testing.T) {
	env := testhelper.Setup(t)
	s := env.MCPClient(t, env.ScopedBearer(t, apitokens.ScopeWebhooksRead))

	res := call(t, s, "webhook_attempts_list", map[string]any{"webhookId": testhelper.ID(fixtures.WebhookCodebasicsDisabledID)})

	require.False(t, res.IsError, res.Text)
	attempts := decode(t, res.Text)["items"].([]any)
	types := make([]any, 0, len(attempts))
	for _, attempt := range attempts {
		types = append(types, attempt.(map[string]any)["eventType"])
	}
	assert.Equal(t, []any{wrapped("email.opened")}, types)
}
