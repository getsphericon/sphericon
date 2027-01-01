package unsubscriberecording_test

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/event"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/ent/unsubscribe"
	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/domain/contacts/unsubscribes"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/events/contactevents"
	"github.com/getsphericon/sphericon/internal/infra/events/sendingevents"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/kernel/linktarget"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/emailaddress"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendingsource"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

func TestEmailLinkAfterErasureRecordsAnUnlinkedOptOutAndEvent(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	s := scoped.New(env.DB, fixtures.AcmeID)
	// the id of a Contact of Acme an Erasure removed: the fixtures hold no row of it
	const erasedContactID = 7001
	target := linktarget.Unsubscribe{
		Channel: channels.Email, Source: sendingsource.Everything(), Destination: "erased-7001@acme.test",
		WorkspaceID: fixtures.AcmeID, ContactID: erasedContactID,
	}
	// test writes: the opt-out by the link of an erased Contact is the operation under test.
	env.OptOutByOneClick(t, target)

	optOut := s.Unsubscribe().Query().Where(unsubscribe.Destination(target.Destination), unsubscribes.FromSource(target.Source)).OnlyX(ctx)
	assert.Nil(t, optOut.ContactID)
	logged := s.Event().Query().Where(event.Action(systemevent.EmailUnsubscribed), event.Email(emailaddress.Address(target.Destination))).OnlyX(ctx)
	assert.Nil(t, logged.ContactID)
}

// The address may have moved to another Contact since the message went out: the opt-out and its Event
// name the Contact that holds it now, however the link was used.
func TestALinkOptOutNamesTheContactThatHoldsTheAddressNow(t *testing.T) {
	for name, optOut := range map[string]func(*testhelper.TestEnv, *testing.T, linktarget.Unsubscribe){
		"the page":  (*testhelper.TestEnv).OptOutByLink,
		"one-click": (*testhelper.TestEnv).OptOutByOneClick,
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			s := scoped.New(env.DB, fixtures.AcmeID)
			target := linktarget.Unsubscribe{
				Channel: channels.Email, Source: sendingsource.Everything(), Destination: fixtures.ContactAliceEmail,
				WorkspaceID: fixtures.AcmeID, ContactID: fixtures.ContactBobID,
			}

			optOut(env, t, target)

			row := s.Unsubscribe().Query().Where(unsubscribe.Destination(target.Destination), unsubscribes.FromSource(target.Source)).OnlyX(t.Context())
			assert.Equal(t, int64(fixtures.ContactAliceID), lo.FromPtr(row.ContactID))
			env.QueuedOne(t, systemevent.EmailUnsubscribed, map[string]any{"contactId": fixtures.ContactAliceID})
		})
	}
}

func TestAcceptedAttributionSurvivesErasureInEitherHandlingOrder(t *testing.T) {
	for name, beforeErasure := range map[string]func(*testing.T, *testhelper.TestEnv){
		"erase-before-handling": func(*testing.T, *testhelper.TestEnv) {},
		"handle-before-erasure": func(t *testing.T, env *testhelper.TestEnv) {
			t.Helper()
			env.PerformEnqueuedJobs(t, jobs.BroadcastUnsubscribeEventArgs{})
		},
	} {
		t.Run(name, func(t *testing.T) {
			at := time.Date(2026, 11, 7, 12, 0, 0, 0, time.UTC)
			env := testhelper.Setup(t, testhelper.WithClock(func() time.Time { return at }))
			target := linktarget.Unsubscribe{
				Channel: channels.Email, Source: sendingsource.Everything(),
				Destination: fixtures.ContactErasableEmail, WorkspaceID: fixtures.InitechID,
				ContactID: fixtures.ContactErasableID, BroadcastID: fixtures.BroadcastInitechID,
				OutboundMessageID: fixtures.OutboundMessageErasableBroadcastID,
			}
			// test writes: the opt-out whose attribution must survive the Erasure is the operation under test.
			env.OptOutByLink(t, target)
			r := env.Unscoped.BroadcastRecipient.GetX(t.Context(), fixtures.BroadcastRecipientErasableID)
			assert.Nil(t, r.UnsubscribedAt, "the opt-out commits before its report projection")
			queued := env.JobsOf(t, jobs.BroadcastUnsubscribeEventArgs{}.Kind())
			want := jobArgs(t, jobs.BroadcastUnsubscribeEventArgs{
				WorkspaceID: fixtures.InitechID, MessageID: fixtures.OutboundMessageErasableBroadcastID, ObservedAt: at,
			})
			assert.Equal(t, []map[string]any{want}, queued, "one job, with no address and no Contact")
			beforeErasure(t, env)
			client := env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.InitechID, apitokens.ScopeContactsErase))
			// test writes: the Contact erasure is the operation under test: the accepted attribution must survive it
			err := client.ContactsDelete(t.Context(), externalapi.ContactsDeleteParams{ContactID: testhelper.EID[externalapi.EntityID](fixtures.ContactErasableID)})
			require.NoError(t, err)
			env.PerformEnqueuedJobs(t, jobs.BroadcastUnsubscribeEventArgs{})
			r = env.Unscoped.BroadcastRecipient.GetX(t.Context(), fixtures.BroadcastRecipientErasableID)
			assert.Zero(t, r.ContactID)
			require.NotNil(t, r.UnsubscribedAt)
			assert.True(t, at.Equal(*r.UnsubscribedAt), "the anonymous count retains the accepted fact's time")
			env.RetryJobs(t, jobs.BroadcastUnsubscribeEventArgs{})
			env.PerformEnqueuedJobs(t, jobs.BroadcastUnsubscribeEventArgs{})
			again := env.Unscoped.BroadcastRecipient.GetX(t.Context(), fixtures.BroadcastRecipientErasableID)
			assert.Equal(t, r.UnsubscribedAt, again.UnsubscribedAt)
		})
	}
}

func TestSMSLinkPropagatesMandatorySubscriberConstraintFailures(t *testing.T) {
	env := testhelper.Setup(t)
	failure := &ent.ConstraintError{}
	env.Bus.UseSubscribers(events.Subscriber{
		Wants: func(_ events.Envelope, ev events.DomainEvent) bool {
			_, ok := ev.(*sendingevents.SmsStopObserved)
			return ok
		},
		Handle: func(context.Context, *scoped.Scoped, events.Envelope, events.DomainEvent) error {
			return failure
		},
	})
	scope := scoped.New(env.DB, fixtures.AcmeID)
	// test writes: the opt-out a failing subscriber must undo is the operation under test.
	err := env.TryOptOutByLink(t, linktarget.Unsubscribe{Channel: channels.SMS, Source: sendingsource.Everything(), WorkspaceID: fixtures.AcmeID, Destination: fixtures.ContactTexterPhone})
	require.ErrorIs(t, err, failure)
	row, err := unsubscribes.New(env.Bus).PhoneOptOut(t.Context(), scope, channels.SMS, fixtures.ContactTexterPhone)
	require.NoError(t, err)
	assert.Nil(t, row)
	recorded := env.QueuedEvents(t, contactevents.NameSmsOptOutRecorded)
	assert.Empty(t, recorded)
}

// jobArgs is args as the queue stores them: its JSON, read back into a map.
func jobArgs(t *testing.T, args any) map[string]any {
	t.Helper()
	encoded, err := json.Marshal(args)
	require.NoError(t, err)
	var decoded map[string]any
	require.NoError(t, json.Unmarshal(encoded, &decoded))
	return decoded
}

// A one-click on a Broadcast's message under a Topic (ADR 0276) leaves the Topic and not
// Broadcasts, and still names the Broadcast, whose report counts the unsubscribe.
func TestALinkOfABroadcastUnderATopicLeavesTheTopicAndTheBroadcastReportCountsIt(t *testing.T) {
	at := time.Date(2026, 11, 7, 12, 0, 0, 0, time.UTC)
	env := testhelper.Setup(t, testhelper.WithClock(func() time.Time { return at }))
	ctx := t.Context()
	s := scoped.New(env.DB, fixtures.InitechID)
	// test writes: the Topic the Broadcast's message was sent under
	topic := env.Unscoped.Topic.Create().SetWorkspaceID(fixtures.InitechID).SetName("Offers").SaveX(ctx)
	target := linktarget.Unsubscribe{
		Channel: channels.Email, Source: sendingsource.Topic(topic.ID),
		Destination: fixtures.ContactErasableEmail, WorkspaceID: fixtures.InitechID,
		ContactID: fixtures.ContactErasableID, BroadcastID: fixtures.BroadcastInitechID,
		OutboundMessageID: fixtures.OutboundMessageErasableBroadcastID,
	}

	heldBefore, err := s.Unsubscribe().Query().Where(unsubscribe.Destination(target.Destination), unsubscribes.FromSource(sendingsource.Broadcasts())).Exist(ctx)
	require.NoError(t, err)
	// test writes: the opt-out by a Broadcast's link is the operation under test.
	env.OptOutByOneClick(t, target)
	env.PerformEnqueuedJobs(t, jobs.BroadcastUnsubscribeEventArgs{})

	left, err := s.Unsubscribe().Query().Where(unsubscribe.Destination(target.Destination), unsubscribes.FromSource(sendingsource.Topic(topic.ID))).Exist(ctx)
	require.NoError(t, err)
	assert.True(t, left, "the Topic is left")
	stayed, err := s.Unsubscribe().Query().Where(unsubscribe.Destination(target.Destination), unsubscribes.FromSource(sendingsource.Broadcasts())).Exist(ctx)
	require.NoError(t, err)
	assert.Equal(t, heldBefore, stayed, "Broadcasts are not left by it")
	r := env.Unscoped.BroadcastRecipient.GetX(ctx, fixtures.BroadcastRecipientErasableID)
	assert.NotNil(t, r.UnsubscribedAt, "the Broadcast's report counts it")
}

// A one-click on an Automation's message under a Topic (ADR 0276) leaves the Topic, and
// email.unsubscribed still names the Automation that sent the message, as it names a Broadcast's.
func TestALinkOfAnAutomationMessageUnderATopicStillNamesTheAutomationOnTheEvent(t *testing.T) {
	env := testhelper.Setup(t)
	target := linktarget.Unsubscribe{
		Channel: channels.Email, Source: sendingsource.Topic(fixtures.TopicPromotionsID),
		Destination: "alice.automation@example.com", WorkspaceID: fixtures.AcmeID, ContactID: fixtures.ContactAliceID,
		OutboundMessageID: fixtures.OutboundMessageAutomationTrackedID,
	}

	// test writes: the opt-out by an Automation message's link is the operation under test.
	env.OptOutByOneClick(t, target)

	env.QueuedOne(t, systemevent.EmailUnsubscribed, map[string]any{
		"sendingSource": string(sendingsource.KindTopic), "topicId": fixtures.TopicPromotionsID,
		"automationId": fixtures.AutomationWelcomeSeriesID,
	})
}
