package site_test

import (
	"context"
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	externalapi "github.com/getsphericon/sphericon/gen/external"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/rules"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/usecase/unsubscriberecording"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/ruleaction"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendingsource"
)

// refusingOptOuter refuses every Record opt-out, as the use case refuses a source it cannot record.
type refusingOptOuter struct{}

func (refusingOptOuter) OptOut(context.Context, *ent.Scoped, rules.OptOutInput) (rules.OptOutOutcome, error) {
	return rules.OptOutOutcome{}, unsubscriberecording.ErrUnknownAutomation
}

// A Rule Action's refusal is one stored result that the console reads in the Instance's language and
// the external API in English (ADR 0381).
func TestARuleActionsRefusalReadsInEachSurfacesLanguage(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithLocale(t, "ru"))
	ctx := t.Context()
	s := env.DB.Scoped(fixtures.AcmeID)
	m := testhelper.Module[*rules.Module](env)
	// test writes: a Rule with a Record opt-out, whose refusal is the result under test
	rule, err := m.Create(ctx, s, rules.CreateInput{
		Name: "Opt out", TriggerEvents: testhelper.RuleMatchers("plan_chosen"),
		Actions: []ruleaction.Action{{Type: ruleaction.RecordOptOut, Channel: channels.Email, SendingSource: sendingsource.Everything()}},
	})
	require.NoError(t, err)
	// test writes: only a published Rule fires
	_, err = m.Publish(ctx, s, rule.ID, env.RuleRevision(ctx, t, rule.ID))
	require.NoError(t, err)
	// test writes: evaluating the Event, as the Event's job does
	fired, err := m.Evaluate(ctx, s, rules.Event{ContactID: fixtures.ContactBobID, Action: "plan_chosen", SourceID: "evt-words", RecordedAt: time.Now().Add(time.Minute)})
	require.NoError(t, err)
	// test writes: running the Firing's Actions, as the Actions job does, is the step under test
	require.NoError(t, rules.NewRunner(m, nil, refusingOptOuter{}).Run(ctx, s, fired[0]))

	console, err := env.SiteActor(t, fixtures.OwnerJohnEmail).SiteRuleFiringsList(ctx, siteapi.SiteRuleFiringsListParams{
		WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID), RuleID: testhelper.EID[siteapi.EntityID](rule.ID),
	})
	require.NoError(t, err)
	external, err := env.ExternalScoped(t, apitokens.ScopeAutomationsRead).RuleFiringsList(ctx, externalapi.RuleFiringsListParams{RuleID: testhelper.EID[externalapi.EntityID](rule.ID)})
	require.NoError(t, err)

	said := lo.Map(console.Items[0].Results, func(r siteapi.RuleActionResult, _ int) string { return r.Detail.Or("") })
	assert.Equal(t, []string{"sendingSource не указывает ни на одну автоматизацию этого отправителя"}, said)
	answered := lo.Map(external.Items[0].Results, func(r externalapi.RuleActionResult, _ int) string { return r.Detail.Or("") })
	assert.Equal(t, []string{"sendingSource names no automation of this workspace"}, answered)
}
