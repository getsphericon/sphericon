package external_test

import (
	"net/http"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/rulefiring"
	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contacts"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/notifies"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/rules"
	"github.com/getsphericon/sphericon/internal/domain/sending/knownhosts"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// #748: a token with only the read and write scopes edits an active Rule's Trigger events,
// Condition and Actions. The edit is a draft, and the Rule keeps firing on its live version
// until a token with automations:publish publishes it (ADR 0065).
func TestAnAuthoringTokenCannotChangeWhatAnActiveRuleDoes(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	author := env.ExternalScoped(t, apitokens.ScopeAutomationsRead, apitokens.ScopeAutomationsWrite)
	id := entityIDString(fixtures.RuleVipOnlyID)

	res, err := author.RulesUpdate(ctx, &externalapi.UpdateRuleInput{TriggerEvents: testhelper.RuleTriggerInputs[externalapi.RuleTriggerEventInput](t, "rule_vip", "anything"),
		Condition: externalapi.NewOptRuleConditionInput(testhelper.ConditionInput[externalapi.RuleConditionInput](t, `{"kind":"group","combinator":"and","entries":[]}`)),
		Actions:   []externalapi.RuleActionInput{applyTagAction("hijacked")},
	}, externalapi.RulesUpdateParams{RuleId: id, IfMatch: testhelper.ETag(env.RuleRevision(ctx, t, testhelper.Key(id)))})
	require.NoError(t, err)
	live, _ := res.Response.Live.Get()
	draft, drafted := res.Response.Draft.Get()
	require.True(t, drafted)
	liveActions := testhelper.RuleTriggerActions(t, live.TriggerEvents)
	assert.Equal(t, []string{"rule_vip"}, liveActions)
	tag1 := applyTagOf(t, &live.Actions[0])
	assert.Equal(t, "rule-vip-seen", tag1)
	draftActions := testhelper.RuleTriggerActions(t, draft.TriggerEvents)
	assert.Equal(t, []string{"rule_vip", "anything"}, draftActions)
	tag2 := applyTagOf(t, &draft.Actions[0])
	assert.Equal(t, "hijacked", tag2)

	m := rules.New(env.Cipher, env.Bus, testhelper.Module[*contacts.Module](env), testhelper.Module[*knownhosts.Module](env), testhelper.Module[*notifies.Module](env), nil, time.Now)
	s := env.DB.Scoped(fixtures.AcmeID)
	// test writes: Evaluate runs the live rule version against the Event, which the test asserts
	bob, err := m.Evaluate(ctx, s, rules.Event{ContactID: fixtures.ContactBobID, Action: "rule_vip", SourceID: "evt-748-bob", RecordedAt: time.Now()})
	require.NoError(t, err)
	assert.Empty(t, bob, "the live Condition still needs the vip Tag")
	// test writes: Evaluate runs the live rule version against the Event, which the test asserts
	alice, err := m.Evaluate(ctx, s, rules.Event{ContactID: fixtures.ContactAliceID, Action: "rule_vip", SourceID: "evt-748-alice", RecordedAt: time.Now()})
	require.NoError(t, err)
	firing, err := env.Unscoped.RuleFiring.Query().Where(rulefiring.SourceID("evt-748-alice")).Only(ctx)
	require.NoError(t, err)
	require.Equal(t, []int64{firing.ID}, alice)
	runs, err := m.FiringActions(ctx, s, firing)
	require.NoError(t, err)
	assert.Equal(t, "rule-vip-seen", runs[0].Tag, "the Firing runs the live Actions")

	_, err = author.RulesPublish(ctx, externalapi.RulesPublishParams{RuleId: id, IfMatch: testhelper.ETag(env.RuleRevision(ctx, t, testhelper.Key(id)))})
	testhelper.ExternalRefusal(t, err, http.StatusForbidden)

	publisher := env.ExternalScoped(t, apitokens.ScopeAutomationsPublish)
	now, err := publisher.RulesPublish(ctx, externalapi.RulesPublishParams{RuleId: id, IfMatch: testhelper.ETag(env.RuleRevision(ctx, t, testhelper.Key(id)))})
	require.NoError(t, err)
	newLive, _ := now.Response.Live.Get()
	assert.EqualValues(t, 2, newLive.Number)
	tag3 := applyTagOf(t, &newLive.Actions[0])
	assert.Equal(t, "hijacked", tag3)
	assert.True(t, now.Response.Draft.Null)
}

// Revert is authoring: it drops the draft with the write scope, and refuses a Rule with nothing
// to revert.
func TestExternalRevertDropsTheDraft(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	id := entityIDString(fixtures.RuleTagClickedID)

	reader := env.ExternalScoped(t, apitokens.ScopeAutomationsRead)
	_, err := reader.RulesRevert(ctx, externalapi.RulesRevertParams{RuleId: id, IfMatch: testhelper.ETag(env.RuleRevision(ctx, t, testhelper.Key(id)))})
	testhelper.ExternalRefusal(t, err, http.StatusForbidden)

	author := env.ExternalScoped(t, apitokens.ScopeAutomationsWrite)
	res, err := author.RulesRevert(ctx, externalapi.RulesRevertParams{RuleId: id, IfMatch: testhelper.ETag(env.RuleRevision(ctx, t, testhelper.Key(id)))})
	require.NoError(t, err)
	assert.True(t, res.Response.Draft.Null)
	live, _ := res.Response.Live.Get()
	tag4 := applyTagOf(t, &live.Actions[0])
	assert.Equal(t, "rule-clicked", tag4)

	_, err = author.RulesRevert(ctx, externalapi.RulesRevertParams{RuleId: id, IfMatch: testhelper.ETag(env.RuleRevision(ctx, t, testhelper.Key(id)))})
	testhelper.ExternalRefusal(t, err, http.StatusConflict)
}
