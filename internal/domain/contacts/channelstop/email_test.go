package channelstop_test

import (
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/contact"
	"github.com/getsphericon/sphericon/ent/event"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/contacts/channelstop"
	"github.com/getsphericon/sphericon/internal/domain/contacts/confirmations"
	"github.com/getsphericon/sphericon/internal/domain/contacts/eligibility"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/events/contactevents"
	"github.com/getsphericon/sphericon/internal/infra/events/sendingevents"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/provenance"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendingsource"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
	"github.com/getsphericon/sphericon/internal/vocabulary/unsubscribevia"
)

// An opt-out an import brings is recorded `via: imported` at the time it states (ADR 0138): on
// email its email.unsubscribed names the address's Contact and carries the way and the time, on sms
// the row does.
func TestAnImportedOptOutIsRecordedViaImportedAtItsTime(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	acme := scoped.New(env.DB, fixtures.AcmeID)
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
	unsubscribed := testhelper.Queued[*contactevents.EmailUnsubscribed](t, env, systemevent.EmailUnsubscribed)
	smsUnsubscribed := testhelper.Queued[*contactevents.SmsUnsubscribed](t, env, systemevent.SmsUnsubscribed)
	observations := env.QueuedEnvelopes(t, sendingevents.NameSmsStopObserved)
	sms, err := testhelper.Module[*confirmations.Module](env).ReadContactSMS(ctx, acme, fixtures.ContactTexterID)
	require.NoError(t, err)

	assert.Equal(t, sendingsource.KindEverything, optOut.SendingSource)
	unsubscribedContacts := lo.Map(unsubscribed, func(e *contactevents.EmailUnsubscribed, _ int) int64 { return e.ContactID })
	require.Equal(t, []int64{fixtures.ContactAliceID}, unsubscribedContacts)
	assert.Equal(t, events.UnsubscribedByImported, unsubscribed[0].Via)
	assert.True(t, left.Equal(unsubscribed[0].ObservedAt), "the time the import states")
	smsContacts := lo.Map(smsUnsubscribed, func(e *contactevents.SmsUnsubscribed, _ int) int64 { return e.ContactID })
	require.Equal(t, []int64{fixtures.ContactTexterID}, smsContacts, "the hand-recorded stop is the Contact's own event")
	assert.Equal(t, events.UnsubscribedByImported, smsUnsubscribed[0].Via)
	assert.Empty(t, observations, "the channel observed nothing: contacts does not publish the channel's observation")
	require.NotNil(t, sms.OptOut)
	assert.Equal(t, unsubscribevia.Imported, sms.OptOut.Via)
	assert.True(t, left.Equal(sms.OptOut.OptedOutAt), "the Contact's SMS consent shows the time the import states")
}

// The Channel states read an imported Confirmation and an imported opt-out at the times the import
// states (ADR 0138, ADR 0154), not when they were recorded, on email and, by the number's hash, on
// sms.
func TestChannelStatesReadImportedConsentAndOptOutsAtTheirStatedTimes(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	acme := scoped.New(env.DB, fixtures.ImportedConsentID)
	stops := testhelper.Module[*channelstop.Module](env)
	given := time.Date(2026, 3, 1, 9, 30, 0, 0, time.UTC) // when the stamps of ImportedConsent say the consent was given
	left := given.Add(30 * 24 * time.Hour)
	_, err := stops.EmailUnsubscribe(ctx, acme, channelstop.HandStop{
		Destination: fixtures.ImportedConsentAnnEmail, Source: sendingsource.Broadcasts(), Via: events.UnsubscribedByImported, At: left,
	})
	require.NoError(t, err)
	_, err = stops.SMSUnsubscribe(ctx, acme, channelstop.HandStop{
		Destination: fixtures.ImportedConsentCoraPhone, Source: sendingsource.Everything(), Via: events.UnsubscribedByImported, At: left,
	})
	require.NoError(t, err)
	ids := []int64{fixtures.ImportedConsentAnnID, fixtures.ImportedConsentTessID, fixtures.ImportedConsentCoraID}
	contacts := acme.Contact().Query().Where(contact.IDIn(ids...)).AllX(ctx)

	states, err := eligibility.New().ChannelStates(ctx, acme, contacts)

	require.NoError(t, err)
	imported := &eligibility.ConfirmationFact{
		Provenance: provenance.ImportedConfirmation, At: given,
		Wording: new("Send me offers"), Source: new("old platform"), Brand: new("Imported consent"),
	}
	byImport := new(unsubscribevia.Imported)
	alice := states[fixtures.ImportedConsentAnnID][channels.Email]
	assert.Equal(t, []eligibility.OptOut{{Scope: sendingsource.Broadcasts(), At: left, Via: byImport}}, alice.OptOuts)
	assert.Equal(t, imported, alice.Confirmation)
	assert.Equal(t, imported, states[fixtures.ImportedConsentTessID][channels.SMS].Confirmation)
	stopped := states[fixtures.ImportedConsentCoraID][channels.SMS].OptOuts
	assert.Contains(t, stopped, eligibility.OptOut{Scope: sendingsource.Everything(), At: left, Via: byImport})
}

// An email opt-out older than the address's later return changes nothing (ADR 0154): no opt-out
// stands to read back, and the Contact's history records it as changing nothing. Fixture:
// ContactInitechReturned was opted out of everything on 6 January 2026 and returned by a double
// opt-in link on 7 January.
func TestAnEmailOptOutOlderThanTheReturnChangesNothing(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	initech := scoped.New(env.DB, fixtures.InitechID)
	stops := testhelper.Module[*channelstop.Module](env)
	left := time.Date(2026, 1, 6, 0, 0, 0, 0, time.UTC)

	_, err := stops.EmailUnsubscribe(ctx, initech, channelstop.HandStop{
		Destination: fixtures.ContactInitechReturnedEmail, Source: sendingsource.Everything(), Via: events.UnsubscribedByImported, At: left.Add(time.Hour),
	})

	require.True(t, ent.IsNotFound(err), "no opt-out stands: %v", err)
	history := env.Unscoped.Event.Query().Where(
		event.ContactID(fixtures.ContactInitechReturnedID), event.Action(systemevent.ContactConsentSuperseded),
	).AllX(ctx)
	observations := lo.Map(history, eventProperties)
	assert.Equal(t, []map[string]any{{"channel": "email", "observation": "stop", "via": events.UnsubscribedByImported}}, observations)
}

// A repeated email opt-out finds the opt-out written, so it publishes no second email.unsubscribed.
func TestARepeatedEmailOptOutPublishesNoSecondUnsubscribe(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	acme := scoped.New(env.DB, fixtures.AcmeID)
	stops := testhelper.Module[*channelstop.Module](env)
	stop := channelstop.HandStop{
		Destination: fixtures.ContactAliceEmail, Source: sendingsource.Broadcasts(), Via: events.UnsubscribedByManual, At: env.FixturesNow(),
	}

	_, err := stops.EmailUnsubscribe(ctx, acme, stop)
	require.NoError(t, err)
	_, err = stops.EmailUnsubscribe(ctx, acme, stop)
	require.NoError(t, err)
	unsubscribed := testhelper.Queued[*contactevents.EmailUnsubscribed](t, env, systemevent.EmailUnsubscribed)

	emails := lo.Map(unsubscribed, func(e *contactevents.EmailUnsubscribed, _ int) string { return e.Email })
	assert.Equal(t, []string{fixtures.ContactAliceEmail}, emails)
}
