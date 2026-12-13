package unsubscriberecording_test

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/event"
	"github.com/getsphericon/sphericon/ent/unsubscribe"
	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/domain/contacts/unsubscribes"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/kernel/channels"
	"github.com/getsphericon/sphericon/internal/kernel/emailaddress"
	"github.com/getsphericon/sphericon/internal/kernel/linktarget"
	"github.com/getsphericon/sphericon/internal/kernel/sendingsource"
	"github.com/getsphericon/sphericon/internal/kernel/systemevent"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/usecase/unsubscriberecording"
)

func TestEmailLinkAfterErasureRecordsAnUnlinkedOptOutAndEvent(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	s := env.DB.Scoped(fixtures.InitechID)
	target := linktarget.Unsubscribe{
		Channel: channels.Email, Source: sendingsource.Everything(), Destination: fixtures.ContactErasableEmail,
		WorkspaceID: fixtures.InitechID, ContactID: fixtures.ContactErasableID,
	}
	client := env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.InitechID, apitokens.ScopeContactsErase))
	// test writes: the Contact erasure is the operation under test: the link after it must record an unlinked opt-out
	require.NoError(t, client.ContactsDelete(ctx, externalapi.ContactsDeleteParams{ID: testhelper.EID[externalapi.EntityId](target.ContactID)}))
	require.NoError(t, testhelper.Module[*unsubscriberecording.UseCase](env).RecordLink(ctx, s, target))

	optOut := s.Unsubscribe().Query().Where(unsubscribe.Destination(target.Destination), unsubscribes.FromSource(target.Source)).OnlyX(ctx)
	assert.Nil(t, optOut.ContactID)
	logged := s.Event().Query().Where(event.Action(systemevent.EmailUnsubscribed), event.Email(emailaddress.Address(target.Destination))).OnlyX(ctx)
	assert.Nil(t, logged.ContactID)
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
			s := env.DB.Scoped(fixtures.InitechID)
			u := testhelper.Module[*unsubscriberecording.UseCase](env)
			target := linktarget.Unsubscribe{
				Channel: channels.Email, Source: sendingsource.Everything(),
				Destination: fixtures.ContactErasableEmail, WorkspaceID: fixtures.InitechID,
				ContactID: fixtures.ContactErasableID, BroadcastID: fixtures.BroadcastInitechID,
				OutboundMessageID: fixtures.OutboundMessageErasableBroadcastID,
			}
			require.NoError(t, u.RecordLink(t.Context(), s, target))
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
			err := client.ContactsDelete(t.Context(), externalapi.ContactsDeleteParams{ID: testhelper.EID[externalapi.EntityId](fixtures.ContactErasableID)})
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
		Wants: func(_ events.Envelope, ev events.DomainEvent) bool { _, ok := ev.(*events.SmsStopObserved); return ok },
		Handle: func(context.Context, *ent.Scoped, events.Publisher, events.Envelope, events.DomainEvent) error {
			return failure
		},
	})
	u := testhelper.Module[*unsubscriberecording.UseCase](env)
	scope := env.DB.Scoped(fixtures.AcmeID)
	err := u.RecordLink(t.Context(), scope, linktarget.Unsubscribe{Channel: channels.SMS, Source: sendingsource.Everything(), WorkspaceID: fixtures.AcmeID, Destination: fixtures.ContactTexterPhone})
	require.ErrorIs(t, err, failure)
	row, err := unsubscribes.New().SMSOptOut(t.Context(), scope, fixtures.ContactTexterPhone)
	require.NoError(t, err)
	assert.Nil(t, row)
	recorded := env.QueuedEvents(t, events.NameSmsOptOutRecorded)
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
