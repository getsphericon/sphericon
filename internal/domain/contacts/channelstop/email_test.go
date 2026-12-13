package channelstop_test

import (
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/confirmation"
	"github.com/getsphericon/sphericon/ent/contact"
	"github.com/getsphericon/sphericon/ent/event"
	"github.com/getsphericon/sphericon/ent/unsubscribe"
	"github.com/getsphericon/sphericon/internal/domain/contacts/channelstop"
	"github.com/getsphericon/sphericon/internal/domain/contacts/confirmations"
	"github.com/getsphericon/sphericon/internal/domain/contacts/eligibility"
	"github.com/getsphericon/sphericon/internal/domain/contacts/unsubscribes"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/kernel/channels"
	"github.com/getsphericon/sphericon/internal/kernel/linktarget"
	"github.com/getsphericon/sphericon/internal/kernel/sendingsource"
	"github.com/getsphericon/sphericon/internal/kernel/systemevent"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// An opt-out an import brings is recorded `via: imported` at the time it states (ADR 0138): on
// email its email.unsubscribed names the address's Contact and carries the way and the time, on sms
// the row does.
func TestAnImportedOptOutIsRecordedViaImportedAtItsTime(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	acme := env.DB.Scoped(fixtures.AcmeID)
	stops := testhelper.Module[*channelstop.Module](env)
	left := time.Now().UTC().Add(-30 * 24 * time.Hour).Truncate(time.Second)

	optOut, err := stops.EmailUnsubscribe(ctx, acme, channelstop.HandStop{
		Destination: fixtures.ContactAliceEmail, Source: sendingsource.Everything(), Via: events.UnsubscribedByImported, At: left,
	})
	require.NoError(t, err)
	_, err = stops.SMSUnsubscribe(ctx, acme, channelstop.HandStop{
		Destination: fixtures.ContactTexterPhone, Source: sendingsource.Everything(), Via: events.UnsubscribedByImported, At: left,
	})
	require.NoError(t, err)
	unsubscribed := testhelper.Queued[*events.EmailEngagement](t, env, systemevent.EmailUnsubscribed)
	sms, err := testhelper.Module[*confirmations.Module](env).ReadContactSMS(ctx, acme, fixtures.ContactTexterID)
	require.NoError(t, err)

	assert.Equal(t, sendingsource.KindEverything, optOut.SendingSource)
	unsubscribedContacts := lo.Map(unsubscribed, func(e *events.EmailEngagement, _ int) int64 { return e.ContactID })
	require.Equal(t, []int64{fixtures.ContactAliceID}, unsubscribedContacts)
	assert.Equal(t, events.UnsubscribedByImported, unsubscribed[0].Via)
	assert.True(t, left.Equal(unsubscribed[0].ObservedAt), "the time the import states")
	require.NotNil(t, sms.OptOut)
	assert.Equal(t, unsubscribe.ViaImported, sms.OptOut.Via)
	assert.True(t, left.Equal(sms.OptOut.OptedOutAt), "the Contact's SMS consent shows the time the import states")
}

// The Channel states read an imported Confirmation and an imported opt-out at the times the import
// states (ADR 0138, ADR 0154), not when they were recorded, on email and, by the number's hash, on
// sms.
func TestChannelStatesReadImportedConsentAndOptOutsAtTheirStatedTimes(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	acme := env.DB.Scoped(fixtures.AcmeID)
	stops := testhelper.Module[*channelstop.Module](env)
	given := time.Now().UTC().Add(-60 * 24 * time.Hour).Truncate(time.Second)
	left := given.Add(30 * 24 * time.Hour)
	evidence := confirmations.Evidence{Wording: "Send me offers", Source: "old platform", Brand: "Acme", OccurredAt: given}
	for _, consent := range []confirmations.ConfirmInput{
		{Channel: channels.Email, Destination: fixtures.ContactAliceEmail, Evidence: evidence},
		{Channel: channels.SMS, Destination: fixtures.ContactTexterPhone, Evidence: evidence},
	} {
		// test writes: the imported Confirmation is the earlier fact the stop under test is compared against
		_, err := testhelper.Module[*confirmations.Module](env).Confirm(ctx, acme, consent)
		require.NoError(t, err)
	}
	_, err := stops.EmailUnsubscribe(ctx, acme, channelstop.HandStop{
		Destination: fixtures.ContactAliceEmail, Source: sendingsource.Broadcasts(), Via: events.UnsubscribedByImported, At: left,
	})
	require.NoError(t, err)
	_, err = stops.SMSUnsubscribe(ctx, acme, channelstop.HandStop{
		Destination: fixtures.ContactTexterConfirmedPhone, Source: sendingsource.Everything(), Via: events.UnsubscribedByImported, At: left,
	})
	require.NoError(t, err)
	ids := []int64{fixtures.ContactAliceID, fixtures.ContactTexterID, fixtures.ContactTexterConfirmedID}
	contacts := acme.Contact().Query().Where(contact.IDIn(ids...)).AllX(ctx)

	states, err := eligibility.New().ChannelStates(ctx, acme, contacts)

	require.NoError(t, err)
	imported := &eligibility.ConfirmationFact{
		Provenance: confirmation.ProvenanceImported, At: given,
		Wording: new("Send me offers"), Source: new("old platform"), Brand: new("Acme"),
	}
	byImport := new(unsubscribe.ViaImported)
	alice := states[fixtures.ContactAliceID][channels.Email]
	assert.Equal(t, []eligibility.OptOut{{Scope: sendingsource.Broadcasts(), At: left, Via: byImport}}, alice.OptOuts)
	assert.Equal(t, imported, alice.Confirmation)
	assert.Equal(t, imported, states[fixtures.ContactTexterID][channels.SMS].Confirmation)
	stopped := states[fixtures.ContactTexterConfirmedID][channels.SMS].OptOuts
	assert.Contains(t, stopped, eligibility.OptOut{Scope: sendingsource.Everything(), At: left, Via: byImport})
}

// An email opt-out older than the address's later return changes nothing (ADR 0154): no opt-out
// stands to read back, and the Contact's history records it as changing nothing.
func TestAnEmailOptOutOlderThanTheReturnChangesNothing(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	acme := env.DB.Scoped(fixtures.AcmeID)
	stops := testhelper.Module[*channelstop.Module](env)
	left := time.Now().UTC().Add(-48 * time.Hour).Truncate(time.Second)
	stop := func(at time.Time) error {
		_, err := stops.EmailUnsubscribe(ctx, acme, channelstop.HandStop{
			Destination: fixtures.ContactAliceEmail, Source: sendingsource.Everything(), Via: events.UnsubscribedByImported, At: at,
		})
		return err
	}
	require.NoError(t, stop(left))
	// test writes: following the double opt-in link is the step under test: an opt-out older than it changes nothing
	require.NoError(t, confirmations.New(env.Bus, unsubscribes.New(), func() time.Time { return left.Add(24 * time.Hour) }).
		RecordConfirmation(ctx, acme, linktarget.Confirmation{WorkspaceID: fixtures.AcmeID, ContactID: fixtures.ContactAliceID, Destination: fixtures.ContactAliceEmail}, ""))

	err := stop(left.Add(time.Hour))

	require.True(t, ent.IsNotFound(err), "no opt-out stands: %v", err)
	history := env.Unscoped.Event.Query().Where(
		event.ContactID(fixtures.ContactAliceID), event.Action(systemevent.ContactConsentSuperseded),
	).AllX(ctx)
	observations := lo.Map(history, eventProperties)
	assert.Equal(t, []map[string]any{{"channel": "email", "observation": "stop", "via": events.UnsubscribedByImported}}, observations)
}

// A repeated email opt-out finds the opt-out written, so it publishes no second email.unsubscribed.
func TestARepeatedEmailOptOutPublishesNoSecondUnsubscribe(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	acme := env.DB.Scoped(fixtures.AcmeID)
	stops := testhelper.Module[*channelstop.Module](env)
	stop := channelstop.HandStop{
		Destination: fixtures.ContactAliceEmail, Source: sendingsource.Broadcasts(), Via: events.UnsubscribedByManual, At: env.FixturesNow(),
	}

	_, err := stops.EmailUnsubscribe(ctx, acme, stop)
	require.NoError(t, err)
	_, err = stops.EmailUnsubscribe(ctx, acme, stop)
	require.NoError(t, err)
	unsubscribed := testhelper.Queued[*events.EmailEngagement](t, env, systemevent.EmailUnsubscribed)

	emails := lo.Map(unsubscribed, func(e *events.EmailEngagement, _ int) string { return e.Email })
	assert.Equal(t, []string{fixtures.ContactAliceEmail}, emails)
}
