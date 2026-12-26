//go:build e2e

package e2e

import (
	"encoding/json"
	"net/http"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/getsphericon/sphericon/internal/kernel/convert"

	"github.com/go-faster/jx"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/stretchr/testify/require"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/kernel/cleanup"
)

// SaveBrandKit is a person saving the Workspace's Brand kit in the app: the first save makes the
// starter Templates in its brand (ADR 0040).
func (w *Workspace) SaveBrandKit() {
	w.t.Helper()
	ctx := w.t.Context()
	_, err := w.site.SiteBrandKitSave(ctx, &siteapi.SiteSaveBrandKitInput{
		AccentColor:     "#0a7d5a",
		TextColor:       "#1d1d1f",
		BackgroundColor: "#fafafa",
		HeadingFont:     "Georgia, serif",
		BodyFont:        "Verdana, sans-serif",
		ButtonTextColor: "#ffffff",
		ButtonRadius:    8,
		Footer: []siteapi.EmailBlock{{
			"type":    jx.Raw(`"paragraph"`),
			"content": jx.Raw(`[{"type":"text","text":"E2E Inc, 1 Test Street","styles":{}}]`),
		}},
	}, siteapi.SiteBrandKitSaveParams{WorkspaceID: w.workspaceID})
	require.NoError(w.t, err, "save the Brand kit")
}

// StarterWelcomeName is the name of the welcome starter Template in the instance's locale, English.
const StarterWelcomeName = "Welcome"

// agentScopes are what an agent that only drafts holds: no send scope and no mcp:send.
var agentScopes = []siteapi.APITokenScope{
	siteapi.APITokenScopeTemplatesRead, siteapi.APITokenScopeTemplatesWrite,
	siteapi.APITokenScopeBroadcastsRead, siteapi.APITokenScopeBroadcastsWrite,
}

// Agent is an AI agent connected to the Workspace over MCP with a token that can draft but not
// send. Every step is a tool call, over the real listener.
type Agent struct {
	w       *Workspace
	session *mcp.ClientSession
}

// Agent connects an agent over MCP with its own authoring-only token, which the owner creates in
// the app's settings.
func (w *Workspace) Agent() *Agent {
	w.t.Helper()
	ctx := w.t.Context()
	minted, err := w.site.SiteTokensCreate(ctx, &siteapi.SiteCreateTokenInput{Name: "e2e agent", Scopes: agentScopes},
		siteapi.SiteTokensCreateParams{WorkspaceID: w.workspaceID})
	require.NoError(w.t, err, "create the agent's token")

	transport := &mcp.StreamableClientTransport{
		Endpoint:             w.env.BaseURL + "/mcp",
		HTTPClient:           &http.Client{Transport: bearerTransport{token: minted.Token}},
		DisableStandaloneSSE: true,
		MaxRetries:           -1,
	}
	session, err := mcp.NewClient(&mcp.Implementation{Name: "e2e-agent", Version: "0"}, nil).Connect(ctx, transport, nil)
	require.NoError(w.t, err, "connect the agent over MCP")
	w.t.Cleanup(func() { cleanup.Report("close the MCP session", session.Close()) })
	return &Agent{w: w, session: session}
}

type bearerTransport struct{ token string }

func (b bearerTransport) RoundTrip(r *http.Request) (*http.Response, error) {
	r = r.Clone(r.Context())
	r.Header.Set("Authorization", "Bearer "+b.token)
	return http.DefaultTransport.RoundTrip(r)
}

// Tools lists the tool names the agent is offered.
func (a *Agent) Tools() []string {
	a.w.t.Helper()
	list, err := a.session.ListTools(a.w.t.Context(), nil)
	require.NoError(a.w.t, err)
	names := make([]string, 0, len(list.Tools))
	for _, tool := range list.Tools {
		names = append(names, tool.Name)
	}
	return names
}

// call runs a tool and returns its result: the JSON object on success, the error text otherwise.
func (a *Agent) call(name string, args map[string]any) (result map[string]any, errText string) {
	a.w.t.Helper()
	res, err := a.session.CallTool(a.w.t.Context(), &mcp.CallToolParams{Name: name, Arguments: args})
	require.NoError(a.w.t, err, name)
	types := make([]reflect.Type, 0, len(res.Content))
	for _, part := range res.Content {
		types = append(types, reflect.TypeOf(part))
	}
	require.Equal(a.w.t, []reflect.Type{reflect.TypeFor[*mcp.TextContent]()}, types, name)
	tc, ok := res.Content[0].(*mcp.TextContent)
	require.True(a.w.t, ok, name)
	if res.IsError {
		return nil, tc.Text
	}
	var out map[string]any
	require.NoError(a.w.t, json.Unmarshal([]byte(tc.Text), &out), "%s: %s", name, tc.Text)
	return out, ""
}

func (a *Agent) mustCall(name string, args map[string]any) map[string]any {
	a.w.t.Helper()
	out, failure := a.call(name, args)
	require.Empty(a.w.t, failure, name)
	return out
}

// Draft is the message an agent is writing: a subject, the message's style and its document of
// Email blocks (ADR 0218).
type Draft struct {
	Subject string
	Style   any
	Doc     []any
}

// CopyStarter copies the starter Template of that name: the agent reads the Brand kit and the
// schema, finds the Template in the list, reads it with its style and document and writes a new
// Template from them, as there is no server-side copy.
func (a *Agent) CopyStarter(name string) Draft {
	a.w.t.Helper()
	a.mustCall("brand_get", map[string]any{})
	a.mustCall("email_schema", map[string]any{})

	list := a.mustCall("templates_list", map[string]any{})
	var id string
	items, isList := list["items"].([]any)
	require.True(a.w.t, isList, "templates_list returns its items")
	for _, item := range items {
		tpl, isTemplate := item.(map[string]any)
		require.True(a.w.t, isTemplate, "a listed Template is an object")
		if tpl["name"] == name {
			id = jsonID(tpl["id"])
		}
	}
	require.NotEmpty(a.w.t, id, "the starter Template %q is listed", name)

	// Message content reaches an agent wrapped as data (ADR 0132): it writes back the value inside.
	tpl := a.mustCall("templates_get", map[string]any{"templateId": id})
	doc, isDoc := a.untrusted(tpl, "doc").([]any)
	require.True(a.w.t, isDoc, "the starter Template carries its document of Email blocks")
	copied := a.mustCall("templates_create", map[string]any{
		"name": name + " (copy)", "purpose": tpl["purpose"], "subject": a.untrusted(tpl, "subject"), "style": tpl["style"], "doc": doc,
	})
	subject, isSubject := a.untrusted(copied, "subject").(string)
	require.True(a.w.t, isSubject, "the copy carries its subject")
	copiedDoc, isCopiedDoc := a.untrusted(copied, "doc").([]any)
	require.True(a.w.t, isCopiedDoc, "the copy carries its document")
	return Draft{Subject: subject, Style: copied["style"], Doc: copiedDoc}
}

// untrusted reads the value a tool result wraps under key as {"untrusted_data": value}.
func (a *Agent) untrusted(result map[string]any, key string) any {
	a.w.t.Helper()
	wrapper, isWrapper := result[key].(map[string]any)
	require.True(a.w.t, isWrapper, "%s arrives wrapped as data", key)
	value, isWrapped := wrapper["untrusted_data"]
	require.True(a.w.t, isWrapped, "%s arrives wrapped as data", key)
	return value
}

// Edit replaces text in the draft's document: the first text node that contains old.
func (d *Draft) Edit(old, replacement string) bool {
	return replaceText(map[string]any{"content": d.Doc}, old, replacement)
}

func replaceText(node map[string]any, old, replacement string) bool {
	if s, hasText := node["text"].(string); hasText && strings.Contains(s, old) {
		node["text"] = strings.Replace(s, old, replacement, 1)
		return true
	}
	children, _ := node["content"].([]any)
	for _, c := range children {
		if child, isNode := c.(map[string]any); isNode && replaceText(child, old, replacement) {
			return true
		}
	}
	return false
}

// Lint is the codes of what email_lint_reports_create found in the draft.
type Lint struct {
	Errors   []string
	Warnings []string
}

// Lint runs email_lint_reports_create over the draft.
func (a *Agent) Lint(d Draft) Lint {
	a.w.t.Helper()
	out := a.mustCall("email_lint_reports_create", map[string]any{"subject": d.Subject, "style": d.Style, "doc": d.Doc})
	return Lint{Errors: codesOf(a.w.t, out["errors"]), Warnings: codesOf(a.w.t, out["warnings"])}
}

func codesOf(tb testing.TB, v any) []string {
	tb.Helper()
	findings, isList := v.([]any)
	require.True(tb, isList, "the findings are a list")
	codes := make([]string, 0, len(findings))
	for _, f := range findings {
		finding, isFinding := f.(map[string]any)
		require.True(tb, isFinding, "a finding is an object")
		code, isCode := finding["code"].(string)
		require.True(tb, isCode, "a finding carries its code")
		codes = append(codes, code)
	}
	return codes
}

// SaveBroadcast writes the draft as an email Broadcast, its subject, style and document of Email
// blocks, from the Workspace's sender and returns its id. It is a draft: sending is a person's
// activation.
func (a *Agent) SaveBroadcast(d Draft) externalapi.EntityID {
	a.w.t.Helper()
	out := a.mustCall("email_broadcasts_create", map[string]any{
		// The audience is chosen later (ADR 0202): the person's activation sets it.
		"name":      "e2e agent draft " + uniq(),
		"fromEmail": a.w.FromEmail,
		"variants": []any{map[string]any{
			"channel": "email", "subject": d.Subject, "style": d.Style, "doc": d.Doc, "fromName": a.w.FromName,
		}},
	})
	require.Equal(a.w.t, "draft", out["sendState"])
	id, err := strconv.ParseInt(jsonID(out["id"]), 10, 64)
	require.NoError(a.w.t, err)
	return convert.ID[externalapi.EntityID](id)
}

// TrySchedule tries to schedule the Broadcast and returns why the tool refused, or "" when it ran.
func (a *Agent) TrySchedule(id externalapi.EntityID) string {
	a.w.t.Helper()
	_, failure := a.call("email_broadcasts_schedule", map[string]any{"broadcastId": jsonID(string(id)), "schedule": map[string]any{kindKey: "moment", "at": "2099-01-01T00:00:00Z"}})
	return failure
}

// CanSend reports whether the agent is offered any send-class tool.
func (a *Agent) CanSend() bool {
	return slices.ContainsFunc(a.Tools(), func(name string) bool {
		return slices.Contains([]string{"emails_send", "email_broadcasts_schedule", "email_broadcasts_unschedule", "sms_broadcasts_schedule", "sms_broadcasts_unschedule", "telegram_broadcasts_schedule", "telegram_broadcasts_unschedule", "automations_publish", "rules_publish"}, name)
	})
}

// jsonID renders an id from a JSON result (a number or a string) as the string a path takes.
func jsonID(v any) string {
	switch id := v.(type) {
	case float64:
		return strconv.FormatInt(int64(id), 10)
	case string:
		return id
	}
	return ""
}
