package channelstop_test

import (
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/consentstamp"
	"github.com/getsphericon/sphericon/ent/event"
	"github.com/getsphericon/sphericon/internal/domain/contacts/confirmations"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/events/contactevents"
	"github.com/getsphericon/sphericon/internal/infra/events/sendingevents"
	"github.com/getsphericon/sphericon/internal/kernel/phone"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

// Consent observations apply in the order they occurred, not the order they arrived (ADR 0154).

// texter is the number of ContactTexter, which has neither a Confirmation nor an opt-out.
const texter = fixtures.ContactTexterPhone

func smsConsent(t *testing.T, env *testhelper.TestEnv) confirmations.ContactSMS {
	t.Helper()
	consent, err := testhelper.Module[*confirmations.Module](env).ReadContactSMS(t.Context(), env.DB.Scoped(fixtures.AcmeID), fixtures.ContactTexterID)
	require.NoError(t, err)
	return consent
}

func TestAnSMSStartOlderThanTheStopItFollowsLeavesTheNumberOptedOut(t *testing.T) {
	env := testhelper.Setup(t)
	t1 := time.Date(2026, 11, 1, 10, 0, 0, 0, time.UTC)
	t2 := t1.Add(time.Minute)
	require.NoError(t, env.Bus.Publish(t.Context(), &sendingevents.SmsStopObserved{
		WorkspaceID: fixtures.AcmeID, Phone: texter, Via: events.UnsubscribedByKeyword, DedupID: "late-stop", ObservedAt: t2,
	}))
	require.NoError(t, env.Bus.Publish(t.Context(), &sendingevents.SmsStartObserved{
		WorkspaceID: fixtures.AcmeID, Phone: texter, DedupID: "early-start", ObservedAt: t1,
	}))
	consent := smsConsent(t, env)
	history := superseded(t, env, fixtures.ContactTexterID)
	confirmed := env.Unscoped.Event.Query().Where(event.ContactID(fixtures.ContactTexterID), event.Action(systemevent.SmsConfirmed)).IDsX(t.Context())

	require.NotNil(t, consent.OptOut, "the person's last word was stop")
	assert.Nil(t, consent.Confirmation, "the older START records no consent")
	assert.Empty(t, confirmed)
	observations := lo.Map(history, eventProperties)
	require.Equal(t, []map[string]any{{"channel": "sms", "observation": "start"}}, observations, "the START is in the Contact's history, as changing nothing")
	assert.Equal(t, t1, history[0].OccurredAt.UTC(), "at the time it occurred")
}

func TestAStopOlderThanTheReturnThatLiftedAnOptOutChangesNothing(t *testing.T) {
	env := testhelper.Setup(t)
	t1 := time.Date(2026, 11, 1, 10, 0, 0, 0, time.UTC)
	publish := func(ev events.DomainEvent) { t.Helper(); require.NoError(t, env.Bus.Publish(t.Context(), ev)) }
	publish(&sendingevents.SmsStopObserved{WorkspaceID: fixtures.AcmeID, Phone: texter, Via: events.UnsubscribedByKeyword, DedupID: "stop", ObservedAt: t1})
	publish(&sendingevents.SmsStartObserved{WorkspaceID: fixtures.AcmeID, Phone: texter, DedupID: "start", ObservedAt: t1.Add(2 * time.Minute)})
	publish(&sendingevents.SmsStopObserved{WorkspaceID: fixtures.AcmeID, Phone: texter, Via: events.UnsubscribedByKeyword, DedupID: "late-stop", ObservedAt: t1.Add(time.Minute)})

	consent := smsConsent(t, env)
	unsubscribed := testhelper.Queued[*contactevents.SmsUnsubscribed](t, env, systemevent.SmsUnsubscribed)
	transitions := testhelper.Queued[*contactevents.SmsOptOutRecorded](t, env, contactevents.NameSmsOptOutRecorded)
	history := superseded(t, env, fixtures.ContactTexterID)

	assert.Nil(t, consent.OptOut, "the return lifted the opt-out after the late STOP occurred")
	assert.NotNil(t, consent.Confirmation)
	unsubscribedContacts := lo.Map(unsubscribed, func(e *contactevents.SmsUnsubscribed, _ int) int64 { return e.ContactID })
	assert.Equal(t, []int64{fixtures.ContactTexterID}, unsubscribedContacts, "the late STOP is no transition")
	assert.Equal(t, []time.Time{t1}, transitionTimes(transitions), "only the first STOP is a transition")
	observations := lo.Map(history, eventProperties)
	require.Equal(t, []map[string]any{{"channel": "sms", "observation": "stop", "via": events.UnsubscribedByKeyword}}, observations)
	assert.Equal(t, t1.Add(time.Minute), history[0].OccurredAt.UTC())
}

func TestAStopOfTheSameMomentAsAReturnStands(t *testing.T) {
	env := testhelper.Setup(t)
	t1 := time.Date(2026, 11, 1, 10, 0, 0, 0, time.UTC)
	require.NoError(t, env.Bus.Publish(t.Context(), &sendingevents.SmsStartObserved{WorkspaceID: fixtures.AcmeID, Phone: texter, DedupID: "start", ObservedAt: t1}))
	require.NoError(t, env.Bus.Publish(t.Context(), &sendingevents.SmsStopObserved{
		WorkspaceID: fixtures.AcmeID, Phone: texter, Via: events.UnsubscribedByKeyword, DedupID: "stop", ObservedAt: t1,
	}))
	consent := smsConsent(t, env)
	assert.NotNil(t, consent.OptOut, "a tie goes to the refusal")
}

func TestConcurrentObservationsOfANumberApplyInTheOrderTheyOccurred(t *testing.T) {
	env := testhelper.Setup(t, testhelper.Committed())
	t1 := time.Date(2026, 11, 1, 10, 0, 0, 0, time.UTC)
	release := env.HoldOpen(t, env.DB.Scoped(fixtures.AcmeID), func(_ *ent.Scoped, pub events.Publisher) error {
		return pub.Publish(t.Context(), &sendingevents.SmsStopObserved{
			WorkspaceID: fixtures.AcmeID, Phone: texter, Via: events.UnsubscribedByKeyword, DedupID: "stop", ObservedAt: t1.Add(time.Minute),
		})
	})
	errs := env.QueueBehind(t, release, testhelper.Writer{Name: "older start", Run: func() error {
		return env.Bus.Publish(t.Context(), &sendingevents.SmsStartObserved{
			WorkspaceID: fixtures.AcmeID, Phone: texter, DedupID: "start", ObservedAt: t1,
		})
	}})
	require.NoError(t, errs["older start"])
	consent := smsConsent(t, env)
	assert.NotNil(t, consent.OptOut, "the START waited for the STOP, then found it later")
	assert.Nil(t, consent.Confirmation)
}

func TestAStopSaidAgainKeepsAnOlderStartFromLiftingIt(t *testing.T) {
	env := testhelper.Setup(t)
	t1 := time.Date(2026, 11, 1, 10, 0, 0, 0, time.UTC)
	publish := func(ev events.DomainEvent) { t.Helper(); require.NoError(t, env.Bus.Publish(t.Context(), ev)) }
	publish(&sendingevents.SmsStopObserved{WorkspaceID: fixtures.AcmeID, Phone: texter, Via: events.UnsubscribedByKeyword, DedupID: "stop", ObservedAt: t1})
	publish(&sendingevents.SmsStopObserved{WorkspaceID: fixtures.AcmeID, Phone: texter, Via: events.UnsubscribedByKeyword, DedupID: "stop-again", ObservedAt: t1.Add(2 * time.Minute)})
	publish(&sendingevents.SmsStartObserved{WorkspaceID: fixtures.AcmeID, Phone: texter, DedupID: "start", ObservedAt: t1.Add(time.Minute)})

	consent := smsConsent(t, env)
	transitions := testhelper.Queued[*contactevents.SmsOptOutRecorded](t, env, contactevents.NameSmsOptOutRecorded)
	assert.NotNil(t, consent.OptOut, "the person stopped again after the START")
	assert.Equal(t, []time.Time{t1}, transitionTimes(transitions), "the second STOP is no transition")
}

// The time a number's consent was set is kept by the number's hash, never by the number: an
// Erasure has nothing of it left to find (ADR 0021).
func TestTheStampOfANumberKeepsOnlyItsHash(t *testing.T) {
	env := testhelper.Setup(t)
	require.NoError(t, env.Bus.Publish(t.Context(), &sendingevents.SmsStopObserved{
		WorkspaceID: fixtures.AcmeID, Phone: texter, Via: events.UnsubscribedByKeyword, DedupID: "stop",
	}))

	plain := env.Unscoped.ConsentStamp.Query().Where(consentstamp.Destination(texter)).IDsX(t.Context())
	hashed, err := env.Unscoped.ConsentStamp.Query().Where(consentstamp.Destination(phone.Hash(texter))).Only(t.Context())

	assert.Empty(t, plain)
	require.NoError(t, err, "the number's hash holds the one stamp")
	assert.Equal(t, channels.SMS, hashed.Channel)
	assert.NotNil(t, hashed.OptOutOccurredAt)
}

func TestALaterObservationStillTransitions(t *testing.T) {
	env := testhelper.Setup(t)
	t1 := time.Date(2026, 11, 1, 10, 0, 0, 0, time.UTC)
	require.NoError(t, env.Bus.Publish(t.Context(), &sendingevents.SmsStopObserved{
		WorkspaceID: fixtures.AcmeID, Phone: texter, Via: events.UnsubscribedByKeyword, DedupID: "stop", ObservedAt: t1,
	}))
	require.NoError(t, env.Bus.Publish(t.Context(), &sendingevents.SmsStartObserved{
		WorkspaceID: fixtures.AcmeID, Phone: texter, DedupID: "start", ObservedAt: t1.Add(time.Second),
	}))
	consent := smsConsent(t, env)
	history := superseded(t, env, fixtures.ContactTexterID)
	assert.Nil(t, consent.OptOut)
	assert.NotNil(t, consent.Confirmation)
	assert.Empty(t, history)
}

// superseded are the contact.consent_superseded Events of a Contact: its observations that
// changed nothing.
func eventProperties(e *ent.Event, _ int) map[string]any { return e.Properties }

// transitionTimes are the times of the opt-out transitions, in the order they were recorded.
func transitionTimes(recorded []*contactevents.SmsOptOutRecorded) []time.Time {
	return lo.Map(recorded, func(e *contactevents.SmsOptOutRecorded, _ int) time.Time { return e.ObservedAt.UTC() })
}

func superseded(t *testing.T, env *testhelper.TestEnv, contactID int64) []*ent.Event {
	t.Helper()
	return env.Unscoped.Event.Query().Where(
		event.ContactID(contactID), event.Action(systemevent.ContactConsentSuperseded),
	).Order(ent.Asc(event.FieldID)).AllX(t.Context())
}
