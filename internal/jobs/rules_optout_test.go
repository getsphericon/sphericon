package jobs_test

import (
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/unsubscribe"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contactconsent"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/rules"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events/contactevents"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/automationstep"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/ruleaction"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendingsource"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

// recordOptOut is a Record opt-out Action of a Rule on the Channel, leaving the source.
func recordOptOut(channel channels.Channel, source sendingsource.Source) ruleaction.Action {
	return ruleaction.Action{Type: ruleaction.RecordOptOut, OptOutMember: ruleaction.OptOutMember{Channel: channel, SendingSource: source}}
}

// emailOptOuts are the opt-outs of the Contact's email Destination that stand.
func emailOptOuts(t *testing.T, env *testhelper.TestEnv, contactID int64) []contactconsent.OptOut {
	t.Helper()
	consent, err := testhelper.Module[*contactconsent.Module](env).Read(t.Context(), env.DB.Scoped(fixtures.AcmeID), contactID)
	require.NoError(t, err)
	for _, c := range consent.Channels {
		if c.Channel == channels.Email {
			return c.OptOuts
		}
	}
	return nil
}

func TestARulesRecordOptOutLeavesTheSourceAsAnActionAndAFiringAgainRecordsNothing(t *testing.T) {
	env := testhelper.Setup(t)
	setFieldRule(t, env, recordOptOut(channels.Email, sendingsource.Everything()))

	f := fireOn(t, env, fixtures.ContactBobID, "evt-1", nil)

	assert.Equal(t, []ruleaction.Result{{Type: ruleaction.RecordOptOut, Status: ruleaction.Succeeded}}, f.Results)
	assert.NotNil(t, f.CompletedAt, "the Firing is done")
	optOuts := emailOptOuts(t, env, fixtures.ContactBobID)
	sources := lo.Map(optOuts, func(o contactconsent.OptOut, _ int) sendingsource.Source { return o.Source })
	vias := lo.Map(optOuts, func(o contactconsent.OptOut, _ int) unsubscribe.Via { return lo.FromPtr(o.Via) })
	assert.Equal(t, []sendingsource.Source{sendingsource.Everything()}, sources)
	assert.Equal(t, []unsubscribe.Via{unsubscribe.ViaAction}, vias, "the Contact's page says that an Action recorded it")

	second := fireOn(t, env, fixtures.ContactBobID, "evt-2", nil)

	assert.Equal(t, ruleaction.Succeeded, second.Results[0].Status, "an opt-out that stands is a success")
	again := emailOptOuts(t, env, fixtures.ContactBobID)
	assert.Equal(t, optOuts, again, "no second opt-out")
	unsubscribed := testhelper.Queued[*contactevents.EmailUnsubscribed](t, env, systemevent.EmailUnsubscribed)
	emails := lo.Map(unsubscribed, func(e *contactevents.EmailUnsubscribed, _ int) string { return e.Email })
	assert.Equal(t, []string{fixtures.ContactBobEmail}, emails, "no second email.unsubscribed")
}

func TestARulesRecordOptOutOfAnAutomationNamesItOnTheEvent(t *testing.T) {
	env := testhelper.Setup(t)
	setFieldRule(t, env, recordOptOut(channels.Email, sendingsource.Automation(fixtures.AutomationWelcomeSeriesID)))

	fireOn(t, env, fixtures.ContactBobID, "evt-1", nil)

	unsubscribed := testhelper.Queued[*contactevents.EmailUnsubscribed](t, env, systemevent.EmailUnsubscribed)
	automations := lo.Map(unsubscribed, func(e *contactevents.EmailUnsubscribed, _ int) int64 { return e.AutomationID })
	assert.Equal(t, []int64{fixtures.AutomationWelcomeSeriesID}, automations)
}

func TestARulesRecordOptOutOfAContactWithNoDestinationIsSkippedAndTheLaterActionsRun(t *testing.T) {
	env := testhelper.Setup(t)
	setFieldRule(t, env,
		recordOptOut(channels.SMS, sendingsource.Everything()),
		setField(fixtures.CustomFieldAcmePlanKey, literal("pro")))

	f := fireOn(t, env, fixtures.ContactBobID, "evt-1", nil)

	assert.Equal(t, []ruleaction.Result{
		{Type: ruleaction.RecordOptOut, Status: ruleaction.Skipped, Detail: string(automationstep.SkipNoDestination)},
		{Type: ruleaction.SetField, Status: ruleaction.Succeeded},
	}, f.Results)
	plan := fieldOf(t, env, fixtures.CustomFieldAcmePlanKey)
	assert.Equal(t, "pro", plan)
}

func TestARulesRecordOptOutIsRefusedWhenSavedForASourceTheChannelDoesNotTakeOrAnAutomationOfAnotherWorkspace(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	s := env.DB.Scoped(fixtures.AcmeID)
	m := testhelper.Module[*rules.Module](env)
	create := func(a ruleaction.Action) error {
		// test writes: the save under test of a Rule with a Record opt-out
		_, err := m.Create(ctx, s, rules.CreateInput{Name: "Opt out", TriggerEvents: []string{"plan_chosen"}, Actions: []ruleaction.Action{a}})
		return err
	}

	require.ErrorIs(t, create(recordOptOut(channels.SMS, sendingsource.Broadcasts())), rules.ErrInvalid, "sms takes everything only")
	require.ErrorIs(t, create(recordOptOut(channels.Telegram, sendingsource.Automation(fixtures.AutomationWelcomeSeriesID))), rules.ErrInvalid, "telegram takes everything only")
	require.ErrorIs(t, create(recordOptOut(channels.Email, sendingsource.Source{})), rules.ErrInvalid, "a source is named")
	require.ErrorIs(t, create(recordOptOut("fax", sendingsource.Everything())), rules.ErrInvalid, "the Channel is known")
	require.ErrorIs(t, create(recordOptOut(channels.Email, sendingsource.Automation(999999))), rules.ErrInvalid, "an Automation the Workspace does not have")
	require.NoError(t, create(recordOptOut(channels.Email, sendingsource.Automation(fixtures.AutomationWelcomeSeriesID))))
	require.NoError(t, create(recordOptOut(channels.Telegram, sendingsource.Everything())))
}
