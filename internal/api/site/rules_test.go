package site_test

import (
	"net/http"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

const vipCondition = `{"kind":"group","combinator":"and","entries":[{"kind":"tag","name":"vip","operator":"has"}]}`

// ruleActionTypes are the Types of a version's Actions, in their order.
func ruleActionTypes(actions []siteapi.SiteRuleAction) []siteapi.RuleActionType {
	return lo.Map(actions, func(a siteapi.SiteRuleAction, _ int) siteapi.RuleActionType { return a.Type })
}

func tagAction(kind siteapi.RuleActionType, name string) siteapi.SiteRuleActionInput {
	return siteapi.SiteRuleActionInput{Type: kind, Tag: siteapi.NewOptString(name)}
}

// actionEdit is the Action in as a Rule's update sends it: every field, each one in leaves out at
// its default.
func actionEdit(in siteapi.SiteRuleActionInput) siteapi.SiteRuleActionEdit {
	automation := siteapi.NilEntityID{Null: true}
	if id, ok := in.AutomationID.Get(); ok {
		automation = siteapi.NewNilEntityID(id)
	}
	optOutAutomation := siteapi.NilEntityID{Null: true}
	if id, ok := in.OptOutAutomationID.Get(); ok {
		optOutAutomation = siteapi.NewNilEntityID(id)
	}
	optOutTopic := siteapi.NilEntityID{Null: true}
	if id, ok := in.OptOutTopicID.Get(); ok {
		optOutTopic = siteapi.NewNilEntityID(id)
	}
	headers := in.Headers
	if headers == nil {
		headers = []siteapi.SiteRuleHTTPHeaderInput{}
	}
	return siteapi.SiteRuleActionEdit{
		Type: in.Type, Tag: in.Tag.Or(""), AutomationID: automation, ID: in.ID.Or(""), URL: in.URL.Or(""),
		Headers: headers, Body: in.Body.Or(""), Secret: in.Secret.Or(""),
		ClearSecret: in.ClearSecret.Or(false), HasSecret: in.HasSecret.Or(false),
		Field: in.Field.Or(""), ValueKind: in.ValueKind.Or(siteapi.SetFieldValueKindLiteral), Literal: in.Literal, PropertyKey: in.PropertyKey.Or(""),
		OptOutChannel: in.OptOutChannel.Or(siteapi.ChannelStateChannelEmail), OptOutSourceKind: in.OptOutSourceKind.Or(siteapi.SendingSourceKindEverything),
		OptOutAutomationID: optOutAutomation, OptOutTopicID: optOutTopic,
	}
}

// ruleEdit is a Rule's update as the frontend sends it (ADR 0206): the Acme Rule as read, whose name
// and definition a test changes before it sends it.
func ruleEdit(t *testing.T, c *siteapi.Client, id siteapi.EntityID) siteapi.SiteUpdateRuleInput {
	t.Helper()
	read, err := c.SiteRulesGet(t.Context(), siteapi.SiteRulesGetParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID), RuleID: id})
	require.NoError(t, err)
	return testhelper.Resend[siteapi.SiteUpdateRuleInput](t, read)
}

func TestSiteRulesCRUDPublishAndDeactivate(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()
	workspaceID := testhelper.EID[siteapi.EntityID](fixtures.AcmeID)

	created, err := c.SiteRulesCreate(ctx, &siteapi.SiteCreateRuleInput{
		Name:          siteapi.NewOptName("Tag the vips who clicked"),
		TriggerEvents: testhelper.RuleTriggerInputs[siteapi.RuleTriggerEventInput](t, systemevent.MessageClicked, "link_followed", systemevent.MessageClicked),
		Condition:     siteapi.NewOptRuleConditionInput(testhelper.ConditionInput[siteapi.RuleConditionInput](t, vipCondition)),
		Actions:       []siteapi.SiteRuleActionInput{tagAction(siteapi.RuleActionTypeApplyTag, "clicker"), tagAction(siteapi.RuleActionTypeRemoveTag, "cold")},
	}, siteapi.SiteRulesCreateParams{WorkspaceID: workspaceID})
	require.NoError(t, err)
	res := created
	assert.Equal(t, siteapi.RuleActivityStateInactive, res.ActivityState)
	assert.True(t, res.Live.Null, "a new Rule is not live")
	draft, drafted := res.Draft.Get()
	require.True(t, drafted)
	assert.EqualValues(t, 1, draft.Number)
	draftActions := testhelper.RuleTriggerActions(t, draft.TriggerEvents)
	assert.Equal(t, []string{systemevent.MessageClicked, "link_followed"}, draftActions, "a repeated Trigger event is kept once")
	actions := ruleActionTypes(draft.Actions)
	require.Equal(t, []siteapi.RuleActionType{siteapi.RuleActionTypeApplyTag, siteapi.RuleActionTypeRemoveTag}, actions)
	assert.Equal(t, "clicker", draft.Actions[0].Tag)
	condition := testhelper.JSONOf(t, &draft.Condition)
	assert.JSONEq(t, vipCondition, condition)
	_, activated := res.ActivatedAt.Get()
	assert.False(t, activated)

	act, err := c.SiteRulesPublish(ctx, &siteapi.RevisionInput{Revision: siteapi.Revision(env.RuleRevision(ctx, t, testhelper.Key(res.ID)))}, siteapi.SiteRulesPublishParams{WorkspaceID: workspaceID, RuleID: res.ID})
	require.NoError(t, err)
	actRes := act
	assert.Equal(t, siteapi.RuleActivityStateActive, actRes.ActivityState)
	_, activated = actRes.ActivatedAt.Get()
	assert.True(t, activated)
	published, isLive := actRes.Live.Get()
	require.True(t, isLive)
	assert.EqualValues(t, 1, published.Number, "the draft became live")
	assert.True(t, actRes.Draft.Null)

	edit := ruleEdit(t, c, res.ID)
	edit.Name, edit.TriggerEvents = "Tag the clickers", testhelper.RuleTriggerInputs[siteapi.RuleTriggerEventInput](t, systemevent.MessageClicked)
	upd, err := c.SiteRulesUpdate(ctx, &edit, siteapi.SiteRulesUpdateParams{WorkspaceID: workspaceID, RuleID: res.ID})
	require.NoError(t, err)
	updRes := upd
	assert.EqualValues(t, "Tag the clickers", updRes.Name)
	edited, drafted := updRes.Draft.Get()
	require.True(t, drafted, "an edit of a live Rule is a draft")
	assert.EqualValues(t, 2, edited.Number)
	editedTriggers := testhelper.RuleTriggerActions(t, edited.TriggerEvents)
	assert.Equal(t, []string{systemevent.MessageClicked}, editedTriggers)
	editedActions := ruleActionTypes(edited.Actions)
	assert.Equal(t, []siteapi.RuleActionType{siteapi.RuleActionTypeApplyTag, siteapi.RuleActionTypeRemoveTag}, editedActions,
		"an update that resends the actions as read keeps them")
	stillLive, _ := updRes.Live.Get()
	stillLiveActions := testhelper.RuleTriggerActions(t, stillLive.TriggerEvents)
	assert.Equal(t, []string{systemevent.MessageClicked, "link_followed"}, stillLiveActions, "the live version is untouched")
	assert.Equal(t, siteapi.RuleActivityStateActive, updRes.ActivityState)

	deact, err := c.SiteRulesDeactivate(ctx, siteapi.SiteRulesDeactivateParams{WorkspaceID: workspaceID, RuleID: res.ID})
	require.NoError(t, err)
	deactRes := deact
	assert.Equal(t, siteapi.RuleActivityStateInactive, deactRes.ActivityState)

	got, err := c.SiteRulesGet(ctx, siteapi.SiteRulesGetParams{WorkspaceID: workspaceID, RuleID: res.ID})
	require.NoError(t, err)
	gotRes := got
	assert.Equal(t, res.ID, gotRes.ID)
}

func TestSiteRulesListIsTheWorkspacesOwn(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)

	list, err := c.SiteRulesList(t.Context(), siteapi.SiteRulesListParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID)})
	require.NoError(t, err)

	listed := list
	ids := lo.Map(listed.Items, func(r siteapi.SiteRuleResource, _ int) int64 { return testhelper.Key(r.ID) })
	assert.Contains(t, ids, int64(fixtures.RuleTagClickedID))
	assert.NotContains(t, ids, int64(fixtures.RuleGlobexID))
}

func TestSiteRulesAreRefusedWhenInvalid(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()
	workspaceID := testhelper.EID[siteapi.EntityID](fixtures.AcmeID)
	unknownField := `{"kind":"group","combinator":"and","entries":[{"kind":"customField","key":"no_such_field","test":{"kind":"text","operator":"eq","value":"x"}}]}`
	apply := []siteapi.SiteRuleActionInput{tagAction(siteapi.RuleActionTypeApplyTag, "x")}

	_, unknown := c.SiteRulesCreate(ctx, &siteapi.SiteCreateRuleInput{
		Name: siteapi.NewOptName("Typo"), TriggerEvents: testhelper.RuleTriggerInputs[siteapi.RuleTriggerEventInput](t, "a"), Actions: apply,
		Condition: siteapi.NewOptRuleConditionInput(testhelper.ConditionInput[siteapi.RuleConditionInput](t, unknownField)),
	}, siteapi.SiteRulesCreateParams{WorkspaceID: workspaceID})
	testhelper.SiteRefusal(t, unknown, http.StatusBadRequest, "a custom field the Workspace does not have is refused on save")

	_, noTag := c.SiteRulesCreate(ctx, &siteapi.SiteCreateRuleInput{
		Name: siteapi.NewOptName("No tag"), TriggerEvents: testhelper.RuleTriggerInputs[siteapi.RuleTriggerEventInput](t, "a"),
		Actions: []siteapi.SiteRuleActionInput{{Type: siteapi.RuleActionTypeApplyTag}},
	}, siteapi.SiteRulesCreateParams{WorkspaceID: workspaceID})
	testhelper.SiteRefusal(t, noTag, http.StatusBadRequest)

	_, blankTrigger := c.SiteRulesCreate(ctx, &siteapi.SiteCreateRuleInput{
		Name: siteapi.NewOptName("Blank trigger"), TriggerEvents: testhelper.RuleTriggerInputs[siteapi.RuleTriggerEventInput](t, "  "), Actions: apply,
	}, siteapi.SiteRulesCreateParams{WorkspaceID: workspaceID})
	testhelper.SiteRefusal(t, blankTrigger, http.StatusBadRequest)

	typo := ruleEdit(t, c, testhelper.EID[siteapi.EntityID](fixtures.RuleTagClickedID))
	typo.Condition = testhelper.ConditionInput[siteapi.RuleConditionInput](t, unknownField)
	_, typoUpdate := c.SiteRulesUpdate(ctx, &typo, siteapi.SiteRulesUpdateParams{WorkspaceID: workspaceID, RuleID: testhelper.EID[siteapi.EntityID](fixtures.RuleTagClickedID)})
	testhelper.SiteRefusal(t, typoUpdate, http.StatusBadRequest)
}

// A Rule's Condition reads a text test of a Custom field's operand as the field's type, as a Segment
// does (ADR 0247): in Acme, courses_completed is a number, and "ten" is none, on save and on edit.
func TestSiteRulesRefuseAnOperandTheCustomFieldTypeDoesNotRead(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()
	workspaceID := testhelper.EID[siteapi.EntityID](fixtures.AcmeID)
	wrongOperand := `{"kind":"group","combinator":"and","entries":[{"kind":"customField","key":"courses_completed","test":{"kind":"text","operator":"eq","value":"ten"}}]}`

	_, created := c.SiteRulesCreate(ctx, &siteapi.SiteCreateRuleInput{
		Name: siteapi.NewOptName("Wrong operand"), TriggerEvents: testhelper.RuleTriggerInputs[siteapi.RuleTriggerEventInput](t, "a"),
		Actions:   []siteapi.SiteRuleActionInput{tagAction(siteapi.RuleActionTypeApplyTag, "x")},
		Condition: siteapi.NewOptRuleConditionInput(testhelper.ConditionInput[siteapi.RuleConditionInput](t, wrongOperand)),
	}, siteapi.SiteRulesCreateParams{WorkspaceID: workspaceID})
	testhelper.SiteRefusal(t, created, http.StatusBadRequest)

	edit := ruleEdit(t, c, testhelper.EID[siteapi.EntityID](fixtures.RuleTagClickedID))
	edit.Condition = testhelper.ConditionInput[siteapi.RuleConditionInput](t, wrongOperand)
	_, updated := c.SiteRulesUpdate(ctx, &edit, siteapi.SiteRulesUpdateParams{WorkspaceID: workspaceID, RuleID: testhelper.EID[siteapi.EntityID](fixtures.RuleTagClickedID)})
	testhelper.SiteRefusal(t, updated, http.StatusBadRequest)
}

// A Rule compares a number property of its Event.
func TestSiteRuleConditionComparesATriggerNumber(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()
	create := func(leaf string) error {
		t.Helper()
		def := `{"kind":"group","combinator":"and","entries":[` + leaf + `]}`
		_, err := c.SiteRulesCreate(ctx, &siteapi.SiteCreateRuleInput{
			Name: siteapi.NewOptName("Promoters"), TriggerEvents: testhelper.RuleTriggerInputs[siteapi.RuleTriggerEventInput](t, "nps_submitted"),
			Actions:   []siteapi.SiteRuleActionInput{tagAction(siteapi.RuleActionTypeApplyTag, "promoter")},
			Condition: siteapi.NewOptRuleConditionInput(testhelper.ConditionInput[siteapi.RuleConditionInput](t, def)),
		}, siteapi.SiteRulesCreateParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID)})
		return err
	}

	promoters := create(`{"kind":"property","of":{"kind":"trigger"},"key":"score","test":{"kind":"number","operator":"gte","value":9}}`)

	require.NoError(t, promoters)
}

// A Rule's Condition counts Events as a Segment's does, and refuses the same counts.
func TestSiteRuleConditionCountsEvents(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()
	create := func(leaf string) error {
		t.Helper()
		def := `{"kind":"group","combinator":"and","entries":[` + leaf + `]}`
		_, err := c.SiteRulesCreate(ctx, &siteapi.SiteCreateRuleInput{
			Name: siteapi.NewOptName("Pricing twice"), TriggerEvents: testhelper.RuleTriggerInputs[siteapi.RuleTriggerEventInput](t, "pricing_viewed"),
			Actions:   []siteapi.SiteRuleActionInput{tagAction(siteapi.RuleActionTypeApplyTag, "keen")},
			Condition: siteapi.NewOptRuleConditionInput(testhelper.ConditionInput[siteapi.RuleConditionInput](t, def)),
		}, siteapi.SiteRulesCreateParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID)})
		return err
	}

	counted := create(`{"kind":"event","selection":{"kind":"customer","action":"pricing_viewed"},"operator":"atLeast","times":2,"withinDays":7}`)
	atLeastNone := create(`{"kind":"event","selection":{"kind":"customer","action":"pricing_viewed"},"operator":"atLeast","times":0}`)

	require.NoError(t, counted)
	testhelper.SiteRefusal(t, atLeastNone, http.StatusBadRequest)
}

func TestSiteRulesPublishRefusesARuleWithNoActions(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()
	workspaceID := testhelper.EID[siteapi.EntityID](fixtures.AcmeID)

	_, err := c.SiteRulesPublish(ctx, &siteapi.RevisionInput{Revision: siteapi.Revision(env.RuleRevision(ctx, t, int64(fixtures.RuleNoActionsID)))}, siteapi.SiteRulesPublishParams{WorkspaceID: workspaceID, RuleID: testhelper.EID[siteapi.EntityID](fixtures.RuleNoActionsID)})

	testhelper.SiteRefusal(t, err, http.StatusBadRequest)
}

func TestSiteRulesStayInTheirWorkspace(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()
	workspaceID := testhelper.EID[siteapi.EntityID](fixtures.AcmeID)

	_, get := c.SiteRulesGet(ctx, siteapi.SiteRulesGetParams{WorkspaceID: workspaceID, RuleID: testhelper.EID[siteapi.EntityID](fixtures.RuleGlobexID)})
	testhelper.SiteRefusal(t, get, http.StatusNotFound)

	_, published := c.SiteRulesPublish(ctx, &siteapi.RevisionInput{Revision: siteapi.Revision(env.RuleRevision(ctx, t, int64(fixtures.RuleGlobexID)))}, siteapi.SiteRulesPublishParams{WorkspaceID: workspaceID, RuleID: testhelper.EID[siteapi.EntityID](fixtures.RuleGlobexID)})
	testhelper.SiteRefusal(t, published, http.StatusNotFound)

	_, firings := c.SiteRuleFiringsList(ctx, siteapi.SiteRuleFiringsListParams{WorkspaceID: workspaceID, RuleID: testhelper.EID[siteapi.EntityID](fixtures.RuleGlobexID)})
	testhelper.SiteRefusal(t, firings, http.StatusNotFound)
}

func TestSiteRuleFiringsShowWhatEachActionDid(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)

	out, err := c.SiteRuleFiringsList(t.Context(), siteapi.SiteRuleFiringsListParams{
		WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID), RuleID: testhelper.EID[siteapi.EntityID](fixtures.RuleTagClickedID),
	})

	require.NoError(t, err)
	listed := out
	firingIDs := lo.Map(listed.Items, func(f siteapi.RuleFiringResource, _ int) siteapi.EntityID { return f.ID })
	require.Equal(t, []siteapi.EntityID{testhelper.EID[siteapi.EntityID](fixtures.RuleFiringPendingID), testhelper.EID[siteapi.EntityID](fixtures.RuleFiringDoneID)}, firingIDs, "newest first")
	pending, done := listed.Items[0], listed.Items[1]
	assert.Empty(t, pending.Results)
	_, finished := pending.CompletedAt.Get()
	assert.False(t, finished)
	assert.Equal(t, testhelper.EID[siteapi.EntityID](fixtures.ContactAliceID), done.ContactID)
	assert.Equal(t, "rule_click", done.Action)
	resultTypes := lo.Map(done.Results, func(r siteapi.RuleActionResult, _ int) siteapi.RuleActionType { return r.Type })
	require.Equal(t, []siteapi.RuleActionType{siteapi.RuleActionTypeApplyTag}, resultTypes)
	assert.Equal(t, siteapi.RuleActionStatusSucceeded, done.Results[0].Status)
}

func TestSiteRuleFiringsFilterBeforePaging(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	for _, tc := range []struct {
		name, event, search string
		want                []siteapi.EntityID
	}{
		{"event and partial action label", fixtures.RuleFiringDoneAction, "PLY Ta", []siteapi.EntityID{testhelper.EID[siteapi.EntityID](fixtures.RuleFiringDoneID)}},
		{"stored action type", "", "apply_tag", []siteapi.EntityID{testhelper.EID[siteapi.EntityID](fixtures.RuleFiringDoneID)}},
		{"another event", "other_event", "tag", []siteapi.EntityID{}},
		{"unknown action", "", "missing", []siteapi.EntityID{}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			out, err := c.SiteRuleFiringsList(t.Context(), siteapi.SiteRuleFiringsListParams{
				WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID), RuleID: testhelper.EID[siteapi.EntityID](fixtures.RuleTagClickedID), PageSize: siteapi.NewOptInt32(1),
				Action: siteapi.NewOptString(tc.event), Search: siteapi.NewOptString(tc.search),
			})
			require.NoError(t, err)
			ids := lo.Map(out.Items, func(f siteapi.RuleFiringResource, _ int) siteapi.EntityID { return f.ID })
			assert.Equal(t, tc.want, ids)
		})
	}
}
