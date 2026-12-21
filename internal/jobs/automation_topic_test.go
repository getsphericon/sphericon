package jobs_test

import (
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/outboundmessage"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contacts"
	"github.com/getsphericon/sphericon/internal/domain/sending/holds"
	"github.com/getsphericon/sphericon/internal/domain/sending/messagetoken"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/patch"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/contactsource"
	"github.com/getsphericon/sphericon/internal/vocabulary/deliverystate"
	"github.com/getsphericon/sphericon/internal/vocabulary/runstate"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendingsource"
	"github.com/getsphericon/sphericon/internal/vocabulary/skipreason"
)

// An Automation under a Topic (ADR 0276) sends its email under the Topic: the Topic is the message's
// Sending source and the one its unsubscribe link names, and an opt-out of the Topic or of the
// Automation skips it, read when it is sent. The scenario is BcTopic's Automation of the Topic, whose
// Enrollments stand at its email: Liam's left nothing, Alice's left the Topic and Dan's the Automation.

func sendEnrollment(t *testing.T, env *testhelper.TestEnv, runID int64) *mailbox {
	t.Helper()
	queueStep(t, env, runID)
	fs := newMailbox()
	mod := outboundmessages.New(env.Bus, testhelper.Module[*holds.Holds](env), resolvingTo(fs.sender), messagetoken.New(env.Cipher, "secret", "https://app.test", time.Now), testhelper.Module[outboundmessages.Modules](env), outboundmessages.Deps{}, outboundmessages.Config{}, time.Now)
	env.RunQueuedSteps(t, stepperAt(env, mod, passingClock()))
	return fs
}

func TestAnAutomationEmailUnderATopicIsSentUnderItAndStillNamesTheAutomation(t *testing.T) {
	env := testhelper.Setup(t)

	fs := sendEnrollment(t, env, fixtures.AutomationRunBcTopicLiamID)

	require.NotEmpty(t, fs.sent())
	for _, msg := range env.Unscoped.OutboundMessage.Query().Where(outboundmessage.AutomationRunID(fixtures.AutomationRunBcTopicLiamID)).AllX(t.Context()) {
		assert.Equal(t, sendingsource.KindTopic, *msg.SendingSource)
		assert.Equal(t, int64(fixtures.TopicBcTopicPromotionsID), *msg.TopicID)
		assert.Equal(t, int64(fixtures.AutomationBcTopicID), *msg.AutomationID, "the message still names the Automation")
	}
	_, token, ok := strings.Cut(fs.sent()[0].ListUnsubscribeURL, "/e/u/")
	require.True(t, ok)
	link, err := messagetoken.New(env.Cipher, "secret", "https://app.test", time.Now).ReadUnsub(token)
	require.NoError(t, err)
	assert.Equal(t, sendingsource.Topic(fixtures.TopicBcTopicPromotionsID), link.Target().Source, "List-Unsubscribe leaves the Topic")
}

func TestAnOptOutOfTheTopicOrOfTheAutomationSkipsTheEmailOfAnAutomationUnderTheTopic(t *testing.T) {
	for name, runID := range map[string]int64{
		"left the topic": fixtures.AutomationRunBcTopicAliceID, "left the automation": fixtures.AutomationRunBcTopicDanID,
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)

			fs := sendEnrollment(t, env, runID)

			assert.Empty(t, fs.sent())
			for _, msg := range env.Unscoped.OutboundMessage.Query().Where(outboundmessage.AutomationRunID(runID)).AllX(t.Context()) {
				assert.Equal(t, deliverystate.Skipped, msg.DeliveryState)
				assert.Equal(t, skipreason.UnsubscribedSource, *msg.SkippedReason)
			}
		})
	}
}

// An Enrollment that begins after the Contact left the Topic is not ended: its email is Skipped and
// its other Steps run to the end.
func TestAnEnrollmentThatStandsAtAnEmailAfterTheTopicWasLeftMovesOn(t *testing.T) {
	env := testhelper.Setup(t)

	sendEnrollment(t, env, fixtures.AutomationRunBcTopicAliceID)

	assert.Equal(t, runstate.ProgressStateCompleted, env.Unscoped.AutomationRun.GetX(t.Context(), fixtures.AutomationRunBcTopicAliceID).ProgressState)
}

// A Topic refusal carried to a changed address applies to the next email Step.
func TestATopicOptOutCarriedToAChangedAddressSkipsTheEmailAndContinues(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	s := env.DB.Scoped(fixtures.BcTopicID)

	// test writes: the Update under test: the address change carries the opt-out
	_, err := testhelper.Module[*contacts.Module](env).Update(ctx, s, fixtures.ContactBcTopicAliceID, contacts.UpdateInput{
		Origin: contactsource.Manual, Revision: new(testhelper.ContactRevisionIn(ctx, t, s, fixtures.ContactBcTopicAliceID)), Email: patch.Set("alice.new@bctopic.example.com"),
	})
	require.NoError(t, err)

	fs := sendEnrollment(t, env, fixtures.AutomationRunBcTopicAliceID)

	assert.Empty(t, fs.sent())
	run := env.Unscoped.AutomationRun.GetX(ctx, fixtures.AutomationRunBcTopicAliceID)
	assert.Equal(t, runstate.ProgressStateCompleted, run.ProgressState)
}
