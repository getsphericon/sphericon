package events_test

import (
	"context"
	"encoding/json"
	"errors"
	"sync"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/event"
	"github.com/getsphericon/sphericon/internal/domain/contacts/confirmations"
	"github.com/getsphericon/sphericon/internal/domain/contacts/unsubscribes"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/events/contactevents"
	"github.com/getsphericon/sphericon/internal/infra/events/sendingevents"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

type internalObservation struct {
	WorkspaceID int64
	SourceID    string
}

func TestExternalSourceIdentityIsScopedToItsWorkspace(t *testing.T) {
	env := testhelper.Setup(t)
	for _, workspaceID := range []int64{fixtures.AcmeID, fixtures.InitechID} {
		fact := &events.CollectedEvent{WorkspaceID: workspaceID, Action: "receipt.scoped", DedupID: "same-upstream-id"}
		require.NoError(t, env.Bus.Publish(t.Context(), fact))
	}
	rows := env.Unscoped.Event.Query().Where(event.Action("receipt.scoped")).AllX(t.Context())
	workspaces := lo.Map(rows, func(row *ent.Event, _ int) int64 { return row.WorkspaceID })
	assert.ElementsMatch(t, []int64{fixtures.AcmeID, fixtures.InitechID}, workspaces)
}

func (*internalObservation) EventName() string  { return "test.internal_observation" }
func (*internalObservation) EventVersion() int  { return 1 }
func (e *internalObservation) Workspace() int64 { return e.WorkspaceID }
func (e *internalObservation) EventID() string  { return e.SourceID }

func TestInternalFactRunsItsSubscriberOnceAndRollsBackFailedConsumption(t *testing.T) {
	env := testhelper.Setup(t)
	boom := errors.New("mandatory reaction failed")
	fail := true
	env.Bus.UseSubscribers(events.Subscriber{
		Wants: func(_ events.Envelope, ev events.DomainEvent) bool {
			_, ok := ev.(*internalObservation)
			return ok
		},
		Handle: func(ctx context.Context, s *ent.Scoped, pub events.Publisher, _ events.Envelope, _ events.DomainEvent) error {
			// test writes: the subscriber's change must commit or roll back with publication
			if err := s.Contact().UpdateOneID(fixtures.ContactAliceID).SetFirstName("Observed").Exec(ctx); err != nil {
				return err
			}
			if err := pub.Publish(ctx, &events.CollectedEvent{WorkspaceID: s.WorkspaceID(), Action: "receipt.handled"}); err != nil {
				return err
			}
			if fail {
				return boom
			}
			return nil
		},
	})
	before := env.Unscoped.Contact.GetX(t.Context(), fixtures.ContactAliceID)
	fact := &internalObservation{WorkspaceID: fixtures.AcmeID, SourceID: "upstream:one"}
	err := env.Bus.Publish(t.Context(), fact)
	require.ErrorIs(t, err, boom)
	after := env.Unscoped.Contact.GetX(t.Context(), fixtures.ContactAliceID)
	assert.Equal(t, before.FirstName, after.FirstName)
	fail = false
	require.NoError(t, env.Bus.Publish(t.Context(), fact))
	after = env.Unscoped.Contact.GetX(t.Context(), fixtures.ContactAliceID)
	assert.Equal(t, "Observed", *after.FirstName)
	require.NoError(t, env.Bus.Publish(t.Context(), fact))
	receipt := env.Unscoped.Event.Query().Where(event.Action("receipt.handled")).OnlyX(t.Context())
	assert.EqualValues(t, fixtures.AcmeID, receipt.WorkspaceID)
}

func TestSimultaneousDuplicateSTOPRunsItsReactionOnce(t *testing.T) {
	env := testhelper.Setup(t, testhelper.Committed())
	scope := env.DB.Scoped(fixtures.AcmeID)
	entered, release := make(chan struct{}), make(chan struct{})
	unblock := sync.OnceFunc(func() { close(release) })
	t.Cleanup(unblock)
	var wait sync.Once
	env.Bus.UseSubscribers(events.Subscriber{
		Wants: func(_ events.Envelope, ev events.DomainEvent) bool {
			_, ok := ev.(*sendingevents.SmsStopObserved)
			return ok
		},
		Handle: func(ctx context.Context, s *ent.Scoped, pub events.Publisher, _ events.Envelope, _ events.DomainEvent) error {
			wait.Do(func() { close(entered); <-release })
			return pub.Publish(ctx, &events.CollectedEvent{WorkspaceID: s.WorkspaceID(), Action: "stop.handled"})
		},
	})
	fact := &sendingevents.SmsStopObserved{WorkspaceID: fixtures.AcmeID, Phone: fixtures.ContactTexterPhone, Via: events.UnsubscribedByKeyword, DedupID: "simultaneous-stop"}
	first := make(chan error, 1)
	go func() { first <- env.Bus.Publish(t.Context(), fact) }()
	testhelper.Receive(t, entered, "the first STOP enters its reaction")
	results := env.QueueBehind(t, unblock, testhelper.Writer{Name: "duplicate", Run: func() error { return env.Bus.Publish(t.Context(), fact) }})
	firstErr := testhelper.Receive(t, first, "first publication commits")
	require.NoError(t, firstErr)
	require.NoError(t, results["duplicate"])
	stop := scope.Event().Query().Where(event.Action("stop.handled")).OnlyX(t.Context())
	assert.EqualValues(t, fixtures.AcmeID, stop.WorkspaceID)
	row, err := unsubscribes.New(env.Bus).PhoneOptOut(t.Context(), scope, channels.SMS, fixtures.ContactTexterPhone)
	require.NoError(t, err)
	require.NotNil(t, row, "consent is already stopped without asynchronous work")
}

func TestFailedSMSReactionRollsBackConsentReceiptAndJobsEvenIfCallerIgnoresTheError(t *testing.T) {
	env := testhelper.Setup(t)
	number := fixtures.ContactTexterPhone
	require.NoError(t, env.Bus.Publish(t.Context(), &sendingevents.SmsStartObserved{WorkspaceID: fixtures.AcmeID, Phone: number}))
	boom := errors.New("subscriber after consent failed")
	fail := true
	env.Bus.UseSubscribers(events.Subscriber{
		Wants: func(_ events.Envelope, ev events.DomainEvent) bool {
			_, ok := ev.(*sendingevents.SmsStopObserved)
			return ok
		},
		Handle: func(context.Context, *ent.Scoped, events.Publisher, events.Envelope, events.DomainEvent) error {
			if fail {
				return boom
			}
			return nil
		},
	})
	fact := &sendingevents.SmsStopObserved{WorkspaceID: fixtures.AcmeID, Phone: number, Via: events.UnsubscribedByKeyword, DedupID: "retry-stop"}
	err := env.Bus.WithinTx(t.Context(), func(_ *ent.Client, pub events.Publisher) error {
		require.ErrorIs(t, pub.Publish(t.Context(), fact), boom)
		return nil
	})
	require.ErrorIs(t, err, boom)
	consent, err := testhelper.Module[*confirmations.Module](env).ReadContactSMS(t.Context(), env.DB.Scoped(fixtures.AcmeID), fixtures.ContactTexterID)
	require.NoError(t, err)
	require.NotNil(t, consent.Confirmation)
	assert.Nil(t, consent.OptOut)
	before := env.QueuedMessages(t, contactevents.NameSmsOptOutRecorded)
	assert.Empty(t, before)
	fail = false
	require.NoError(t, env.Bus.Publish(t.Context(), fact))
	consent, err = testhelper.Module[*confirmations.Module](env).ReadContactSMS(t.Context(), env.DB.Scoped(fixtures.AcmeID), fixtures.ContactTexterID)
	require.NoError(t, err)
	assert.Nil(t, consent.Confirmation)
	require.NotNil(t, consent.OptOut)
	recorded := testhelper.Queued[*contactevents.SmsOptOutRecorded](t, env, contactevents.NameSmsOptOutRecorded)
	phones := lo.Map(recorded, func(e *contactevents.SmsOptOutRecorded, _ int) string { return e.Phone })
	assert.Equal(t, []string{number}, phones)
}

func TestDistinctSemanticFactsMayShareAnExternalSource(t *testing.T) {
	env := testhelper.Setup(t)
	source := "one-external-source"
	require.NoError(t, env.Bus.Publish(t.Context(), &sendingevents.SmsStopObserved{WorkspaceID: fixtures.AcmeID, Phone: fixtures.ContactTexterPhone, Via: events.UnsubscribedByKeyword, DedupID: source}))
	require.NoError(t, env.Bus.Publish(t.Context(), &sendingevents.SmsStartObserved{WorkspaceID: fixtures.AcmeID, Phone: fixtures.ContactTexterPhone, DedupID: source}))
	consent, err := testhelper.Module[*confirmations.Module](env).ReadContactSMS(t.Context(), env.DB.Scoped(fixtures.AcmeID), fixtures.ContactTexterID)
	require.NoError(t, err)
	require.NotNil(t, consent.Confirmation)
	assert.Nil(t, consent.OptOut)
}

func TestDistinctProjectedFactsMayShareAnExternalSource(t *testing.T) {
	env := testhelper.Setup(t)
	for _, action := range []string{systemevent.MessageDelivered, systemevent.EmailBounced} {
		fact := &sendingevents.MessageDelivery{Action: action, WorkspaceID: fixtures.AcmeID, ContactID: fixtures.ContactAliceID, Email: fixtures.ContactAliceEmail, OutboundMessageID: fixtures.OutboundMessageTrackingSampleID, DedupID: "shared-notification"}
		require.NoError(t, env.Bus.Publish(t.Context(), fact))
		require.NoError(t, env.Bus.Publish(t.Context(), fact))
	}
	actions := env.DB.Scoped(fixtures.AcmeID).Event().Query().Where(event.SourceIDContains("shared-notification")).Select(event.FieldAction).StringsX(t.Context())
	expected := []string{systemevent.EmailBounced, systemevent.MessageDelivered}
	assert.ElementsMatch(t, expected, actions)
	queued := env.JobsOf(t, jobs.MessageObservationArgs{}.Kind())
	observed := make([]string, 0, len(queued))
	for _, args := range queued {
		encoded, err := json.Marshal(args)
		require.NoError(t, err)
		var job jobs.MessageObservationArgs
		require.NoError(t, json.Unmarshal(encoded, &job))
		assert.EqualValues(t, fixtures.OutboundMessageTrackingSampleID, job.Observation.MessageID)
		observed = append(observed, job.Observation.Action)
	}
	assert.ElementsMatch(t, expected, observed)
}
