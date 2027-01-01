package automations_test

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/automations"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/versioneddefinition"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/automationstep"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/definitionstate"
	"github.com/getsphericon/sphericon/internal/vocabulary/eventmatcher"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

// Which `sms.` Events may start, end or complete an Automation (#1032): what the person does, not
// what the send infrastructure records. And the SMS step's checks (ADR 0081): what a save and
// Publish refuse.

func TestSmsReceivedTriggersExitsAndCompletesButSmsSentDoesNot(t *testing.T) {
	env := testhelper.Setup(t)
	s := scoped.New(env.DB, fixtures.AcmeID)
	m := testhelper.Module[*automations.Module](env)
	received, confirmed, sent := systemevent.SmsReceived, systemevent.SmsConfirmed, systemevent.MessageSent

	// test writes: the Create under test: it accepts the sms Events that are what the person does as a Trigger, an exit and a goal
	onReply, err := m.Create(t.Context(), s, automations.CreateInput{
		Name: "Reply", Trigger: automations.EventTrigger{Matcher: eventmatcher.Matcher{Action: received}}, ExitEvents: []eventmatcher.Matcher{{Action: systemevent.ContactTagged}}, GoalEvent: &eventmatcher.Matcher{Action: confirmed},
	})
	require.NoError(t, err)
	assert.NotZero(t, onReply.ID)
	// test writes: the Create under test: it accepts the sms Events that are what the person does as a Trigger, an exit and a goal
	ending, err := m.Create(t.Context(), s, automations.CreateInput{
		Name: "Ends on a reply", Trigger: automations.EventTrigger{Matcher: eventmatcher.Matcher{Action: confirmed}}, ExitEvents: []eventmatcher.Matcher{{Action: received}},
	})
	require.NoError(t, err)
	assert.NotZero(t, ending.ID)

	// test writes: the Create under test: it refuses message.sent as a Trigger
	_, err = m.Create(t.Context(), s, automations.CreateInput{Name: "Sent", Trigger: automations.EventTrigger{Matcher: eventmatcher.Matcher{Action: sent}}, ExitEvents: []eventmatcher.Matcher{}})
	require.ErrorIs(t, err, automations.ErrInvalidTrigger)
	// test writes: the Create under test: it refuses message.sent as an exit
	_, err = m.Create(t.Context(), s, automations.CreateInput{Name: "Exit", Trigger: automations.EventTrigger{Matcher: eventmatcher.Matcher{Action: received}}, ExitEvents: []eventmatcher.Matcher{{Action: sent}}})
	require.ErrorIs(t, err, automations.ErrInvalidExitEvent)
	// test writes: the Create under test: it refuses message.sent as a goal
	_, err = m.Create(t.Context(), s, automations.CreateInput{Name: "Goal", Trigger: automations.EventTrigger{Matcher: eventmatcher.Matcher{Action: received}}, ExitEvents: []eventmatcher.Matcher{}, GoalEvent: &eventmatcher.Matcher{Action: sent}})
	require.ErrorIs(t, err, automations.ErrInvalidGoalEvent)
}

// A delivery report of a text is the person's state on the Channel, not the send's record: unlike
// email's, sms.delivered and sms.undelivered may start, end and complete an Automation (#1032).
func TestSmsDeliveredAndUndeliveredTriggerExitAndComplete(t *testing.T) {
	env := testhelper.Setup(t)
	s := scoped.New(env.DB, fixtures.AcmeID)
	m := testhelper.Module[*automations.Module](env)
	delivered, undelivered := systemevent.MessageDelivered, systemevent.MessageUndelivered
	sms := []channels.Channel{channels.SMS}

	for _, selection := range [][]channels.Channel{nil, {channels.Email}, {channels.Email, channels.SMS}} {
		// test writes: the create request checks the selected Channels before accepting the Trigger.
		_, err := m.Create(t.Context(), s, automations.CreateInput{
			Name: "Invalid delivery", Trigger: automations.EventTrigger{Matcher: eventmatcher.Matcher{Action: delivered, Channels: selection}},
		})
		require.ErrorContains(t, err, "the selected Channels do not all allow this action")
	}

	// test writes: the Create under test: it accepts sms.delivered and sms.undelivered as a Trigger, an exit and a goal
	onUndelivered, err := m.Create(t.Context(), s, automations.CreateInput{
		Name: "Undelivered", Trigger: automations.EventTrigger{Matcher: eventmatcher.Matcher{Action: undelivered, Channels: sms}}, ExitEvents: []eventmatcher.Matcher{{Action: delivered, Channels: sms}},
	})
	require.NoError(t, err)
	assert.NotZero(t, onUndelivered.ID)
	// test writes: the Create under test: it accepts sms.delivered and sms.undelivered as a Trigger, an exit and a goal
	onDelivered, err := m.Create(t.Context(), s, automations.CreateInput{
		Name: "Delivered", Trigger: automations.EventTrigger{Matcher: eventmatcher.Matcher{Action: delivered, Channels: sms}}, ExitEvents: []eventmatcher.Matcher{}, GoalEvent: &eventmatcher.Matcher{Action: undelivered, Channels: sms},
	})
	require.NoError(t, err)
	assert.NotZero(t, onDelivered.ID)
}

// A new SMS opt-out of a Contact's number (sms.unsubscribed) may start and end an Automation, as
// telegram.unsubscribed and email.unsubscribed may.
func TestSmsUnsubscribedTriggersAndExits(t *testing.T) {
	env := testhelper.Setup(t)
	s := scoped.New(env.DB, fixtures.AcmeID)
	m := testhelper.Module[*automations.Module](env)
	unsubscribed, confirmed := systemevent.SmsUnsubscribed, systemevent.SmsConfirmed

	// test writes: the Create under test: it accepts sms.unsubscribed as a Trigger and an exit
	onStop, err := m.Create(t.Context(), s, automations.CreateInput{
		Name: "Unsubscribed", Trigger: automations.EventTrigger{Matcher: eventmatcher.Matcher{Action: unsubscribed}}, ExitEvents: []eventmatcher.Matcher{{Action: confirmed}},
	})
	require.NoError(t, err)
	assert.NotZero(t, onStop.ID)
	// test writes: the Create under test: it accepts sms.unsubscribed as a Trigger and an exit
	onConsent, err := m.Create(t.Context(), s, automations.CreateInput{
		Name: "Confirmed", Trigger: automations.EventTrigger{Matcher: eventmatcher.Matcher{Action: confirmed}}, ExitEvents: []eventmatcher.Matcher{{Action: unsubscribed}},
	})
	require.NoError(t, err)
	assert.NotZero(t, onConsent.ID)
}

func smsVia(id *int64, text string) automationstep.SMS {
	return automationstep.SMS{IntegrationID: id, Text: text}
}

func TestPublishIsRefusedForAnSMSStepThatCannotSend(t *testing.T) {
	env := testhelper.Setup(t)
	s := scoped.New(env.DB, fixtures.AcmeID)
	m := testhelper.Module[*automations.Module](env)
	email := int64(fixtures.IntegrationAcmeDefaultID)
	cases := map[string]*int64{
		"no default SMS Integration":        nil,
		"an Integration of another Channel": &email,
	}
	for name, integration := range cases {
		t.Run(name, func(t *testing.T) {
			// test writes: the Update under test: a draft may name a text Step that cannot send
			_, err := m.Update(t.Context(), s, fixtures.AutomationHoldDemoID, automations.UpdateInput{Revision: new(testhelper.AutomationRevisionIn(t.Context(), t, s, fixtures.AutomationHoldDemoID)),
				Steps: steps(smsVia(integration, "Hi")),
			})
			require.NoError(t, err, "a draft may name it")

			// test writes: the Publish under test: it refuses a text Step that cannot send
			_, err = m.Publish(t.Context(), s, fixtures.AutomationHoldDemoID, testhelper.AutomationRevisionIn(t.Context(), t, s, fixtures.AutomationHoldDemoID))

			require.ErrorIs(t, err, outboundmessages.ErrRouteHeld)
		})
	}
}

// AutomationOrSmsDraft is a draft whose one text Step names IntegrationOrSmsTwilio, the Workspace's default.
func TestPublishSendsAnSMSStepThroughItsIntegration(t *testing.T) {
	env := testhelper.Setup(t)
	s := scoped.New(env.DB, fixtures.OrSmsID)
	m := testhelper.Module[*automations.Module](env)

	// test writes: the Publish under test: it arms the text Step, whose Integration can send
	published, err := m.Publish(t.Context(), s, fixtures.AutomationOrSmsDraftID, testhelper.AutomationRevisionIn(t.Context(), t, s, fixtures.AutomationOrSmsDraftID))

	require.NoError(t, err)
	assert.Equal(t, definitionstate.ActivityStateActive, published.ActivityState)
	live, draft := versioneddefinition.LiveAndDraft(published)
	require.NotNil(t, live)
	assert.Equal(t, int64(fixtures.AutomationOrSmsDraftVersionID), live.ID, "the draft went live")
	assert.Nil(t, draft)
}

func TestAnSMSStepNeedsATextThatRenders(t *testing.T) {
	env := testhelper.Setup(t)
	s := scoped.New(env.DB, fixtures.AcmeID)
	m := testhelper.Module[*automations.Module](env)
	// test writes: the Update under test: it refuses a text that does not render
	_, err := m.Update(t.Context(), s, fixtures.AutomationHoldDemoID, automations.UpdateInput{Revision: new(testhelper.AutomationRevisionIn(t.Context(), t, s, fixtures.AutomationHoldDemoID)),
		Steps: steps(smsVia(nil, "{% if %}")),
	})

	require.ErrorIs(t, err, automations.ErrInvalidStep)
}

// A blank SMS step is a draft in progress: it saves, and Publish refuses it.
func TestABlankSMSStepIsRefusedAtPublish(t *testing.T) {
	env := testhelper.Setup(t)
	s := scoped.New(env.DB, fixtures.AcmeID)
	m := testhelper.Module[*automations.Module](env)
	// test writes: the Update under test: saving a blank text does not refuse
	_, err := m.Update(t.Context(), s, fixtures.AutomationHoldDemoID, automations.UpdateInput{Revision: new(testhelper.AutomationRevisionIn(t.Context(), t, s, fixtures.AutomationHoldDemoID)),
		Steps: steps(smsVia(nil, "  ")),
	})
	require.NoError(t, err, "saving a blank text does not refuse")

	// test writes: the Publish under test: it refuses a blank text
	_, err = m.Publish(t.Context(), s, fixtures.AutomationHoldDemoID, testhelper.AutomationRevisionIn(t.Context(), t, s, fixtures.AutomationHoldDemoID))

	require.ErrorIs(t, err, automations.ErrInvalidStep)
	fields := refusedFields(t, err)
	assert.Equal(t, []string{"steps.steps[0]"}, fields)
}

// A Provider sends up to 700 UCS-2 characters (eleven segments and more): 700 save, one more is refused.
func TestSavingAnSMSStepOverTheLengthLimitIsRefused(t *testing.T) {
	env := testhelper.Setup(t)
	s := scoped.New(env.DB, fixtures.AcmeID)
	m := testhelper.Module[*automations.Module](env)
	atLimit := strings.Repeat("☃", 700)

	// test writes: the Update under test: a text of 700 characters saves
	_, err := m.Update(t.Context(), s, fixtures.AutomationHoldDemoID, automations.UpdateInput{Revision: new(testhelper.AutomationRevisionIn(t.Context(), t, s, fixtures.AutomationHoldDemoID)),
		Steps: steps(smsVia(nil, atLimit)),
	})
	require.NoError(t, err)
	over := automationstep.Root(automationstep.Step{ID: automationstep.MustParseID("5b0c6a52-4f0e-4f65-9a70-0d4a1c0e1b01"), Payload: smsVia(nil, atLimit+"☃")})
	// test writes: the Update under test: a text of 701 characters is refused
	_, err = m.Update(t.Context(), s, fixtures.AutomationHoldDemoID, automations.UpdateInput{Revision: new(testhelper.AutomationRevisionIn(t.Context(), t, s, fixtures.AutomationHoldDemoID)),
		Steps: &over,
	})

	require.ErrorIs(t, err, automations.ErrInvalidStep)
	assert.ErrorContains(t, err, "step 5b0c6a52-4f0e-4f65-9a70-0d4a1c0e1b01 (sms): the text is 701 characters in UCS-2 (11 segments); it may take 700 characters in UCS-2 at most")
}
