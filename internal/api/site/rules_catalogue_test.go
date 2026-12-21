package site_test

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/rules"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/kernel/linktarget"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

func TestPublishedRuleFiresOnceOnMatchingEmailReturn(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	client := env.SiteActor(t, fixtures.ReachOwnerEmail)
	ws := testhelper.EID[siteapi.EntityID](fixtures.ReachID)
	publish := func(name, filterJSON string) *siteapi.SiteRuleResource {
		t.Helper()
		triggers := testhelper.RuleTriggerInputs[siteapi.RuleTriggerEventInput](t, systemevent.EmailResubscribed)
		var filter siteapi.EventFilterInput
		require.NoError(t, filter.UnmarshalJSON([]byte(filterJSON)))
		triggers[0].Filter = siteapi.NewOptEventFilterInput(filter)
		draft, err := client.SiteRulesCreate(ctx, &siteapi.SiteCreateRuleInput{
			Name: siteapi.NewOptName(siteapi.Name(name)), TriggerEvents: triggers,
			Actions: []siteapi.SiteRuleActionInput{tagAction(siteapi.RuleActionTypeApplyTag, "returned")},
		}, siteapi.SiteRulesCreateParams{WorkspaceID: ws})
		require.NoError(t, err)
		// test writes: Publish arms the Rule under test before the recipient's return.
		live, err := client.SiteRulesPublish(ctx, &siteapi.RevisionInput{Revision: draft.Revision}, siteapi.SiteRulesPublishParams{
			WorkspaceID: ws, RuleID: draft.ID,
		})
		require.NoError(t, err)
		return live
	}
	live := publish("Welcome back", `{"kind":"group","combinator":"and","entries":[
	  {"kind":"property","key":"source","test":{"kind":"text","operator":"eq","value":"everything"}},
	  {"kind":"property","key":"via","test":{"kind":"text","operator":"eq","value":"confirmation"}}
	]}`)
	otherSource := publish("Broadcast return", `{"kind":"group","combinator":"and","entries":[
	  {"kind":"property","key":"source","test":{"kind":"text","operator":"eq","value":"broadcasts"}}
	]}`)
	actions := testhelper.RuleTriggerActions(t, live.Live.Value.TriggerEvents)
	require.Equal(t, []string{systemevent.EmailResubscribed}, actions)
	assert.Equal(t, []siteapi.ChannelStateChannel{siteapi.ChannelStateChannelEmail},
		live.Live.Value.TriggerEvents[0].Selection.OneOf.RuleSystemEventSelection.Channels)

	url, err := env.Tracker.ConfirmURL(linktarget.Confirmation{
		Destination: fixtures.ContactReachLeftEmail, WorkspaceID: fixtures.ReachID, ContactID: fixtures.ContactReachLeftID,
	})
	require.NoError(t, err)
	params := siteapi.SitePublicConfirmationsPerformParams{Token: tokenAfter(t, url, "/e/confirm/")}
	anon := env.SiteAnonymous(t)
	for range 2 {
		// test writes: the same recipient's Confirmation is replayed through the public endpoint.
		require.NoError(t, anon.SitePublicConfirmationsPerform(ctx, params))
		env.PerformEnqueuedJobs(t, jobs.EvaluateRulesArgs{}, rules.ActionsArgs{})
	}
	firings, err := client.SiteRuleFiringsList(ctx, siteapi.SiteRuleFiringsListParams{WorkspaceID: ws, RuleID: live.ID})
	require.NoError(t, err)
	type reaction struct {
		action  string
		contact siteapi.EntityID
	}
	seen := make([]reaction, 0, len(firings.Items))
	for _, firing := range firings.Items {
		seen = append(seen, reaction{action: firing.Action, contact: firing.ContactID})
	}
	assert.Equal(t, []reaction{{action: systemevent.EmailResubscribed, contact: testhelper.EID[siteapi.EntityID](fixtures.ContactReachLeftID)}}, seen)
	others, err := client.SiteRuleFiringsList(ctx, siteapi.SiteRuleFiringsListParams{WorkspaceID: ws, RuleID: otherSource.ID})
	require.NoError(t, err)
	assert.Empty(t, others.Items)
}

func TestRuleSelectionRefusesEmailDelivery(t *testing.T) {
	ruleSelectionRefusal(t, "system", systemevent.EmailDelayed)
}

func TestRuleSelectionRefusesACustomerImpersonatingEmailDelivery(t *testing.T) {
	refused := ruleSelectionRefusal(t, "customer", " EMAIL.Delivered ")
	fields := testhelper.FieldDetails(refused.Errors)
	assert.Contains(t, fields, "/triggerEvents/0/selection/action")
}

func ruleSelectionRefusal(t *testing.T, kind, action string) siteapi.ProblemDetails {
	t.Helper()
	env := testhelper.Setup(t)
	client := env.SiteActorVia(t, fixtures.ReachOwnerEmail, siteapi.WithRequestEditor(testhelper.EditBody(func(body map[string]any) {
		body["triggerEvents"] = []map[string]any{{
			"selection": map[string]any{"kind": kind, "action": action},
		}}
	})))
	// test writes: submit the raw selection to exercise the Rule creation refusal.
	_, err := client.SiteRulesCreate(t.Context(), &siteapi.SiteCreateRuleInput{
		Name:          siteapi.NewOptName("Receipt Rule"),
		TriggerEvents: testhelper.RuleTriggerInputs[siteapi.RuleTriggerEventInput](t, "purchased"),
		Actions:       []siteapi.SiteRuleActionInput{tagAction(siteapi.RuleActionTypeApplyTag, "received")},
	}, siteapi.SiteRulesCreateParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.ReachID)})
	return testhelper.SiteRefusal(t, err, http.StatusBadRequest)
}
