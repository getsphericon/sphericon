package jobs_test

import (
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contactconsent"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events/contactevents"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/automationstep"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/ruleaction"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendingsource"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
	"github.com/getsphericon/sphericon/internal/vocabulary/unsubscribevia"
)

// recordOptOut is a Record opt-out Action of a Rule on the Channel, leaving the source.
func recordOptOut(channel channels.Channel, source sendingsource.Source) ruleaction.Action {
	return ruleaction.Action{Type: ruleaction.RecordOptOut, Channel: channel, SendingSource: source}
}

// actionOptOuts are the sources of the opt-outs of the Contact's email Destination that an Action
// recorded and that stand.
func actionOptOuts(t *testing.T, env *testhelper.TestEnv, contactID int64) []sendingsource.Source {
	t.Helper()
	consent, err := testhelper.Module[*contactconsent.Module](env).Read(t.Context(), scoped.New(env.DB, fixtures.AcmeID), contactID)
	require.NoError(t, err)
	var sources []sendingsource.Source
	for i := range consent.Channels {
		if consent.Channels[i].Channel != channels.Email {
			continue
		}
		for _, o := range consent.Channels[i].OptOuts {
			if lo.FromPtr(o.Via) == unsubscribevia.Action {
				sources = append(sources, o.Source)
			}
		}
	}
	return sources
}

func TestARulesRecordOptOutLeavesTheSourceAsAnActionAndAFiringAgainRecordsNothing(t *testing.T) {
	env := testhelper.Setup(t)
	setFieldRule(t, env, recordOptOut(channels.Email, sendingsource.Everything()))

	f := fireOn(t, env, fixtures.ContactBobID, "evt-1", nil)

	assert.Equal(t, []ruleaction.Result{{Type: ruleaction.RecordOptOut, Status: ruleaction.Succeeded}}, f.Results)
	assert.NotNil(t, f.CompletedAt, "the Firing is done")
	recorded := actionOptOuts(t, env, fixtures.ContactBobID)
	assert.Equal(t, []sendingsource.Source{sendingsource.Everything()}, recorded, "the Contact's page says that an Action recorded it")

	second := fireOn(t, env, fixtures.ContactBobID, "evt-2", nil)

	assert.Equal(t, ruleaction.Succeeded, second.Results[0].Status, "an opt-out that stands is a success")
	again := actionOptOuts(t, env, fixtures.ContactBobID)
	assert.Equal(t, recorded, again, "no second opt-out")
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

func TestARulesRecordOptOutOfATopicNamesItOnTheEventAndLeavesTheChannelStateAlone(t *testing.T) {
	env := testhelper.Setup(t)
	setFieldRule(t, env, recordOptOut(channels.Email, sendingsource.Topic(fixtures.TopicPromotionsID)))

	f := fireOn(t, env, fixtures.ContactBobID, "evt-1", nil)

	assert.Equal(t, []ruleaction.Result{{Type: ruleaction.RecordOptOut, Status: ruleaction.Succeeded}}, f.Results)
	recorded := actionOptOuts(t, env, fixtures.ContactBobID)
	assert.Equal(t, []sendingsource.Source{sendingsource.Topic(fixtures.TopicPromotionsID)}, recorded)
	unsubscribed := testhelper.Queued[*contactevents.EmailUnsubscribed](t, env, systemevent.EmailUnsubscribed)
	published := lo.Map(unsubscribed, func(e *contactevents.EmailUnsubscribed, _ int) [2]any {
		return [2]any{e.SendingSource, e.TopicID}
	})
	assert.Equal(t, [][2]any{{sendingsource.KindTopic, int64(fixtures.TopicPromotionsID)}}, published)
}

func TestARulesRecordOptOutOfWhatsAppOptsTheContactsNumberOut(t *testing.T) {
	env := testhelper.Setup(t)
	setFieldRule(t, env, recordOptOut(channels.WhatsApp, sendingsource.Everything()))

	f := fireOn(t, env, fixtures.ContactTexterID, "evt-1", nil)

	assert.Equal(t, []ruleaction.Result{{Type: ruleaction.RecordOptOut, Status: ruleaction.Succeeded}}, f.Results)
	env.QueuedOne(t, systemevent.WhatsappUnsubscribed, map[string]any{
		"phone": fixtures.ContactTexterPhone, "contactId": fixtures.ContactTexterID, "via": "action", "scope": "everything",
	})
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
