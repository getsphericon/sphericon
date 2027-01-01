package site_test

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"

	"github.com/brianvoe/gofakeit/v7"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/rule"
	"github.com/getsphericon/sphericon/ent/ruleversion"
	"github.com/getsphericon/sphericon/ent/ruleversiontrigger"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/conditiontree"
	"github.com/getsphericon/sphericon/internal/vocabulary/definitionstate"
	"github.com/getsphericon/sphericon/internal/vocabulary/ruleaction"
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

// ruleConditionOf is a Rule's Condition of the one entry, written as JSON.
func ruleConditionOf(t *testing.T, entry string) siteapi.RuleConditionInput {
	t.Helper()
	return testhelper.ConditionInput[siteapi.RuleConditionInput](t, testhelper.GroupOf(t, conditiontree.And, entry))
}

// storedRule is what a refused or an accepted write leaves of a Rule: its name, its activity state and the
// publication state of each of its versions, the oldest first.
type storedRule struct {
	Name     string
	Activity definitionstate.ActivityState
	Versions []definitionstate.PublicationState
}

func storedRuleOf(t *testing.T, env *testhelper.TestEnv, id int64) storedRule {
	t.Helper()
	kept, err := env.Unscoped.Rule.Get(t.Context(), id)
	require.NoError(t, err)
	versions, err := env.Unscoped.RuleVersion.Query().Where(ruleversion.RuleID(id)).Order(ent.Asc(ruleversion.FieldVersion)).All(t.Context())
	require.NoError(t, err)
	states := lo.Map(versions, func(v *ent.RuleVersion, _ int) definitionstate.PublicationState { return v.PublicationState })
	return storedRule{kept.Name, kept.ActivityState, states}
}

// definedRule is a Rule as stored, with what each of its versions acts on and does, the oldest first.
type definedRule struct {
	Name     string
	Activity definitionstate.ActivityState
	Versions []definedVersion
}

type definedVersion struct {
	State     definitionstate.PublicationState
	Triggers  []string
	Condition any
	Actions   []ruleaction.Action
}

const noCondition = `{"kind":"group","combinator":"and","entries":[]}`

// jsonValue is the document raw holds.
func jsonValue(t *testing.T, raw string) any {
	t.Helper()
	var value any
	require.NoError(t, json.Unmarshal([]byte(raw), &value))
	return value
}

func definedRuleOf(t *testing.T, env *testhelper.TestEnv, id int64) definedRule {
	t.Helper()
	stored, err := env.Unscoped.Rule.Query().Where(rule.ID(id)).WithVersions(func(versions *ent.RuleVersionQuery) {
		versions.Order(ent.Asc(ruleversion.FieldVersion)).WithTriggers(func(triggers *ent.RuleVersionTriggerQuery) {
			triggers.Order(ent.Asc(ruleversiontrigger.FieldID))
		})
	}).Only(t.Context())
	require.NoError(t, err)
	versions := lo.Map(stored.Edges.Versions, func(v *ent.RuleVersion, _ int) definedVersion {
		condition, err := json.Marshal(v.Condition)
		require.NoError(t, err)
		triggers := lo.Map(v.Edges.Triggers, func(trigger *ent.RuleVersionTrigger, _ int) string { return trigger.Action })
		return definedVersion{v.PublicationState, triggers, jsonValue(t, string(condition)), v.Actions}
	})
	return definedRule{stored.Name, stored.ActivityState, versions}
}

func applyTag(name string) ruleaction.Action {
	return ruleaction.Action{Type: ruleaction.ApplyTag, Tag: name}
}

func removeTag(name string) ruleaction.Action {
	return ruleaction.Action{Type: ruleaction.RemoveTag, Tag: name}
}

func TestSiteRulesCreateMakesAnInactiveDraft(t *testing.T) {
	env := testhelper.Setup(t)
	rose := env.SiteActor(t, fixtures.RuleBookOwnerEmail)
	params := siteapi.SiteRulesCreateParams{WorkspaceID: eid(fixtures.RuleBookID)}
	form := fakeNewRuleForm(gofakeit.New(1))
	form.TriggerEvents = testhelper.RuleTriggerInputs[siteapi.RuleTriggerEventInput](t, systemevent.MessageClicked, "link_followed", systemevent.MessageClicked)
	form.Condition = siteapi.NewOptRuleConditionInput(testhelper.ConditionInput[siteapi.RuleConditionInput](t, vipCondition))
	form.Actions = []siteapi.SiteRuleActionInput{tagAction(siteapi.RuleActionTypeApplyTag, "clicker"), tagAction(siteapi.RuleActionTypeRemoveTag, "cold")}

	created, err := rose.SiteRulesCreate(t.Context(), form, params)

	require.NoError(t, err)
	assert.Equal(t, form.Name.Value, created.Name)
	assert.Equal(t, siteapi.RuleActivityStateInactive, created.ActivityState)
	assert.True(t, created.Live.Null, "a new Rule is not live")
	assert.True(t, created.ActivatedAt.Null)
	require.False(t, created.Draft.Null)
	draft := created.Draft.Value
	assert.Equal(t, int32(1), draft.Number)
	triggers := testhelper.RuleTriggerActions(t, draft.TriggerEvents)
	assert.Equal(t, []string{systemevent.MessageClicked, "link_followed"}, triggers, "a repeated Trigger event is kept once")
	actions := ruleActionTypes(draft.Actions)
	require.Equal(t, []siteapi.RuleActionType{siteapi.RuleActionTypeApplyTag, siteapi.RuleActionTypeRemoveTag}, actions)
	assert.Equal(t, "clicker", draft.Actions[0].Tag)
	assert.Equal(t, "cold", draft.Actions[1].Tag)
	condition := testhelper.JSONOf(t, &draft.Condition)
	assert.JSONEq(t, vipCondition, condition)
	stored := definedRuleOf(t, env, testhelper.Key(created.ID))
	vip := jsonValue(t, vipCondition)
	assert.Equal(t, definedRule{string(form.Name.Value), definitionstate.ActivityStateInactive, []definedVersion{{
		definitionstate.PublicationStateDraft, []string{systemevent.MessageClicked, "link_followed"}, vip,
		[]ruleaction.Action{applyTag("clicker"), removeTag("cold")},
	}}}, stored)
}

func TestSiteRulesPublishMakesTheDraftLive(t *testing.T) {
	env := testhelper.Setup(t)
	rose := env.SiteActor(t, fixtures.RuleBookOwnerEmail)
	params := siteapi.SiteRulesPublishParams{WorkspaceID: eid(fixtures.RuleBookID), RuleID: eid(fixtures.RuleBookDraftID)}

	published, err := rose.SiteRulesPublish(t.Context(), &siteapi.RevisionInput{Revision: 1}, params)

	require.NoError(t, err)
	assert.Equal(t, siteapi.RuleActivityStateActive, published.ActivityState)
	assert.False(t, published.ActivatedAt.Null)
	assert.True(t, published.Draft.Null)
	require.False(t, published.Live.Null)
	assert.Equal(t, int32(1), published.Live.Value.Number)
	assert.Equal(t, "newcomer", published.Live.Value.Actions[0].Tag)
	stored := storedRuleOf(t, env, fixtures.RuleBookDraftID)
	assert.Equal(t, storedRule{fixtures.RuleBookDraftName, definitionstate.ActivityStateActive, []definitionstate.PublicationState{definitionstate.PublicationStateLive}}, stored)
}

// An edit of a live Rule is a draft above it: the live version goes on acting as it did.
func TestSiteRulesUpdateOfAnActiveRuleIsADraft(t *testing.T) {
	env := testhelper.Setup(t)
	rose := env.SiteActor(t, fixtures.RuleBookOwnerEmail)
	params := siteapi.SiteRulesUpdateParams{WorkspaceID: eid(fixtures.RuleBookID), RuleID: eid(fixtures.RuleBookActiveID)}
	form := fakeRuleForm(gofakeit.New(1))
	form.TriggerEvents = []siteapi.RuleTriggerEventInput{ruleTrigger("book_finished")}

	updated, err := rose.SiteRulesUpdate(t.Context(), form, params)

	require.NoError(t, err)
	assert.Equal(t, form.Name, updated.Name)
	assert.Equal(t, siteapi.RuleActivityStateActive, updated.ActivityState)
	require.False(t, updated.Draft.Null)
	assert.Equal(t, int32(2), updated.Draft.Value.Number)
	drafted := testhelper.RuleTriggerActions(t, updated.Draft.Value.TriggerEvents)
	assert.Equal(t, []string{"book_finished"}, drafted)
	assert.Equal(t, form.Actions[0].Tag, updated.Draft.Value.Actions[0].Tag)
	assert.Equal(t, int32(1), updated.Live.Value.Number)
	live := testhelper.RuleTriggerActions(t, updated.Live.Value.TriggerEvents)
	assert.Equal(t, []string{"book_read", "book_opened"}, live)
	liveActions := ruleActionTypes(updated.Live.Value.Actions)
	assert.Equal(t, []siteapi.RuleActionType{siteapi.RuleActionTypeApplyTag, siteapi.RuleActionTypeRemoveTag}, liveActions)
	stored := definedRuleOf(t, env, fixtures.RuleBookActiveID)
	vip, none, applied := jsonValue(t, vipCondition), jsonValue(t, noCondition), applyTag(form.Actions[0].Tag)
	assert.Equal(t, definedRule{string(form.Name), definitionstate.ActivityStateActive, []definedVersion{
		{
			definitionstate.PublicationStateLive, []string{"book_read", "book_opened"}, vip,
			[]ruleaction.Action{applyTag("reader"), removeTag("cold")},
		},
		{definitionstate.PublicationStateDraft, []string{"book_finished"}, none, []ruleaction.Action{applied}},
	}}, stored)
}

func TestSiteRulesDeactivateKeepsTheLiveVersion(t *testing.T) {
	env := testhelper.Setup(t)
	rose := env.SiteActor(t, fixtures.RuleBookOwnerEmail)
	params := siteapi.SiteRulesDeactivateParams{WorkspaceID: eid(fixtures.RuleBookID), RuleID: eid(fixtures.RuleBookActiveID)}

	deactivated, err := rose.SiteRulesDeactivate(t.Context(), params)

	require.NoError(t, err)
	assert.Equal(t, siteapi.RuleActivityStateInactive, deactivated.ActivityState)
	assert.Equal(t, int32(1), deactivated.Live.Value.Number)
	assert.Equal(t, siteapi.SitePublicationDecisionResume, deactivated.PublicationDecision)
	stored := storedRuleOf(t, env, fixtures.RuleBookActiveID)
	assert.Equal(t, storedRule{fixtures.RuleBookActiveName, definitionstate.ActivityStateInactive, []definitionstate.PublicationState{definitionstate.PublicationStateLive}}, stored)
}

// A Rule reads the number and the count tests of a Condition, which it shares with a Segment.
func TestSiteRulesCreateTakesACondition(t *testing.T) {
	for name, entry := range map[string]string{
		"a number property of its Event": `{"kind":"property","of":{"kind":"trigger"},"key":"score","test":{"kind":"number","operator":"gte","value":9}}`,
		"a count of Events":              `{"kind":"event","selection":{"kind":"customer","action":"pricing_viewed"},"operator":"atLeast","times":2,"withinDays":7}`,
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			rose := env.SiteActor(t, fixtures.RuleBookOwnerEmail)
			params := siteapi.SiteRulesCreateParams{WorkspaceID: eid(fixtures.RuleBookID)}
			form := fakeNewRuleForm(gofakeit.New(1))
			form.Condition = siteapi.NewOptRuleConditionInput(ruleConditionOf(t, entry))

			created, err := rose.SiteRulesCreate(t.Context(), form, params)

			require.NoError(t, err)
			saved := testhelper.JSONOf(t, &created.Draft.Value.Condition)
			group := testhelper.GroupOf(t, conditiontree.And, entry)
			assert.JSONEq(t, group, saved)
			stored := definedRuleOf(t, env, testhelper.Key(created.ID))
			want := jsonValue(t, group)
			assert.Equal(t, want, stored.Versions[0].Condition)
		})
	}
}

// A Condition is refused at the test that is wrong, in words. A text test of a Custom field reads its operand
// as the field's type, as a Segment does (ADR 0247): courses_completed is a number, and "ten" is none.
func TestSiteRulesCreateRefusesAConditionAtItsWrongTest(t *testing.T) {
	for name, tc := range map[string]struct{ entry, field, detail string }{
		"an unknown Custom field": {
			`{"kind":"customField","key":"no_such_field","test":{"kind":"text","operator":"eq","value":"x"}}`,
			"condition.entries[0]", "no_such_field",
		},
		"an operand the field does not read": {
			`{"kind":"customField","key":"courses_completed","test":{"kind":"text","operator":"eq","value":"ten"}}`,
			"condition.entries[0]", "ten",
		},
		"a count of at least none": {
			`{"kind":"event","selection":{"kind":"customer","action":"pricing_viewed"},"operator":"atLeast","times":0}`,
			"condition.entries[0]", "1",
		},
		// An event test whose filter names a Tag the Workspace does not have (ADR 0153).
		"a filter that names an unknown Tag": {
			`{"kind":"event","selection":{"kind":"system","action":"contact.tagged","channels":[]},"operator":"atLeast","times":1,
				"filter":{"kind":"group","combinator":"and","entries":[{"kind":"property","key":"tag","test":{"kind":"text","operator":"eq","value":"no-such-tag"}}]}}`,
			"condition.entries[0].filter.entries[0]", `the filter names an unknown Tag "no-such-tag"`,
		},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			rose := env.SiteActor(t, fixtures.RuleBookOwnerEmail)
			params := siteapi.SiteRulesCreateParams{WorkspaceID: eid(fixtures.RuleBookID)}
			form := fakeNewRuleForm(gofakeit.New(1))
			form.Condition = siteapi.NewOptRuleConditionInput(ruleConditionOf(t, tc.entry))

			_, err := rose.SiteRulesCreate(t.Context(), form, params)

			refused := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
			require.Equal(t, []string{tc.field}, lo.Keys(refused.Fields))
			assert.Contains(t, refused.Fields[tc.field], tc.detail)
		})
	}
}

// The refusal of an edit leaves the Rule as it was: neither its name nor a draft is saved.
func TestSiteRulesUpdateRefusedAtItsConditionSavesNothing(t *testing.T) {
	env := testhelper.Setup(t)
	rose := env.SiteActor(t, fixtures.RuleBookOwnerEmail)
	params := siteapi.SiteRulesUpdateParams{WorkspaceID: eid(fixtures.RuleBookID), RuleID: eid(fixtures.RuleBookActiveID)}
	form := fakeRuleForm(gofakeit.New(1))
	form.Condition = ruleConditionOf(t, `{"kind":"customField","key":"courses_completed","test":{"kind":"text","operator":"eq","value":"ten"}}`)

	_, err := rose.SiteRulesUpdate(t.Context(), form, params)

	refused := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	assert.Equal(t, []string{"condition.entries[0]"}, lo.Keys(refused.Fields))
	stored := storedRuleOf(t, env, fixtures.RuleBookActiveID)
	assert.Equal(t, storedRule{fixtures.RuleBookActiveName, definitionstate.ActivityStateActive, []definitionstate.PublicationState{definitionstate.PublicationStateLive}}, stored)
}

func TestSiteRulesOfAnotherWorkspaceAreNotFound(t *testing.T) {
	for name, call := range map[string]func(context.Context, *siteapi.Client) error{
		"read": func(ctx context.Context, john *siteapi.Client) error {
			_, err := john.SiteRulesGet(ctx, siteapi.SiteRulesGetParams{WorkspaceID: eid(fixtures.AcmeID), RuleID: eid(fixtures.RuleGlobexID)})
			return err
		},
		"publish": func(ctx context.Context, john *siteapi.Client) error {
			_, err := john.SiteRulesPublish(ctx, &siteapi.RevisionInput{Revision: 1},
				siteapi.SiteRulesPublishParams{WorkspaceID: eid(fixtures.AcmeID), RuleID: eid(fixtures.RuleGlobexID)})
			return err
		},
		"Firings": func(ctx context.Context, john *siteapi.Client) error {
			_, err := john.SiteRuleFiringsList(ctx, siteapi.SiteRuleFiringsListParams{WorkspaceID: eid(fixtures.AcmeID), RuleID: eid(fixtures.RuleGlobexID)})
			return err
		},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			john := env.SiteActor(t, fixtures.OwnerJohnEmail)

			err := call(t.Context(), john)

			testhelper.SiteRefusal(t, err, http.StatusNotFound)
		})
	}
}

func TestSiteRuleFiringsShowWhatEachActionDid(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteRuleFiringsListParams{WorkspaceID: eid(fixtures.AcmeID), RuleID: eid(fixtures.RuleTagClickedID)}

	firings, err := john.SiteRuleFiringsList(t.Context(), params)

	require.NoError(t, err)
	ids := lo.Map(firings.Items, func(f siteapi.RuleFiringResource, _ int) siteapi.EntityID { return f.ID })
	require.Equal(t, []siteapi.EntityID{eid(fixtures.RuleFiringPendingID), eid(fixtures.RuleFiringDoneID)}, ids, "newest first")
	pending, done := firings.Items[0], firings.Items[1]
	assert.Empty(t, pending.Results)
	assert.False(t, pending.CompletedAt.IsSet())
	assert.True(t, done.CompletedAt.IsSet())
	assert.Equal(t, eid(fixtures.ContactAliceID), done.ContactID)
	assert.Equal(t, "rule_click", done.Action)
	types := lo.Map(done.Results, func(r siteapi.RuleActionResult, _ int) siteapi.RuleActionType { return r.Type })
	require.Equal(t, []siteapi.RuleActionType{siteapi.RuleActionTypeApplyTag}, types)
	assert.Equal(t, siteapi.RuleActionStatusSucceeded, done.Results[0].Status)
}

func TestSiteRuleFiringsFilterBeforePaging(t *testing.T) {
	for name, tc := range map[string]struct {
		event, search string
		want          []siteapi.EntityID
	}{
		"event and partial action label": {fixtures.RuleFiringDoneAction, "PLY Ta", []siteapi.EntityID{eid(fixtures.RuleFiringDoneID)}},
		"stored action type":             {"", "apply_tag", []siteapi.EntityID{eid(fixtures.RuleFiringDoneID)}},
		"another event":                  {"other_event", "tag", []siteapi.EntityID{}},
		"unknown action":                 {"", "missing", []siteapi.EntityID{}},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			john := env.SiteActor(t, fixtures.OwnerJohnEmail)
			params := siteapi.SiteRuleFiringsListParams{
				WorkspaceID: eid(fixtures.AcmeID), RuleID: eid(fixtures.RuleTagClickedID), PageSize: siteapi.NewOptInt32(1),
				Action: siteapi.NewOptString(tc.event), Search: siteapi.NewOptString(tc.search),
			}

			firings, err := john.SiteRuleFiringsList(t.Context(), params)

			require.NoError(t, err)
			ids := lo.Map(firings.Items, func(f siteapi.RuleFiringResource, _ int) siteapi.EntityID { return f.ID })
			assert.Equal(t, tc.want, ids)
		})
	}
}
