package mcpserver_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/credentials"
	"github.com/getsphericon/sphericon/internal/kernel/fieldname"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/holdreason"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendstate"
)

type toolReply struct {
	IsError bool
	Text    string
}

func call(t *testing.T, s *mcp.ClientSession, name string, args map[string]any) toolReply {
	t.Helper()
	res, err := s.CallTool(t.Context(), &mcp.CallToolParams{Name: name, Arguments: args})
	require.NoError(t, err)
	var content *mcp.TextContent
	for _, part := range res.Content {
		if text, ok := part.(*mcp.TextContent); ok {
			content = text
			break
		}
	}
	require.NotNil(t, content, "%s returned no text", name)
	require.Equal(t, []mcp.Content{content}, res.Content, name)
	return toolReply{IsError: res.IsError, Text: content.Text}
}

func fieldValues(items []map[string]any, field string) []any {
	return lo.Map(items, func(item map[string]any, _ int) any { return item[field] })
}

func TestMCPRequiresBearerToken(t *testing.T) {
	env := testhelper.Setup(t)
	body := `{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-06-18","capabilities":{},"clientInfo":{"name":"x","version":"0"}}}`

	for name, auth := range map[string][]string{
		"missing":   nil,
		"malformed": {"Bearer nonsense"},
		"unknown":   {"Bearer omtk_deadbeef_invalidsecret"},
	} {
		t.Run(name, func(t *testing.T) {
			req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, testhelper.MCPEndpoint, strings.NewReader(body))
			req.Header.Set("Content-Type", "application/json")
			req.Header.Set("Accept", "application/json, text/event-stream")
			req.Header["Authorization"] = auth
			rec := env.Serve(req)
			assert.Equal(t, http.StatusUnauthorized, rec.Code)
		})
	}
}

// Independent literal: the /api operations that are not x-mcp hidden, by sphericon name.
// Token management is hidden. The send-class tools (ADR 0016, "Send is a second
// lock") are listed only for a token that also carries mcp:send.
var (
	readTools = []string{
		"integration_whatsapp_list_templates",
		"ad_links_get", "ad_spend_list", "ad_spend_loads_list", "analytics_campaigns_list", "analytics_overview_get", "attention_get", "automations_get", "automations_list", "automations_path_preview", "automations_report", "automations_review", "automations_skipped_entries_list",
		"brand_get", "broadcast_series_list", "email_broadcast_series_get", "email_broadcast_series_list_occurrences", "email_broadcast_series_review", "sms_broadcast_series_get", "sms_broadcast_series_list_occurrences", "sms_broadcast_series_review", "telegram_broadcast_series_get", "telegram_broadcast_series_list_occurrences", "telegram_broadcast_series_review", "whatsapp_broadcast_series_get", "whatsapp_broadcast_series_list_occurrences", "whatsapp_broadcast_series_review",
		"broadcasts_list", "email_broadcasts_get", "email_broadcasts_get_segment", "email_broadcasts_report", "email_broadcasts_review", "sms_broadcasts_get", "sms_broadcasts_get_segment", "sms_broadcasts_report", "sms_broadcasts_review", "telegram_broadcasts_get", "telegram_broadcasts_get_segment", "telegram_broadcasts_report", "telegram_broadcasts_review", "whatsapp_broadcasts_get", "whatsapp_broadcasts_get_segment", "whatsapp_broadcasts_report", "whatsapp_broadcasts_review",
		"connections_create_check", "connections_dependencies", "connections_get", "stream_imports_create_preview", "stream_imports_get", "stream_imports_list_sync_runs", "warehouse_feeds_get", "warehouse_feeds_list_sync_runs", "ad_spend_readings_get", "ad_spend_readings_list_sync_runs", "connections_list", "connections_list_topic_subscriptions", "connections_sender_options",
		"captured_messages_get", "captured_messages_list", "confirmations_get", "confirmations_list", "contact_consents_get", "contacts_get", "contacts_list", "custom_fields_get", "custom_fields_list", "custom_fields_unread_count",
		"email_schema", "engagement_tracking_get", "engagement_tracking_list", "enrollments_get", "enrollments_list", "enrollments_timeline", "events_actions_list", "events_get", "events_list", "events_properties_list",
		"images_get", "images_list", "integrations_get", "integrations_list", "providers_list", "messages_get", "messages_list", "messages_list_for_contact", "rule_firings_list", "rules_get", "rules_list", "rules_review",
		"segment_uses_list", "segment_versions_get", "segment_versions_list", "segments_get", "segments_list", "sending_domains_get", "sending_domains_list", "sending_domains_rates",
		"business_event_deliveries_get", "business_event_deliveries_list",
		"suppressions_get", "suppressions_list", "tags_list", "tags_list_for_contact", "templates_get", "templates_list", "topics_get", "topics_list", "tracking_domains_get", "tracking_domains_list",
		"unsubscribes_get", "unsubscribes_list", "webhooks_get", "webhooks_list", "webhook_attempts_get", "webhook_attempts_list", "workspace_results_get", "workspace_results_list", "workspace_results_suggestions", "me_get", "workspace_control_group_report", "workspace_get", "workspace_sending_rules",
		"http_step_previews_create", "contact_data_exports_create", "destination_lookups_create", "contact_lookups_create", "privacy_data_exports_create", "email_lint_reports_create", "firing_previews_create", "segments_preview",
	}
	createTools = []string{
		"automations_create", "email_broadcasts_create", "email_broadcasts_test_send", "integration_whatsapp_test_send", "sms_broadcasts_create", "sms_broadcasts_test_send", "telegram_broadcasts_create", "whatsapp_broadcasts_create", "confirmations_create", "contacts_create",
		"email_broadcast_series_create", "sms_broadcast_series_create", "telegram_broadcast_series_create", "whatsapp_broadcast_series_create",
		"connections_create", "events_record", "integrations_create", "rules_create", "segments_create", "sending_domains_create",
		"suppressions_create", "tags_apply", "telegram_start_links_issue", "templates_create", "topics_create", "tracking_domains_create", "unsubscribes_create", "webhooks_create", "whatsapp_start_links_issue", "webhooks_create_test_delivery", "workspace_results_create",
	}
	changeViaPost = []string{
		"email_broadcast_series_archive", "email_broadcast_series_deactivate", "email_broadcast_series_revert", "email_broadcast_series_unarchive", "sms_broadcast_series_archive", "sms_broadcast_series_deactivate", "sms_broadcast_series_revert", "sms_broadcast_series_unarchive", "telegram_broadcast_series_archive", "telegram_broadcast_series_deactivate", "telegram_broadcast_series_revert", "telegram_broadcast_series_unarchive", "whatsapp_broadcast_series_archive", "whatsapp_broadcast_series_deactivate", "whatsapp_broadcast_series_revert", "whatsapp_broadcast_series_unarchive",
		"automations_archive", "automations_deactivate", "automations_revert", "automations_unarchive",
		"email_broadcasts_archive", "email_broadcasts_cancel", "email_broadcasts_pick_winner", "email_broadcasts_unarchive", "sms_broadcasts_archive", "sms_broadcasts_cancel", "sms_broadcasts_pick_winner", "sms_broadcasts_unarchive", "telegram_broadcasts_archive", "telegram_broadcasts_cancel", "telegram_broadcasts_pick_winner", "telegram_broadcasts_unarchive", "whatsapp_broadcasts_archive", "whatsapp_broadcasts_cancel", "whatsapp_broadcasts_pick_winner", "whatsapp_broadcasts_unarchive", "privacy_erasures_create", "ad_spend_upsert_batch", "contacts_upsert_batch", "engagement_tracking_grants_create", "engagement_tracking_refusals_create",
		"connections_pause", "connections_resume", "stream_imports_start", "stream_imports_pause", "stream_imports_resume",
		"warehouse_feeds_turn_on", "warehouse_feeds_load", "warehouse_feeds_pause", "warehouse_feeds_resume", "warehouse_feeds_start_over", "warehouse_feeds_turn_off",
		"ad_spend_readings_turn_on", "ad_spend_readings_settle_overlap", "ad_spend_readings_read", "ad_spend_readings_turn_off", "ad_spend_loads_undo",
		"rules_deactivate", "rules_revert", "segments_archive", "segments_unarchive", "sending_domains_verify", "business_event_deliveries_retry",
		"topics_archive", "topics_unarchive", "tracking_domains_verify", "webhook_redeliveries_create", "workspace_results_reorder",
	}
	// An update is a PATCH (ADR 0222): not idempotent as HTTP defines it.
	changeViaPatch = []string{
		"email_broadcast_series_update", "sms_broadcast_series_update", "telegram_broadcast_series_update", "whatsapp_broadcast_series_update",
		"automations_update", "email_broadcasts_update", "sms_broadcasts_update", "telegram_broadcasts_update", "whatsapp_broadcasts_update", "connections_update", "stream_imports_update", "warehouse_feeds_update", "connections_update_topic_subscription", "contacts_update", "custom_fields_update", "integrations_update",
		"rules_update", "segments_update", "sending_domains_update", "templates_update", "topics_update", "webhooks_update", "workspace_results_update",
	}
	// A PUT replaces and repeats: idempotent as HTTP defines it.
	changeViaPut = []string{"email_broadcasts_set_segment", "sms_broadcasts_set_segment", "telegram_broadcasts_set_segment", "whatsapp_broadcasts_set_segment"}
	removeTools  = []string{
		"ad_spend_delete", "email_broadcasts_delete_segment", "sms_broadcasts_delete_segment", "telegram_broadcasts_delete_segment", "whatsapp_broadcasts_delete_segment", "captured_messages_delete", "connections_delete", "connections_delete_authorization", "contacts_delete", "integrations_delete", "rules_delete",
		"sending_domains_delete", "tags_delete", "tags_remove", "templates_delete", "visitors_delete", "webhooks_delete", "workspace_results_delete",
	}
	authoringTools = slices.Concat(readTools, createTools, changeViaPost, changeViaPatch, changeViaPut, removeTools)
	sendTools      = []string{"emails_send", "contacts_confirmation_request", "email_broadcasts_schedule", "email_broadcasts_unschedule", "sms_broadcasts_schedule", "sms_broadcasts_unschedule", "telegram_broadcasts_schedule", "telegram_broadcasts_unschedule", "whatsapp_broadcasts_schedule", "whatsapp_broadcasts_unschedule", "automations_publish", "rules_publish",
		"email_broadcast_series_publish", "sms_broadcast_series_publish", "telegram_broadcast_series_publish", "whatsapp_broadcast_series_publish"}
)

func listedTools(t *testing.T, s *mcp.ClientSession) map[string]*mcp.Tool {
	t.Helper()
	list, err := s.ListTools(t.Context(), nil)
	require.NoError(t, err)
	got := map[string]*mcp.Tool{}
	for _, tool := range list.Tools {
		got[tool.Name] = tool
	}
	return got
}

func toolNames(got map[string]*mcp.Tool) []string {
	names := make([]string, 0, len(got))
	for n := range got {
		names = append(names, n)
	}
	return names
}

// A token lists the tools it may call and no other (ADR 0016): with contacts:read alone, the reads of
// Contacts and the reads that need no scope.
func TestMCPListsTheToolsTheTokenMayCall(t *testing.T) {
	env := testhelper.Setup(t)

	reader := listedTools(t, env.MCPClient(t, env.ScopedBearer(t, apitokens.ScopeContactsRead)))

	assert.ElementsMatch(t, []string{
		"confirmations_get", "confirmations_list", "contact_consents_get", "contacts_get", "contacts_list", "destination_lookups_create", "contact_lookups_create",
		"engagement_tracking_get", "engagement_tracking_list", "suppressions_get", "suppressions_list", "tags_list", "tags_list_for_contact",
		"unsubscribes_get", "unsubscribes_list",
		"me_get", "workspace_control_group_report", "workspace_get", "workspace_sending_rules",
	}, toolNames(reader))
}

func TestMCPSendToolsAreListedOnlyWithMCPSend(t *testing.T) {
	env := testhelper.Setup(t)

	// The send scopes alone do not list them: mcp:send is the second lock.
	apiOnly := listedTools(t, env.MCPClient(t, env.ScopedBearer(t, apitokens.ScopeEmailsSend, apitokens.ScopeBroadcastsSend)))
	apiOnlySends := lo.Intersect(toolNames(apiOnly), sendTools)
	assert.Empty(t, apiOnlySends)

	// mcp:send alone lists none either: the /api scope is the first.
	lockOnly := listedTools(t, env.MCPClient(t, env.ScopedBearer(t, apitokens.ScopeMcpSend)))
	lockOnlySends := lo.Intersect(toolNames(lockOnly), sendTools)
	assert.Empty(t, lockOnlySends)

	both := listedTools(t, env.MCPClient(t, env.ScopedBearer(t, apitokens.ScopeMcpSend, apitokens.ScopeBroadcastsSend)))
	bothSends := lo.Intersect(toolNames(both), sendTools)
	assert.ElementsMatch(t, []string{
		"email_broadcasts_schedule", "email_broadcasts_unschedule", "sms_broadcasts_schedule", "sms_broadcasts_unschedule",
		"telegram_broadcasts_schedule", "telegram_broadcasts_unschedule", "whatsapp_broadcasts_schedule", "whatsapp_broadcasts_unschedule",
		"email_broadcast_series_publish", "sms_broadcast_series_publish", "telegram_broadcast_series_publish", "whatsapp_broadcast_series_publish",
	}, bothSends)
}

// The refusal of marketing email armed without a postal address reaches an agent over MCP with
// its code (ADR 0156), so it asks a person to set the address instead of retrying.
func TestMCPScheduleWithoutAPostalAddressIsRefusedWithItsCode(t *testing.T) {
	env := testhelper.Setup(t)
	args := map[string]any{"broadcastId": testhelper.ID(fixtures.BroadcastPostlessDraftID), "schedule": map[string]any{"kind": "moment", "at": "2099-01-01T00:00:00Z"}, "ifMatch": testhelper.ETag(env.BroadcastRevision(t.Context(), t, fixtures.BroadcastPostlessDraftID))}
	s := env.MCPClient(t, env.ScopedBearerFor(t, fixtures.PostlessID, apitokens.ScopeMcpSend, apitokens.ScopeBroadcastsRead, apitokens.ScopeBroadcastsSend))

	res := call(t, s, "email_broadcasts_schedule", args)

	require.True(t, res.IsError)
	answer := res.Text
	assert.Contains(t, answer, "postal_address_required")
	status := env.Unscoped.Broadcast.GetX(t.Context(), fixtures.BroadcastPostlessDraftID).SendState
	assert.Equal(t, sendstate.Draft, status)
}

// The schedule an agent sends is the union of the contract, and the Broadcast answers as it
// was armed: "10:00 on 21 November wherever they are" is one call (ADR 0157).
func TestMCPScheduleByALocalTimeRoundTrips(t *testing.T) {
	now := time.Date(2026, time.November, 10, 12, 0, 0, 0, time.UTC)
	env := testhelper.Setup(t, testhelper.WithClock(func() time.Time { return now }))
	id := testhelper.ID(fixtures.BroadcastDraftID)
	s := env.MCPClient(t, env.ScopedBearer(t, apitokens.ScopeMcpSend, apitokens.ScopeBroadcastsRead, apitokens.ScopeBroadcastsSend))

	res := call(t, s, "email_broadcasts_schedule", map[string]any{"broadcastId": id, "ifMatch": testhelper.ETag(env.BroadcastRevision(t.Context(), t, fixtures.BroadcastDraftID)),
		"schedule": map[string]any{"kind": "localTime", "date": "2026-11-21", "time": "10:00"}})
	require.False(t, res.IsError, res.Text)

	var got struct {
		Schedule map[string]any `json:"schedule"`
	}
	require.NoError(t, json.Unmarshal([]byte(res.Text), &got))
	assert.Equal(t, map[string]any{"kind": "localTime", "date": "2026-11-21", "time": "10:00", "startsAt": "2026-11-20T20:00:00Z", "endsAt": "2026-11-21T22:00:00Z"}, got.Schedule)
}

func TestMCPSendToolCallIsRefusedWithoutMCPSend(t *testing.T) {
	env := testhelper.Setup(t)
	// Schedule names the revision the caller read, as `ifMatch` (ADR 0222).
	args := map[string]any{"broadcastId": testhelper.ID(fixtures.BroadcastDraftID), "schedule": map[string]any{"kind": "moment", "at": "2099-01-01T00:00:00Z"}, "ifMatch": testhelper.ETag(env.BroadcastRevision(t.Context(), t, fixtures.BroadcastDraftID))}

	// Direct call, though the token has the /api scope: refused by the MCP lock.
	s := env.MCPClient(t, env.ScopedBearer(t, apitokens.ScopeBroadcastsSend))
	res := call(t, s, "email_broadcasts_schedule", args)
	require.True(t, res.IsError)
	assert.Contains(t, res.Text, "mcp:send")
	b, err := env.Unscoped.Broadcast.Get(t.Context(), fixtures.BroadcastDraftID)
	require.NoError(t, err)
	assert.Equal(t, sendstate.Draft, b.SendState, "the refused call changed nothing")

	// mcp:send without the /api scope: passes the MCP lock, refused by /api.
	s = env.MCPClient(t, env.ScopedBearer(t, apitokens.ScopeMcpSend))
	res = call(t, s, "email_broadcasts_schedule", args)
	require.True(t, res.IsError)
	assert.Contains(t, res.Text, "HTTP 403 Forbidden")
	assert.Contains(t, res.Text, "broadcasts:send")

	// Both: the broadcast is scheduled.
	s = env.MCPClient(t, env.ScopedBearer(t, apitokens.ScopeMcpSend, apitokens.ScopeBroadcastsRead, apitokens.ScopeBroadcastsSend))
	res = call(t, s, "email_broadcasts_schedule", args)
	require.False(t, res.IsError, res.Text)
	b, err = env.Unscoped.Broadcast.Get(t.Context(), fixtures.BroadcastDraftID)
	require.NoError(t, err)
	assert.Equal(t, sendstate.Scheduled, b.SendState)

	res = call(t, s, "email_broadcasts_unschedule", map[string]any{"broadcastId": testhelper.ID(fixtures.BroadcastDraftID)})
	require.False(t, res.IsError, res.Text)
	b, err = env.Unscoped.Broadcast.Get(t.Context(), fixtures.BroadcastDraftID)
	require.NoError(t, err)
	assert.Equal(t, sendstate.Draft, b.SendState)
}

// Schedule and Unschedule at every Channel's address are send-class over MCP too (ADR 0344): the send
// scope alone is refused by the MCP lock, and nothing changes.
func TestMCPChannelScheduleToolsAreRefusedWithoutMCPSend(t *testing.T) {
	env := testhelper.Setup(t)
	s := env.MCPClient(t, env.ScopedBearer(t, apitokens.ScopeBroadcastsSend))
	args := map[string]any{"broadcastId": testhelper.ID(fixtures.BroadcastDraftID), "schedule": map[string]any{"kind": "moment", "at": "2099-01-01T00:00:00Z"}, "ifMatch": testhelper.ETag(env.BroadcastRevision(t.Context(), t, fixtures.BroadcastDraftID))}

	for _, channelValue := range externalapi.BroadcastChannel("").AllValues() {
		channel := string(channelValue)
		for _, tool := range []string{"schedule", "unschedule"} {
			res := call(t, s, channel+"_broadcasts_"+tool, args)
			require.True(t, res.IsError, channel+tool)
			assert.Contains(t, res.Text, "mcp:send")
		}
	}
	b, err := env.Unscoped.Broadcast.Get(t.Context(), fixtures.BroadcastDraftID)
	require.NoError(t, err)
	assert.Equal(t, sendstate.Draft, b.SendState)
}

// Publishing an Automation or a Rule is send-class (ADR 0065): the publish scope alone is refused
// by the MCP lock, and with mcp:send it runs. Deactivating is authoring: the write scope is enough.
func TestMCPPublishNeedsMCPSendAndDeactivateDoesNot(t *testing.T) {
	env := testhelper.Setup(t)
	automationID := map[string]any{"automationId": testhelper.ID(fixtures.AutomationWinBackID)}
	ruleID := map[string]any{"ruleId": testhelper.ID(fixtures.RuleInactiveID)}
	// Publish names the revision the caller read (ADR 0119).
	publishAutomation := map[string]any{"automationId": automationID["automationId"], "ifMatch": testhelper.ETag(env.AutomationRevision(t.Context(), t, fixtures.AutomationWinBackID))}
	publishRule := map[string]any{"ruleId": ruleID["ruleId"], "ifMatch": testhelper.ETag(env.RuleRevision(t.Context(), t, fixtures.RuleInactiveID))}

	publishOnly := env.MCPClient(t, env.ScopedBearer(t, apitokens.ScopeAutomationsRead, apitokens.ScopeAutomationsPublish))
	refusedAutomation := call(t, publishOnly, "automations_publish", publishAutomation)
	refusedRule := call(t, publishOnly, "rules_publish", publishRule)
	unchanged := call(t, publishOnly, "automations_get", automationID).Text
	assert.True(t, refusedAutomation.IsError)
	assert.Contains(t, refusedAutomation.Text, "mcp:send")
	assert.True(t, refusedRule.IsError)
	assert.Contains(t, refusedRule.Text, "mcp:send")
	assert.Contains(t, unchanged, `"activityState":"inactive"`, "the refused call changed nothing")

	publisher := env.MCPClient(t, env.ScopedBearer(t, apitokens.ScopeAutomationsRead, apitokens.ScopeAutomationsPublish, apitokens.ScopeMcpSend))
	publishedAutomation := call(t, publisher, "automations_publish", publishAutomation)
	publishedRule := call(t, publisher, "rules_publish", publishRule)
	require.False(t, publishedAutomation.IsError, publishedAutomation.Text)
	require.False(t, publishedRule.IsError, publishedRule.Text)
	assert.Contains(t, publishedAutomation.Text, `"activityState":"active"`)
	assert.Contains(t, publishedRule.Text, `"activityState":"active"`)

	author := env.MCPClient(t, env.ScopedBearer(t, apitokens.ScopeAutomationsWrite))
	deactivatedAutomation := call(t, author, "automations_deactivate", automationID)
	deactivatedRule := call(t, author, "rules_deactivate", ruleID)
	require.False(t, deactivatedAutomation.IsError, deactivatedAutomation.Text)
	require.False(t, deactivatedRule.IsError, deactivatedRule.Text)
	assert.Contains(t, deactivatedAutomation.Text, `"activityState":"inactive"`)
	assert.Contains(t, deactivatedRule.Text, `"activityState":"inactive"`)
}

// Cancelling a sending Broadcast only narrows reach (ADR 0150): an Agent connection that cannot send sees
// the tool and stops the send with the write scope alone, and learns how many were left unsent.
func TestMCPCancelNeedsNoMCPSend(t *testing.T) {
	env := testhelper.Setup(t)
	author := env.MCPClient(t, env.ScopedBearer(t, apitokens.ScopeBroadcastsWrite))
	listed := listedTools(t, author)

	res := call(t, author, "email_broadcasts_cancel", map[string]any{"broadcastId": testhelper.ID(fixtures.BroadcastSendingID)})

	assert.Contains(t, toolNames(listed), "email_broadcasts_cancel")
	require.False(t, res.IsError, res.Text)
	assert.Contains(t, res.Text, `"sendState":"cancelled"`)
	assert.Contains(t, res.Text, `"unsent":0`)
	status := env.Unscoped.Broadcast.GetX(t.Context(), fixtures.BroadcastSendingID).SendState
	assert.Equal(t, sendstate.Cancelled, status)
}

// A Broadcast held for its bounces shows its reason over MCP and is cancelled there, and no tool continues
// it: the decision rests on knowing the list, so it is a person's, in the frontend (ADR 0269).
func TestMCPShowsAHoldForBouncesAndCancelsItButCannotContinueIt(t *testing.T) {
	env := testhelper.Setup(t)
	// test writes: the hold is the state the check leaves, whose own tests are the Broadcasts module's
	env.Unscoped.Broadcast.UpdateOneID(fixtures.BroadcastSendingID).SetHoldReason(holdreason.HighBounces).ExecX(t.Context())
	agent := env.MCPClient(t, env.ScopedBearer(t, apitokens.ScopeBroadcastsWrite, apitokens.ScopeBroadcastsRead))

	shown := call(t, agent, "email_broadcasts_report", map[string]any{"broadcastId": testhelper.ID(fixtures.BroadcastSendingID)})
	cancelled := call(t, agent, "email_broadcasts_cancel", map[string]any{"broadcastId": testhelper.ID(fixtures.BroadcastSendingID)})

	require.False(t, shown.IsError, shown.Text)
	assert.Contains(t, shown.Text, `"holdReason":"high_bounces"`)
	require.False(t, cancelled.IsError, cancelled.Text)
	assert.Contains(t, cancelled.Text, `"sendState":"cancelled"`)
	for _, name := range toolNames(listedTools(t, agent)) {
		assert.NotContains(t, name, "continue", "no tool continues a held Broadcast")
	}
}

func TestMCPShowsAnSMSContentHoldAndCancelsItButCannotContinueIt(t *testing.T) {
	env := testhelper.Setup(t)
	id := int64(fixtures.BroadcastSmsContentHoldExactShareID)
	// test writes: the SMS worker suite exercises the Hold decision; the MCP calls exercise this committed state.
	env.Unscoped.Broadcast.UpdateOneID(id).SetHoldReason(holdreason.ContentRefused).ExecX(t.Context())
	token := env.ScopedBearerFor(t, fixtures.SmsContentHoldID, apitokens.ScopeBroadcastsWrite, apitokens.ScopeBroadcastsRead)
	agent := env.MCPClient(t, token)
	params := map[string]any{"broadcastId": testhelper.ID(id)}

	shown := call(t, agent, "sms_broadcasts_report", params)
	require.False(t, shown.IsError, shown.Text)
	assert.Contains(t, shown.Text, `"holdReason":"content_refused"`)
	tools := toolNames(listedTools(t, agent))
	assert.NotContains(t, tools, "broadcasts_continue")

	cancelled := call(t, agent, "sms_broadcasts_cancel", params)
	require.False(t, cancelled.IsError, cancelled.Text)
	assert.Contains(t, cancelled.Text, `"sendState":"cancelled"`)
	assert.Contains(t, cancelled.Text, `"unsent":3`)
}

// Rotating an Integration's hook key is hidden from agents: the new URL is a secret an
// agent should not be handed.
func TestMCPKeyRotationIsHidden(t *testing.T) {
	env := testhelper.Setup(t)
	got := listedTools(t, env.MCPClient(t, env.ScopedBearer(t, apitokens.Scopes...)))

	for _, name := range toolNames(got) {
		assert.NotContains(t, name, "integration_key_rotations")
	}
}

// Rotating a Webhook endpoint's signing secret is hidden from agents: the new secret is shown once and
// an agent never handles one (ADR 0345), even with the scope that rotates it.
func TestMCPWebhookSecretRotationIsHidden(t *testing.T) {
	env := testhelper.Setup(t)
	got := toolNames(listedTools(t, env.MCPClient(t, env.ScopedBearer(t, apitokens.ScopeWebhooksRotate))))

	for _, name := range got {
		assert.NotContains(t, name, "secret_rotations")
	}
}

// Sending a kept Webhook delivery again is a tool of an agent with the webhooks:write scope (ADR 0345):
// a token without it is not shown the tool, and /api refuses its direct call.
func TestMCPWebhookRedeliveryNeedsTheWriteScope(t *testing.T) {
	env := testhelper.Setup(t)
	args := map[string]any{"webhookId": testhelper.ID(fixtures.WebhookCodebasicsID), "deliveryId": "msg_1"}

	reader := env.MCPClient(t, env.ScopedBearer(t, apitokens.ScopeWebhooksRead))
	readers := listedTools(t, reader)
	assert.NotContains(t, readers, "webhook_redeliveries_create")
	refused := call(t, reader, "webhook_redeliveries_create", args)
	require.True(t, refused.IsError)
	assert.Contains(t, refused.Text, "HTTP 403 Forbidden")
	assert.Contains(t, refused.Text, "webhooks:write")

	writer := env.MCPClient(t, env.ScopedBearer(t, apitokens.ScopeWebhooksWrite))
	writers := listedTools(t, writer)
	assert.Contains(t, writers, "webhook_redeliveries_create")
	accepted := call(t, writer, "webhook_redeliveries_create", args)
	require.False(t, accepted.IsError, accepted.Text)
}

// Captured messages can be listed, read and deleted one by one by an agent, but wiping all of
// them in one call needs a person (ADR 0058).
func TestMCPCapturedMessagesHideDeleteAll(t *testing.T) {
	env := testhelper.Setup(t)
	got := toolNames(listedTools(t, env.MCPClient(t, env.ScopedBearer(t, apitokens.ScopeCapturedMessagesRead, apitokens.ScopeCapturedMessagesWrite))))

	assert.Contains(t, got, "captured_messages_list")
	assert.Contains(t, got, "captured_messages_get")
	assert.Contains(t, got, "captured_messages_delete")
	assert.NotContains(t, got, "captured_messages_delete_all")
}

func TestMCPToolsAreTheContractMinusHiddenOperations(t *testing.T) {
	env := testhelper.Setup(t)
	got := listedTools(t, env.MCPClient(t, env.ScopedBearer(t, apitokens.Scopes...)))
	names := toolNames(got)
	// tool_schema is the one tool that is no operation: it answers the schemas the list leaves out.
	wantNames := slices.Concat(authoringTools, sendTools, []string{"tool_schema"})
	assert.ElementsMatch(t, wantNames, names)

	for _, group := range []struct {
		names []string
		want  mcp.ToolAnnotations
	}{
		{readTools, mcp.ToolAnnotations{ReadOnlyHint: true, OpenWorldHint: new(false)}},
		{createTools, mcp.ToolAnnotations{DestructiveHint: new(false), OpenWorldHint: new(false)}},
		{changeViaPost, mcp.ToolAnnotations{DestructiveHint: new(true), OpenWorldHint: new(false)}},
		{changeViaPatch, mcp.ToolAnnotations{DestructiveHint: new(true), OpenWorldHint: new(false)}},
		{slices.Concat(changeViaPut, removeTools), mcp.ToolAnnotations{DestructiveHint: new(true), IdempotentHint: true, OpenWorldHint: new(false)}},
		{sendTools, mcp.ToolAnnotations{DestructiveHint: new(true), OpenWorldHint: new(true)}},
	} {
		for _, name := range group.names {
			require.Contains(t, got, name)
			annotations := got[name].Annotations
			assert.Equal(t, &group.want, annotations, name)
		}
	}

	description := got["contacts_list"].Description
	assert.NotEmpty(t, description)
}

// A client shows a tool to a person by its title, so each has one and no two share it.
func TestMCPToolsHaveTitlesOfTheirOwn(t *testing.T) {
	env := testhelper.Setup(t)
	got := listedTools(t, env.MCPClient(t, env.ScopedBearer(t, apitokens.Scopes...)))

	titles := lo.MapToSlice(got, func(_ string, tool *mcp.Tool) string { return tool.Title })

	assert.NotContains(t, titles, "")
	assert.Empty(t, lo.FindDuplicates(titles))
	schedule := got["email_broadcasts_schedule"].Title
	assert.Equal(t, "Schedule an email Broadcast", schedule)
}

// The Audit log is not an agent capability (ADR 0016, ADR 0022): even a token that
// carries audit:read gets no tool for it, and lists the reads that need no scope alone.
func TestMCPDoesNotExposeTheAuditLog(t *testing.T) {
	env := testhelper.Setup(t)
	got := listedTools(t, env.MCPClient(t, env.ScopedBearer(t, apitokens.ScopeAuditRead)))
	assert.ElementsMatch(t, []string{"me_get", "workspace_control_group_report", "workspace_get", "workspace_sending_rules"}, toolNames(got))
}

func TestMCPToolCallReturnsTheAPIResult(t *testing.T) {
	env := testhelper.Setup(t)
	s := env.MCPClient(t, env.ScopedBearer(t, apitokens.ScopeContactsRead, apitokens.ScopeContactsWrite, apitokens.ScopeContactsErase))

	res := call(t, s, "contacts_get", map[string]any{"contactId": testhelper.ID(fixtures.ContactAliceID)})
	require.False(t, res.IsError, res.Text)
	var contact map[string]any
	require.NoError(t, json.Unmarshal([]byte(res.Text), &contact))
	assert.Equal(t, fixtures.ContactAliceEmail, contact["email"], "fixture contact 1")

	// Query parameters.
	res = call(t, s, "contacts_list", map[string]any{"pageSize": 2})
	require.False(t, res.IsError, res.Text)
	var page struct {
		Items []map[string]any `json:"items"`
	}
	require.NoError(t, json.Unmarshal([]byte(res.Text), &page))
	ids := fieldValues(page.Items, "id")
	assert.Equal(t, []any{testhelper.ID(fixtures.ContactAliceID), testhelper.ID(fixtures.ContactBobID)}, ids)

	// Body fields are top-level arguments.
	res = call(t, s, "contacts_create", map[string]any{"email": "mcp-new@example.com", "firstName": "Mcp"})
	require.False(t, res.IsError, res.Text)
	var created map[string]any
	require.NoError(t, json.Unmarshal([]byte(res.Text), &created))
	assert.Equal(t, "mcp-new@example.com", created["email"])

	// Path parameter and body together; 204 carries no body.
	// An update names the ETag the caller read in ifMatch (ADR 0222).
	res = call(t, s, "contacts_update", map[string]any{"contactId": created["id"], "ifMatch": testhelper.ETag(int64(created["revision"].(float64))), "firstName": "Renamed"})
	require.False(t, res.IsError, res.Text)
	res = call(t, s, "contacts_delete", map[string]any{"contactId": created["id"]})
	require.False(t, res.IsError, res.Text)
}

// The Contact update tool takes partial arguments and a required ifMatch: a call without it is
// refused before it reaches the API, and one with a stale ETag is a 412 that changes nothing
// (ADR 0222).
func TestMCPContactsUpdateRequiresAnIfMatchThatIsNotStale(t *testing.T) {
	env := testhelper.Setup(t)
	s := env.MCPClient(t, env.ScopedBearer(t, apitokens.ScopeContactsRead, apitokens.ScopeContactsWrite))
	id := testhelper.ID(fixtures.ContactAliceID)
	tool := listedTools(t, s)["contacts_update"]
	require.NotNil(t, tool)
	schema, err := json.Marshal(tool.InputSchema)
	require.NoError(t, err)
	var input struct {
		Required []string `json:"required"`
	}
	require.NoError(t, json.Unmarshal(schema, &input))
	assert.ElementsMatch(t, []string{"contactId", "ifMatch"}, input.Required, "a patch needs no field")

	res, err := s.CallTool(t.Context(), &mcp.CallToolParams{Name: "contacts_update", Arguments: map[string]any{"contactId": id, "firstName": "Nope"}})
	refusedWithoutIfMatch := err != nil || res.IsError
	assert.True(t, refusedWithoutIfMatch, "a call without ifMatch is refused")

	read := call(t, s, "contacts_get", map[string]any{"contactId": id})
	var contact struct {
		Revision int64 `json:"revision"`
	}
	require.NoError(t, json.Unmarshal([]byte(read.Text), &contact))
	stale := testhelper.ETag(contact.Revision)
	moved := call(t, s, "contacts_update", map[string]any{"contactId": id, "ifMatch": stale, "firstName": "Alicia"})
	require.False(t, moved.IsError, moved.Text)
	refused := call(t, s, "contacts_update", map[string]any{"contactId": id, "ifMatch": stale, "firstName": "Nope"})
	assert.True(t, refused.IsError)
	assert.Contains(t, refused.Text, "412")
	assert.Contains(t, refused.Text, "revision_changed")

	got := call(t, s, "contacts_get", map[string]any{"contactId": id})
	assert.NotContains(t, got.Text, "Nope")
	assert.Contains(t, got.Text, "Alicia")
}

// A list tool that has moved to page numbers (ADR 0342) takes page and pageSize and answers items,
// totalItems and totalPages: a page of one holds one item, the totals count the whole list, and the
// tool takes no cursor or limit.
func TestMCPListToolsPageByNumber(t *testing.T) {
	env := testhelper.Setup(t)
	s := env.MCPClient(t, env.ScopedBearer(t, apitokens.ScopeContactsRead, apitokens.ScopeSegmentsRead,
		apitokens.ScopeTemplatesRead, apitokens.ScopeTopicsRead, apitokens.ScopeCapturedMessagesRead,
		apitokens.ScopeAutomationsRead, apitokens.ScopeBroadcastsRead))
	tools := listedTools(t, s)

	// The Acme Workspace is shared with other tests, which add to its lists: its tools are held to
	// the schema, and the paging is read over the SxCursor Workspace below. The versions need a Segment
	// and the Acme fixtures hold one Captured message.
	for _, name := range []string{"segment_versions_list", "captured_messages_list", "tags_list", "segments_list", "templates_list", "topics_list", "automations_list", "rules_list", "broadcasts_list"} {
		t.Run(name+" schema", func(t *testing.T) {
			assertListToolSchemaPagesByNumber(t, tools, name)
		})
	}

	// The SxCursor Workspace holds a few rows of each of the others, which no other test adds to.
	sx := env.MCPClient(t, env.ScopedBearerFor(t, fixtures.SxCursorID, apitokens.ScopeContactsRead, apitokens.ScopeCustomFieldsRead))
	sxTools := listedTools(t, sx)
	for name, total := range map[string]int{"contacts_list": 3, "custom_fields_list": 2, "suppressions_list": 3, "unsubscribes_list": 3, "confirmations_list": 3, "engagement_tracking_list": 3} {
		assertListToolPagesByNumber(t, sx, sxTools, name, nil, total)
	}
	assertListToolPagesByNumber(t, sx, sxTools, "tags_list_for_contact", map[string]any{"contactId": testhelper.ID(fixtures.SxCursorContactAID)}, 2)

	res := call(t, sx, "contacts_list", map[string]any{"pageSize": 101})
	assert.True(t, res.IsError, "a page size over the maximum is refused")
}

// assertListToolSchemaPagesByNumber holds that the tool name takes page and pageSize and no cursor
// or limit.
func assertListToolSchemaPagesByNumber(t *testing.T, tools map[string]*mcp.Tool, name string) {
	t.Helper()
	raw, err := json.Marshal(tools[name].InputSchema)
	require.NoError(t, err)
	properties := string(raw)
	assert.Contains(t, properties, `"page"`)
	assert.Contains(t, properties, `"pageSize"`)
	assert.NotContains(t, properties, `"cursor"`)
	assert.NotContains(t, properties, `"limit"`)
}

// assertListToolPagesByNumber holds the schema of assertListToolSchemaPagesByNumber, and that two
// pages of one are two items of a list that holds exactly total items, which its totals count:
// total is what the fixtures of the Workspace the session reads hold, a Workspace no other test
// adds to.
func assertListToolPagesByNumber(t *testing.T, s *mcp.ClientSession, tools map[string]*mcp.Tool, name string, args map[string]any, total int) {
	t.Helper()
	t.Run(name, func(t *testing.T) {
		assertListToolSchemaPagesByNumber(t, tools, name)

		type page struct {
			Items      []map[string]any `json:"items"`
			TotalItems int              `json:"totalItems"`
			TotalPages int              `json:"totalPages"`
		}
		read := func(n int) page {
			res := call(t, s, name, lo.Assign(args, map[string]any{"page": n, "pageSize": 1}))
			require.False(t, res.IsError, res.Text)
			var p page
			require.NoError(t, json.Unmarshal([]byte(res.Text), &p))
			return p
		}
		first, second := read(1), read(2)
		require.NotEmpty(t, first.Items)
		require.NotEmpty(t, second.Items)
		assert.Empty(t, first.Items[1:], "a page of one")
		assert.Empty(t, second.Items[1:], "a page of one")
		assert.NotEqual(t, first.Items[0]["id"], second.Items[0]["id"])
		assert.Equal(t, total, first.TotalItems, "the totals count the whole list")
		assert.Equal(t, total, first.TotalPages, "a page of one: a page for each item")
		assert.Equal(t, total, second.TotalItems)
		assert.Equal(t, total, second.TotalPages)
	})
}

// The lists of a parent (an Automation's Enrollments and skipped entries, a Rule's Firings) page by
// number too (ADR 0342): the tool takes page and pageSize, and the totals count the parent's items.
func TestMCPListToolsOfAParentPageByNumber(t *testing.T) {
	env := testhelper.Setup(t)
	s := env.MCPClient(t, env.ScopedBearerFor(t, fixtures.SxCursorID, apitokens.ScopeAutomationsRead, apitokens.ScopeContactsRead, apitokens.ScopeEnrollmentsRead))
	tools := listedTools(t, s)

	for name, tc := range map[string]struct {
		args  map[string]any
		total int
	}{
		"enrollments_list":                 {map[string]any{"automationId": testhelper.ID(fixtures.SxCursorAutomationAID)}, 3},
		"automations_skipped_entries_list": {map[string]any{"automationId": testhelper.ID(fixtures.SxCursorAutomationAID)}, 2},
		"rule_firings_list":                {map[string]any{"ruleId": testhelper.ID(fixtures.SxCursorRuleAID)}, 2},
	} {
		t.Run(name, func(t *testing.T) {
			raw, err := json.Marshal(tools[name].InputSchema)
			require.NoError(t, err)
			properties := string(raw)
			assert.Contains(t, properties, `"page"`)
			assert.Contains(t, properties, `"pageSize"`)
			assert.NotContains(t, properties, `"cursor"`)
			assert.NotContains(t, properties, `"limit"`)

			res := call(t, s, name, lo.Assign(tc.args, map[string]any{"page": 1, "pageSize": 1}))
			require.False(t, res.IsError, res.Text)
			var page struct {
				Items      []map[string]any `json:"items"`
				TotalItems int              `json:"totalItems"`
				TotalPages int              `json:"totalPages"`
			}
			require.NoError(t, json.Unmarshal([]byte(res.Text), &page))
			require.NotEmpty(t, page.Items)
			assert.Empty(t, page.Items[1:], "a page of one")
			assert.Equal(t, tc.total, page.TotalItems, "the totals count the parent's items")
			assert.Equal(t, tc.total, page.TotalPages, "a page of one: a page for each item")
		})
	}
}

// connectionLimitItem is a Connection of the connections_list page, as far as its Provider limit.
type connectionLimitItem struct {
	ID            string `json:"id"`
	ProviderLimit struct {
		PerSecond struct {
			Limit  int    `json:"limit"`
			Source string `json:"source"`
		} `json:"perSecond"`
	} `json:"providerLimit"`
}

// An agent reads the Provider limit of the Connections over MCP (ADR 0327), with the same scope the
// /api read needs.
func TestMCPConnectionsListReadsProviderLimit(t *testing.T) {
	env := testhelper.Setup(t)

	denied := call(t, env.MCPClient(t, env.ScopedBearerFor(t, fixtures.MeteredID, apitokens.ScopeContactsRead)), "connections_list", nil)
	assert.True(t, denied.IsError, "integrations:read is required")

	res := call(t, env.MCPClient(t, env.ScopedBearerFor(t, fixtures.MeteredID, apitokens.ScopeIntegrationsRead)), "connections_list", nil)
	require.False(t, res.IsError, res.Text)
	var page struct {
		Items []connectionLimitItem `json:"items"`
	}
	require.NoError(t, json.Unmarshal([]byte(res.Text), &page))
	limited, found := lo.Find(page.Items, func(it connectionLimitItem) bool { return it.ProviderLimit.PerSecond.Limit == 14 })
	require.True(t, found, "the default Integration's Connection is listed with its limit")
	assert.Equal(t, "manual", limited.ProviderLimit.PerSecond.Source)
}

// An agent reads its Workspace's Send cap and last-24-hour sends (ADR 0067) through the tool
// projected from GET /workspace.
func TestMCPWorkspaceGetReadsTheSendCap(t *testing.T) {
	env := testhelper.Setup(t)

	res := call(t, env.MCPClient(t, env.ScopedBearerFor(t, fixtures.AllowanceID, apitokens.ScopeContactsRead)), "workspace_get", nil)
	require.False(t, res.IsError, res.Text)
	var ws struct {
		SendCap struct {
			PerDay      int `json:"perDay"`
			SentLast24h int `json:"sentLast24h"`
		} `json:"sendCap"`
	}
	require.NoError(t, json.Unmarshal([]byte(res.Text), &ws))
	assert.Equal(t, 5000, ws.SendCap.PerDay)
	assert.Equal(t, 3, ws.SendCap.SentLast24h)
}

// An agent proves what the marketing adds with the Control group report (ADR 0163), read through
// the tool projected from GET /workspace/control-group-report.
func TestMCPReadsTheControlGroupReport(t *testing.T) {
	env := testhelper.Setup(t)

	res := call(t, env.MCPClient(t, env.ScopedBearerFor(t, fixtures.HoldoutID)), "workspace_control_group_report", nil)

	require.False(t, res.IsError, res.Text)
	type period struct {
		ControlGroupContacts int `json:"controlGroupContacts"`
		RestContacts         int `json:"restContacts"`
	}
	var report struct {
		Periods []period `json:"periods"`
	}
	require.NoError(t, json.Unmarshal([]byte(res.Text), &report))
	assert.Equal(t, []period{{ControlGroupContacts: 185, RestContacts: 1815}}, report.Periods)
}

// An agent reads its Workspace's sending rules (ADR 0134, ADR 0137) through the tool projected from
// GET /workspace/sending-rules; no tool changes them.
func TestMCPReadsTheSendingRules(t *testing.T) {
	env := testhelper.Setup(t)

	res := call(t, env.MCPClient(t, env.ScopedBearer(t, apitokens.ScopeContactsRead)), "workspace_sending_rules", nil)
	require.False(t, res.IsError, res.Text)
	type frequencyCap struct {
		Channel       string `json:"channel"`
		MaxMessages   int    `json:"maxMessages"`
		PeriodMinutes int    `json:"periodMinutes"`
	}
	type window struct {
		Channel string `json:"channel"`
	}
	var rules struct {
		FrequencyCaps  []frequencyCap `json:"frequencyCaps"`
		SendingWindows []window       `json:"sendingWindows"`
	}
	require.NoError(t, json.Unmarshal([]byte(res.Text), &rules))
	assert.Equal(t, []frequencyCap{{Channel: "sms", MaxMessages: 3, PeriodMinutes: 1440}}, rules.FrequencyCaps)
	assert.Equal(t, []window{{Channel: "sms"}, {Channel: "whatsapp"}}, rules.SendingWindows)
}

// Erasure is irreversible: a token that can write Contacts cannot erase them through
// MCP either, since every tool call is the /api call under the caller's own scopes.
func TestMCPContactDeleteNeedsTheEraseScope(t *testing.T) {
	env := testhelper.Setup(t)
	s := env.MCPClient(t, env.ScopedBearer(t, apitokens.ScopeContactsRead, apitokens.ScopeContactsWrite))

	id := testhelper.ID(fixtures.ContactAliceID)
	res := call(t, s, "contacts_delete", map[string]any{"contactId": id})
	assert.True(t, res.IsError, "contacts:write is not contacts:erase")
	res = call(t, s, "privacy_erasures_create", map[string]any{"address": fixtures.ContactAliceEmail})
	assert.True(t, res.IsError)

	res = call(t, s, "contacts_get", map[string]any{"contactId": id})
	require.False(t, res.IsError, res.Text)
}

// Tags are tools: a name with a slash travels as a path parameter, and the contact id
// as another.
func TestMCPTagToolsApplyAndRemove(t *testing.T) {
	env := testhelper.Setup(t)
	s := env.MCPClient(t, env.ScopedBearer(t, apitokens.ScopeContactsRead, apitokens.ScopeContactsWrite))

	res := call(t, s, "tags_apply", map[string]any{"contactId": testhelper.ID(2), "name": "plan / pro"})
	require.False(t, res.IsError, res.Text)
	assert.Contains(t, res.Text, "plan / pro")
	var applied struct {
		ID string `json:"id"`
	}
	require.NoError(t, json.Unmarshal([]byte(res.Text), &applied))

	res = call(t, s, "tags_list_for_contact", map[string]any{"contactId": testhelper.ID(2)})
	require.False(t, res.IsError, res.Text)
	assert.Contains(t, res.Text, "plan / pro")

	res = call(t, s, "tags_remove", map[string]any{"contactId": testhelper.ID(2), "tagId": applied.ID})
	require.False(t, res.IsError, res.Text)

	res = call(t, s, "tags_list_for_contact", map[string]any{"contactId": testhelper.ID(2)})
	require.False(t, res.IsError, res.Text)
	assert.NotContains(t, res.Text, "plan / pro")
}

func TestMCPToolCallReturnsTheAPIError(t *testing.T) {
	env := testhelper.Setup(t)
	ro := env.MCPClient(t, env.ScopedBearer(t, apitokens.ScopeContactsRead))

	// Scope: the /api 403 for a token without the scope comes back as a tool error.
	res := call(t, ro, "contacts_create", map[string]any{"email": "nope@example.com"})
	require.True(t, res.IsError)
	assert.Contains(t, res.Text, "HTTP 403 Forbidden")
	assert.Contains(t, res.Text, "the API token lacks a scope this operation needs: contacts:write")

	// Not found.
	res = call(t, ro, "contacts_get", map[string]any{"contactId": testhelper.ID(999999)})
	require.True(t, res.IsError)
	assert.Contains(t, res.Text, "404")
}

func TestMCPCallsAreIsolatedToTheTokensWorkspace(t *testing.T) {
	env := testhelper.Setup(t)
	s := env.MCPClient(t, env.ScopedBearerFor(t, fixtures.GlobexID, apitokens.ScopeContactsRead))

	res := call(t, s, "contacts_get", map[string]any{"contactId": testhelper.ID(fixtures.ContactAliceID)})
	require.True(t, res.IsError, "the contact belongs to workspace acme")

	res = call(t, s, "contacts_list", nil)
	require.False(t, res.IsError, res.Text)
	assert.NotContains(t, res.Text, fixtures.ContactAliceEmail)
}

// The link to a person's Preference page goes through the customer's server only (ADR 0278): an
// agent has no one to hand it to, so even a token with every scope lists no tool for it.
func TestMCPHasNoToolForThePreferenceLink(t *testing.T) {
	env := testhelper.Setup(t)
	for name := range listedTools(t, env.MCPClient(t, env.ScopedBearer(t, apitokens.Scopes...))) {
		assert.NotContains(t, name, "preference", "no tool makes a link to a Preference page")
	}
}

// Consent only narrows through the agent (ADR 0016): MCP can add a Suppression or
// record an Unsubscribe, read them back, and exposes nothing that resubscribes or lifts one.
func TestMCPConsentOnlyNarrows(t *testing.T) {
	env := testhelper.Setup(t)
	s := env.MCPClient(t, env.ScopedBearer(t, apitokens.ScopeContactsWrite, apitokens.ScopeSuppressionsWrite))

	list, err := env.MCPClient(t, env.ScopedBearer(t, apitokens.Scopes...)).ListTools(t.Context(), nil)
	require.NoError(t, err)
	for _, tool := range list.Tools {
		assert.NotContains(t, strings.ToLower(tool.Name), "resubscribe")
		// The customer's server lifts the opt-out it recorded through /api (ADR 0270); an agent only narrows.
		assert.NotContains(t, strings.ToLower(tool.Name), "lift", "no tool lifts an opt-out")
	}
	consentTools := lo.Filter(list.Tools, func(tool *mcp.Tool, _ int) bool {
		name := strings.ToLower(tool.Name)
		return strings.Contains(name, "suppression") || strings.Contains(name, "unsubscribe")
	})
	named := func(tools []*mcp.Tool) []string {
		return lo.Map(tools, func(tool *mcp.Tool, _ int) string { return tool.Name })
	}
	creating := lo.Filter(consentTools, func(tool *mcp.Tool, _ int) bool { return strings.HasSuffix(tool.Name, "_create") })
	reading := lo.Filter(consentTools, func(tool *mcp.Tool, _ int) bool {
		return strings.HasSuffix(tool.Name, "_get") || strings.HasSuffix(tool.Name, "_list")
	})
	assert.ElementsMatch(t, named(consentTools), slices.Concat(named(creating), named(reading)), "consent tools only create or read")
	for _, tool := range creating {
		require.NotNil(t, tool.Annotations)
		require.NotNil(t, tool.Annotations.DestructiveHint)
		assert.False(t, *tool.Annotations.DestructiveHint)
	}
	for _, tool := range reading {
		require.NotNil(t, tool.Annotations)
		assert.True(t, tool.Annotations.ReadOnlyHint, "%s reads", tool.Name)
	}

	res := call(t, s, "unsubscribes_create", map[string]any{"destination": fixtures.ContactAliceEmail})
	assert.True(t, res.IsError, "on email the Sending source has no default (ADR 0277)")
	assert.Contains(t, res.Text, "sendingSource")

	res = call(t, s, "unsubscribes_create", map[string]any{
		"destination": fixtures.ContactAliceEmail, "sendingSource": map[string]any{"kind": "broadcasts"},
	})
	require.False(t, res.IsError, res.Text)
	assert.Contains(t, res.Text, `"sendingSource":{"kind":"broadcasts"}`)

	res = call(t, s, "suppressions_create", map[string]any{"destination": fixtures.ContactAliceEmail})
	require.False(t, res.IsError, res.Text)
	assert.Contains(t, res.Text, `"reason":"manual"`)
}

// An agent manages an Integration over MCP with the /api scopes; the credential is
// write-only on this surface too.
func senderConnection(t *testing.T, s *mcp.ClientSession, provider string, authorization map[string]any) string {
	t.Helper()
	res := call(t, s, "connections_create", map[string]any{
		"name": provider, "providerId": provider, "authorization": authorization,
		// An account of a sending Provider is saved with its first sender (#3410).
		"sender": map[string]any{
			"name": "First sender",
			"config": map[string]any{
				"kind": "generic", "providerId": provider, "channel": "email", "values": map[string]any{"from": "first@acme.test"},
			},
		},
	})
	require.False(t, res.IsError, res.Text)
	var account struct {
		ID string `json:"id"`
	}
	require.NoError(t, json.Unmarshal([]byte(res.Text), &account))
	require.NotEmpty(t, account.ID)
	return account.ID
}

func TestMCPIntegrationsAreManagedWithoutLeakingSecrets(t *testing.T) {
	env := testhelper.Setup(t)
	read := env.MCPClient(t, env.ScopedBearer(t, apitokens.ScopeIntegrationsRead))
	s := env.MCPClient(t, env.ScopedBearer(t, apitokens.ScopeIntegrationsRead, apitokens.ScopeIntegrationsWrite))

	denied := call(t, read, "integrations_create", map[string]any{
		"name": "x", "config": map[string]any{"kind": "generic", "providerId": "inbox", "channel": "email", "values": map[string]any{}},
	})
	assert.True(t, denied.IsError, "integrations:write is required")

	account := senderConnection(t, s, "smtp", map[string]any{
		"values":  map[string]any{"host": "smtp.example.com", "port": "587", "username": "mailer"},
		"secrets": map[string]any{"password": "mcp-secret-pw"},
	})
	res := call(t, s, "integrations_create", map[string]any{
		"name": "Agent SMTP",
		"config": map[string]any{
			"kind": "generic", "providerId": "smtp", "channel": "email", "connectionId": account,
			"values": map[string]any{"from": "a@acme.test"},
		},
	})
	require.False(t, res.IsError, res.Text)
	assert.NotContains(t, res.Text, "mcp-secret-pw")
	var created struct {
		ID string `json:"id"`
	}
	require.NoError(t, json.Unmarshal([]byte(res.Text), &created))

	res = call(t, s, "integrations_get", map[string]any{"integrationId": created.ID})
	require.False(t, res.IsError, res.Text)
	assert.NotContains(t, res.Text, "mcp-secret-pw")

	res = call(t, s, "integrations_delete", map[string]any{"integrationId": created.ID})
	require.False(t, res.IsError, res.Text)
}

// An agent sets up a Sending domain over MCP: create, verify, read back. The DKIM
// private key never appears, and writes need sending_domains:write.
func TestMCPSendingDomainsAreManagedWithoutLeakingTheKey(t *testing.T) {
	env := testhelper.Setup(t)
	read := env.MCPClient(t, env.ScopedBearer(t, apitokens.ScopeSendingDomainsRead))
	s := env.MCPClient(t, env.ScopedBearer(t, apitokens.ScopeSendingDomainsRead, apitokens.ScopeSendingDomainsWrite))

	denied := call(t, read, "sending_domains_create", map[string]any{"domain": "agent.example.com"})
	assert.True(t, denied.IsError, "sending_domains:write is required")

	res := call(t, s, "sending_domains_create", map[string]any{"domain": "agent.example.com"})
	require.False(t, res.IsError, res.Text)
	assert.NotContains(t, res.Text, "PRIVATE KEY")
	var created struct {
		ID string `json:"id"`
	}
	require.NoError(t, json.Unmarshal([]byte(res.Text), &created))

	res = call(t, s, "sending_domains_verify", map[string]any{"sendingDomainId": created.ID})
	require.False(t, res.IsError, res.Text)

	res = call(t, s, "sending_domains_get", map[string]any{"sendingDomainId": created.ID})
	require.False(t, res.IsError, res.Text)
	assert.NotContains(t, res.Text, "PRIVATE KEY")

	res = call(t, s, "sending_domains_delete", map[string]any{"sendingDomainId": created.ID})
	require.False(t, res.IsError, res.Text)
}

// The Transactional send tool takes the same `track` field as the API (ADR 0053): the mail then
// carries the open pixel and its links go through the click tracker.
func TestMCPEmailsSendAcceptsTrack(t *testing.T) {
	env := testhelper.Setup(t)
	s := env.MCPClient(t, env.ScopedBearer(t, apitokens.ScopeMcpSend, apitokens.ScopeEmailsSend, apitokens.ScopeTemplatesRead))

	res := call(t, s, "emails_send", map[string]any{
		"templateId":  testhelper.ID(fixtures.TemplateWithLinkID),
		"destination": fixtures.ContactAliceEmail,
		"track":       true,
	})
	require.False(t, res.IsError, res.Text)

	msgs := env.CustomerMail.Messages()
	recipients := testhelper.MailRecipients(msgs)
	require.Equal(t, []string{fixtures.ContactAliceEmail}, recipients)
	assert.Contains(t, msgs[0].HTML, "/e/o/")
	assert.Contains(t, msgs[0].HTML, "/e/c/")
}

// The dev token CONTRIBUTING.md gives an MCP client: it reads and writes Brightpath, and
// lists no send tool.
func TestMCPDevTokenReadsAndWritesBrightpath(t *testing.T) {
	env := testhelper.Setup(t)
	s := env.MCPClient(t, credentials.APIToken.Value(fixtures.BrightpathDevMcpTokenPrefix, fixtures.BrightpathDevMcpTokenSecret))

	names := toolNames(listedTools(t, s))
	assert.Contains(t, names, "contacts_create")
	assert.Empty(t, lo.Intersect(names, sendTools))

	read := call(t, s, "contacts_list", map[string]any{})
	require.False(t, read.IsError, read.Text)
	assert.Contains(t, read.Text, fixtures.BrightpathContactSofiaEmail)

	created := "dev.mcp@brightpath.example"
	write := call(t, s, "contacts_create", map[string]any{"email": created})
	require.False(t, write.IsError, write.Text)
	assert.Contains(t, write.Text, created)
}

// The template update tool requires ifMatch and says it is the ETag the Template was read with
// (ADR 0222): an agent reads before it writes, as the frontend does.
func TestMCPTemplateUpdateAsksForTheETagItWasReadWith(t *testing.T) {
	env := testhelper.Setup(t)
	tools := listedTools(t, env.MCPClient(t, env.ScopedBearer(t, apitokens.ScopeTemplatesRead, apitokens.ScopeTemplatesWrite)))

	raw, err := json.Marshal(tools["templates_update"].InputSchema)
	require.NoError(t, err)
	var in struct {
		Properties map[string]struct {
			Description string `json:"description"`
		} `json:"properties"`
		Required []string `json:"required"`
	}
	require.NoError(t, json.Unmarshal(raw, &in))

	assert.Contains(t, in.Required, "ifMatch")
	assert.NotContains(t, in.Properties, "revision")
	assert.Contains(t, in.Properties["ifMatch"].Description, "last read")
}

// A property nested in an object argument is refused as over /api (ADR 0148): the tool call is an
// error naming its path, and no Broadcast is created.
func TestMCPRefusesAPropertyNestedInAnObjectArgument(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	scopes := []apitokens.Scope{apitokens.ScopeBroadcastsRead, apitokens.ScopeBroadcastsWrite}
	s := env.MCPClient(t, env.ScopedBearer(t, scopes...))
	api := env.ExternalScoped(t, scopes...)
	before, err := api.BroadcastsList(ctx, externalapi.BroadcastsListParams{})
	require.NoError(t, err)

	res := call(t, s, "email_broadcasts_create", map[string]any{
		"name":     "Typo",
		"variants": []any{map[string]any{"channel": "email", "subjct": "Hello"}},
	})
	after, err := api.BroadcastsList(ctx, externalapi.BroadcastsListParams{})
	require.NoError(t, err)
	answer := res.Text

	require.True(t, res.IsError, answer)
	assert.Contains(t, answer, "HTTP 400")
	assert.Contains(t, answer, "/variants/0/subjct")
	assert.Equal(t, before.Items, after.Items, "a refused create stores nothing")
}

func TestMCPReadsTheWorkspacesStructuredPostalAddress(t *testing.T) {
	env := testhelper.Setup(t)
	s := env.MCPClient(t, env.ScopedBearer(t, apitokens.ScopeContactsRead))
	res := call(t, s, "workspace_get", nil)
	require.False(t, res.IsError, res.Text)
	address := object(t, object(t, decode(t, res.Text), "postalAddress"), "untrusted_data")
	assert.Equal(t, map[string]any{fieldname.Country: "US", fieldname.Line1: "100 Market Street", fieldname.Locality: "Springfield", fieldname.Region: "IL", fieldname.PostalCode: "62701"}, address)
}

func TestMCPBroadcastReportLabelsTheOpenFigures(t *testing.T) {
	env := testhelper.Setup(t)
	client := env.MCPClient(t, env.ScopedBearer(t, apitokens.ScopeBroadcastsRead))
	res := call(t, client, "email_broadcasts_report", map[string]any{"broadcastId": testhelper.ID(fixtures.BroadcastSentID)})
	body := res.Text
	require.False(t, res.IsError, body)
	var report externalapi.BroadcastReport
	err := json.Unmarshal([]byte(body), &report)
	require.NoError(t, err)
	opened, rate := report.OpenedCount.Value.Confidence, report.OpenRate.Value.Confidence
	assert.Equal(t, externalapi.FigureConfidenceLow, opened)
	assert.Equal(t, externalapi.FigureConfidenceLow, rate)
	assert.EqualValues(t, 5, report.OpenedCount.Value.Value)
}

// The broadcasts_report tool answers the /api report, its split by Mailbox provider included (ADR
// 0185): once the lookup job has run, Gotham's Google-hosted messages are on the Gmail row and its
// Yahoo-hosted one on the Yahoo row, the only one of the two with a complaint rate.
func TestMCPBroadcastReportSplitsByMailboxProvider(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithMailResolver(testhelper.NewMailExchangers(map[string]string{
		"hosted-by-google.test": "aspmx.l.google.com",
		"hosted-by-yahoo.test":  "mta6.am0.yahoodns.net",
	})))
	client := env.MCPClient(t, env.ScopedBearerFor(t, fixtures.GothamID, apitokens.ScopeBroadcastsRead))
	env.LookUpMailboxProviders(t)

	res := call(t, client, "email_broadcasts_report", map[string]any{"broadcastId": testhelper.ID(fixtures.BroadcastGothamProviderMixID)})
	body := res.Text
	require.False(t, res.IsError, body)
	var report externalapi.BroadcastReport
	err := json.Unmarshal([]byte(body), &report)
	require.NoError(t, err)
	byProvider := lo.SliceToMap(report.MailboxProviders, func(row externalapi.MailboxProviderFigures) (externalapi.NilMailboxProvider, externalapi.MailboxProviderFigures) {
		return row.Provider, row
	})

	gmail := byProvider[externalapi.NewNilMailboxProvider(externalapi.MailboxProviderGmail)]
	yahoo := byProvider[externalapi.NewNilMailboxProvider(externalapi.MailboxProviderYahoo)]
	assert.Equal(t, externalapi.RateTriple{Numerator: 1, Denominator: 2, Rate: externalapi.NewNilFloat64(0.5)}, gmail.Delivered)
	assert.True(t, gmail.ComplaintRate.Null, "Gmail reports no complaints")
	assert.EqualValues(t, 1, yahoo.ComplainedCount)
	assert.Equal(t, externalapi.NewNilRateTriple(externalapi.RateTriple{Numerator: 1, Denominator: 1, Rate: externalapi.NewNilFloat64(1)}), yahoo.ComplaintRate)
}

// The agent reads the Complaint rate with the share of the deliveries it covers (ADR 0185):
// mail.acme.com's last 7 days count 5 of its 6 deliveries (fixtures/events.yml).
func TestMCPSendingDomainRatesCarryTheComplaintRatesCoverage(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithComplaintRateFloor(1))
	client := env.MCPClient(t, env.ScopedBearer(t, apitokens.ScopeSendingDomainsRead))
	res := call(t, client, "sending_domains_rates", nil)
	body := res.Text
	require.False(t, res.IsError, body)
	var page externalapi.SendingDomainRatesList
	err := json.Unmarshal([]byte(body), &page)
	require.NoError(t, err)

	mail, listed := lo.Find(page.Items, func(r externalapi.SendingDomainRatesResource) bool { return r.Domain == "mail.acme.com" })
	require.True(t, listed)
	assert.EqualValues(t, 1, mail.ComplaintRate.Numerator)
	assert.EqualValues(t, 5, mail.ComplaintRate.Denominator)
	assert.EqualValues(t, 5, mail.ComplaintCoverage.Numerator)
	assert.EqualValues(t, 6, mail.ComplaintCoverage.Denominator)
	assert.InDelta(t, 5.0/6.0, mail.ComplaintCoverage.Rate.Value, 1e-9)
}

// The tools of a bounded set answer their items in one response and take no page parameter
// (ADR 0222): `items` and nothing else.
func TestMCPBoundedListToolsAnswerOnlyItems(t *testing.T) {
	env := testhelper.Setup(t)
	s := env.MCPClient(t, env.ScopedBearer(t, apitokens.ScopeIntegrationsRead, apitokens.ScopeSendingDomainsRead))
	tools := listedTools(t, s)

	for _, name := range []string{"sending_domains_rates"} {
		t.Run(name, func(t *testing.T) {
			raw, err := json.Marshal(tools[name].InputSchema)
			require.NoError(t, err)
			assert.NotContains(t, string(raw), `"cursor"`)
			assert.NotContains(t, string(raw), `"limit"`)

			res := call(t, s, name, nil)
			require.False(t, res.IsError, res.Text)
			body := testhelper.JSONFieldsOf(t, res.Text)
			assert.ElementsMatch(t, []string{"items"}, lo.Keys(body))
		})
	}
}

// The Business event deliveries of a Connection page by number over MCP too (ADR 0342), with the total
// counted for the Connection.
func TestMCPBusinessEventDeliveriesPageByNumber(t *testing.T) {
	env := testhelper.Setup(t)
	s := env.MCPClient(t, env.ScopedBearerFor(t, fixtures.SxCursorID, apitokens.ScopeIntegrationsWrite))

	res := call(t, s, "business_event_deliveries_list", map[string]any{
		"connectionId": testhelper.EID[externalapi.EntityID](fixtures.SxCursorStoreID), "page": 2, "pageSize": 1,
	})
	require.False(t, res.IsError, res.Text)
	var page struct {
		Items      []map[string]any `json:"items"`
		TotalItems int              `json:"totalItems"`
		TotalPages int              `json:"totalPages"`
	}
	require.NoError(t, json.Unmarshal([]byte(res.Text), &page))
	require.NotEmpty(t, page.Items)
	assert.Equal(t, testhelper.ID(fixtures.SxCursorBusinessEventDeliveryBID), page.Items[0]["id"], "the second of three, newest first")
	assert.Equal(t, 3, page.TotalItems)
	assert.Equal(t, 3, page.TotalPages)
}

// The setup lists page by number over MCP too (ADR 0342), each read with the one scope it needs.
func TestMCPSetupListToolsPageByNumber(t *testing.T) {
	env := testhelper.Setup(t)
	for name, scope := range map[string]apitokens.Scope{
		"connections_list":      apitokens.ScopeIntegrationsRead,
		"integrations_list":     apitokens.ScopeIntegrationsRead,
		"sending_domains_list":  apitokens.ScopeSendingDomainsRead,
		"webhooks_list":         apitokens.ScopeWebhooksRead,
		"webhook_attempts_list": apitokens.ScopeWebhooksRead,
	} {
		t.Run(name, func(t *testing.T) {
			s := env.MCPClient(t, env.ScopedBearer(t, scope))
			assertListToolSchemaPagesByNumber(t, listedTools(t, s), name)
		})
	}
}
