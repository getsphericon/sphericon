package jobs_test

import (
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/automationrun"
	contactorigin "github.com/getsphericon/sphericon/ent/contact"
	"github.com/getsphericon/sphericon/ent/outboundmessage"
	"github.com/getsphericon/sphericon/ent/unsubscribe"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contacts"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/automations"
	"github.com/getsphericon/sphericon/internal/domain/sending/holds"
	"github.com/getsphericon/sphericon/internal/domain/sending/messagetoken"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/patch"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendingsource"
	"github.com/getsphericon/sphericon/internal/vocabulary/skipreason"
)

// An Automation under a Topic (ADR 0276) sends its email under the Topic: the Topic is the message's
// Sending source and the one its unsubscribe link names, and an opt-out of the Topic or of the
// Automation skips it, read when it is sent. Leo's Enrollment of the Welcome series copy stands at
// its email, and his opt-out of the copy is removed here so each test starts from none.

func leoInTopic(t *testing.T, env *testhelper.TestEnv) {
	t.Helper()
	ctx := t.Context()
	s := env.DB.Scoped(fixtures.AcmeID)
	// test writes: Leo's fixture opt-out of the Automation is the condition each case here sets itself
	env.Unscoped.Unsubscribe.Delete().Where(unsubscribe.ID(fixtures.UnsubscribeAutomationJobsWelcomeLeoID)).ExecX(ctx)
	// test writes: the Update under test: it gives the Automation the Topic
	_, err := testhelper.Module[*automations.Module](env).Update(ctx, s, fixtures.AutomationJobsWelcomeLeoID, automations.UpdateInput{
		Revision: new(testhelper.AutomationRevisionIn(ctx, t, s, fixtures.AutomationJobsWelcomeLeoID)), Topic: patch.Set[int64](fixtures.TopicPromotionsID),
	})
	require.NoError(t, err)
}

func sendLeo(t *testing.T, env *testhelper.TestEnv) *fakeSender {
	t.Helper()
	queueStep(t, env, fixtures.AutomationRunJobsWelcomeLeoID)
	fs := &fakeSender{}
	mod := outboundmessages.New(env.Bus, testhelper.Module[*holds.Holds](env), resolvingTo(fs), messagetoken.New(env.Cipher, "secret", "https://app.test", time.Now), testhelper.Module[outboundmessages.Modules](env), outboundmessages.Deps{}, outboundmessages.Config{}, time.Now)
	env.RunQueuedSteps(t, stepperAt(env, mod, passingClock()))
	return fs
}

func TestAnAutomationEmailUnderATopicIsSentUnderItAndStillNamesTheAutomation(t *testing.T) {
	env := testhelper.Setup(t)
	leoInTopic(t, env)

	fs := sendLeo(t, env)

	require.NotEmpty(t, fs.sent)
	for _, msg := range env.Unscoped.OutboundMessage.Query().Where(outboundmessage.AutomationRunID(fixtures.AutomationRunJobsWelcomeLeoID)).AllX(t.Context()) {
		assert.Equal(t, sendingsource.KindTopic, *msg.SendingSource)
		assert.Equal(t, int64(fixtures.TopicPromotionsID), *msg.TopicID)
		assert.Equal(t, int64(fixtures.AutomationJobsWelcomeLeoID), *msg.AutomationID, "the message still names the Automation")
	}
	_, token, ok := strings.Cut(fs.sent[0].ListUnsubscribeURL, "/e/u/")
	require.True(t, ok)
	link, err := messagetoken.New(env.Cipher, "secret", "https://app.test", time.Now).ReadUnsub(token)
	require.NoError(t, err)
	assert.Equal(t, sendingsource.Topic(fixtures.TopicPromotionsID), link.Target.Source, "List-Unsubscribe leaves the Topic")
}

func TestAnOptOutOfTheTopicOrOfTheAutomationSkipsTheEmailOfAnAutomationUnderTheTopic(t *testing.T) {
	for name, source := range map[string]func() sendingsource.Source{
		"topic":      func() sendingsource.Source { return sendingsource.Topic(fixtures.TopicPromotionsID) },
		"automation": func() sendingsource.Source { return sendingsource.Automation(fixtures.AutomationJobsWelcomeLeoID) },
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			leoInTopic(t, env)
			leo := env.Unscoped.Contact.GetX(t.Context(), 128)
			// test writes: the opt-out is the condition under test: the send reads it when it runs
			env.Unscoped.Unsubscribe.Create().SetWorkspaceID(fixtures.AcmeID).SetDestination(leo.Email.String()).SetContactID(leo.ID).
				SetSendingSource(source().Kind()).SetNillableAutomationID(source().AutomationRef()).SetNillableTopicID(source().TopicRef()).
				SetChannel("email").ExecX(t.Context())

			fs := sendLeo(t, env)

			assert.Empty(t, fs.sent)
			for _, msg := range env.Unscoped.OutboundMessage.Query().Where(outboundmessage.AutomationRunID(fixtures.AutomationRunJobsWelcomeLeoID)).AllX(t.Context()) {
				assert.Equal(t, outboundmessage.DeliveryStateSkipped, msg.DeliveryState)
				assert.Equal(t, skipreason.UnsubscribedSource, *msg.SkippedReason)
			}
		})
	}
}

// An Enrollment that begins after the Contact left the Topic is not ended: its email is Skipped and
// its other Steps run to the end.
func TestAnEnrollmentThatStandsAtAnEmailAfterTheTopicWasLeftMovesOn(t *testing.T) {
	env := testhelper.Setup(t)
	leoInTopic(t, env)
	leo := env.Unscoped.Contact.GetX(t.Context(), 128)
	// test writes: the opt-out of the Topic stood before the Enrollment reached its email
	env.Unscoped.Unsubscribe.Create().SetWorkspaceID(fixtures.AcmeID).SetDestination(leo.Email.String()).SetContactID(leo.ID).
		SetSendingSource(sendingsource.KindTopic).SetTopicID(fixtures.TopicPromotionsID).SetChannel("email").ExecX(t.Context())

	sendLeo(t, env)

	assert.Equal(t, automationrun.ProgressStateCompleted, env.Unscoped.AutomationRun.GetX(t.Context(), fixtures.AutomationRunJobsWelcomeLeoID).ProgressState)
}

// A Topic opt-out carried to a changed address (ADR 0265, ADR 0276) ends the Contact's Enrollments in
// the Topic's Automations, as the opt-out itself would have.
func TestATopicOptOutCarriedToAChangedAddressEndsTheEnrollmentsOfItsAutomations(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	s := env.DB.Scoped(fixtures.AcmeID)
	leoInTopic(t, env)
	leo := env.Unscoped.Contact.GetX(ctx, 128)
	// test writes: Leo's standing opt-out of the Topic on his old address is what the change carries; a row, since the opt-out itself would end the Enrollment
	env.Unscoped.Unsubscribe.Create().SetWorkspaceID(fixtures.AcmeID).SetDestination(leo.Email.String()).SetContactID(leo.ID).
		SetSendingSource(sendingsource.KindTopic).SetTopicID(fixtures.TopicPromotionsID).SetChannel("email").ExecX(ctx)

	// test writes: the Update under test: the address change carries the opt-out and its event ends the Enrollment
	_, err := testhelper.Module[*contacts.Module](env).Update(ctx, s, leo.ID, contacts.UpdateInput{
		Origin: contactorigin.SourceManual, Revision: new(testhelper.ContactRevisionIn(ctx, t, s, leo.ID)), Email: patch.Set("leo.new@example.com"),
	})
	require.NoError(t, err)

	run := env.Unscoped.AutomationRun.GetX(ctx, fixtures.AutomationRunJobsWelcomeLeoID)
	assert.Equal(t, automationrun.ProgressStateExited, run.ProgressState)
}
