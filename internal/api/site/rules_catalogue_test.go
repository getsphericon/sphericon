package site_test

import (
	"net/http"
	"testing"

	"github.com/brianvoe/gofakeit/v7"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/rule"
	"github.com/getsphericon/sphericon/ent/rulefiring"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/rules"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/kernel/linktarget"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

// A Contact who confirms after unsubscribing returns: the Rule whose filter names the source they return to
// fires for them and the Rule of another source does not. A confirmation of a Contact who never left is no
// return and fires nothing.
func TestAnEmailReturnFiresTheRuleOfItsSource(t *testing.T) {
	for name, tc := range map[string]struct {
		contact int64
		email   string
		fired   []int64
	}{
		"a Contact who left":  {fixtures.ContactRuleReturnsLiaID, fixtures.ContactRuleReturnsLiaEmail, []int64{fixtures.RuleReturnsEverythingID}},
		"a Contact who never": {fixtures.ContactRuleReturnsRonID, fixtures.ContactRuleReturnsRonEmail, []int64{}},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			url, err := env.Tracker.ConfirmURL(linktarget.Confirmation{Destination: tc.email, WorkspaceID: fixtures.RuleReturnsID, ContactID: tc.contact})
			require.NoError(t, err)
			params := siteapi.SitePublicConfirmationsPerformParams{Token: tokenAfter(t, url, "/e/confirm/")}

			err = env.SiteAnonymous(t).SitePublicConfirmationsPerform(t.Context(), params)
			env.PerformEnqueuedJobs(t, jobs.EvaluateRulesArgs{}, rules.ActionsArgs{})

			require.NoError(t, err)
			firings := env.Unscoped.RuleFiring.Query().
				Where(rulefiring.WorkspaceID(fixtures.RuleReturnsID), rulefiring.ContactID(tc.contact), rulefiring.Action(systemevent.EmailResubscribed)).
				AllX(t.Context())
			fired := lo.Map(firings, func(f *ent.RuleFiring, _ int) int64 { return f.RuleID })
			assert.Equal(t, tc.fired, fired)
		})
	}
}

// Publishing settles the Channels a System event may come over, for a Trigger event that chose none.
func TestSiteRulesPublishSettlesTheChannelsOfATriggerEvent(t *testing.T) {
	env := testhelper.Setup(t)
	rose := env.SiteActor(t, fixtures.RuleBookOwnerEmail)
	params := siteapi.SiteRulesPublishParams{WorkspaceID: eid(fixtures.RuleReturnsID), RuleID: eid(fixtures.RuleReturnsUnpublishedID)}

	// test writes: publishing is the operation under test.
	published, err := rose.SiteRulesPublish(t.Context(), &siteapi.RevisionInput{Revision: 1}, params)

	require.NoError(t, err)
	trigger := published.Live.Value.TriggerEvents[0].Selection.OneOf.RuleSystemEventSelection
	assert.Equal(t, []siteapi.ChannelStateChannel{siteapi.ChannelStateChannelEmail}, trigger.Channels)
	stored := env.Unscoped.Rule.Query().Where(rule.ID(fixtures.RuleReturnsUnpublishedID)).WithLiveVersion(func(live *ent.RuleVersionQuery) {
		live.WithTriggers()
	}).OnlyX(t.Context())
	snapshot := stored.LiveVersion().Edges.Triggers[0].ChannelSnapshot
	assert.Equal(t, []channels.Channel{channels.Email}, snapshot)
}

// What became of a sent message is no Trigger event of a Rule, and neither is a customer's event that takes
// the name of one.
func TestSiteRuleRefusesADeliveryAsItsTriggerEvent(t *testing.T) {
	for name, selection := range map[string]map[string]any{
		"the System event":                  {"kind": "system", "action": systemevent.EmailDelayed},
		"a customer's event named like one": {"kind": "customer", "action": " EMAIL.Delivered "},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			rose := env.SiteActorVia(t, fixtures.RuleBookOwnerEmail, siteapi.WithRequestEditor(testhelper.EditBody(func(body map[string]any) {
				body["triggerEvents"] = []map[string]any{{"selection": selection}}
			})))
			params := siteapi.SiteRulesCreateParams{WorkspaceID: eid(fixtures.RuleBookID)}
			form := fakeNewRuleForm(gofakeit.New(1))

			_, err := rose.SiteRulesCreate(t.Context(), form, params)

			refused := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
			assert.Equal(t, []string{"triggerEvents[0].selection.action"}, lo.Keys(refused.Fields))
		})
	}
}
