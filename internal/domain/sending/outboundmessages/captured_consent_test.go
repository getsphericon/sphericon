package outboundmessages_test

import (
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/confirmation"
	"github.com/getsphericon/sphericon/ent/consentstamp"
	"github.com/getsphericon/sphericon/ent/event"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/ent/unsubscribe"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contacts"
	"github.com/getsphericon/sphericon/internal/domain/contacts/eligibility"
	"github.com/getsphericon/sphericon/internal/domain/contacts/engagementtracking"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/kernel/linktarget"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/skipreason"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

// DomOptIn sends marketing email only to a Verified address, and its Contact has none. One verified by a
// link of a Captured message counts for captured sends alone, until a delivered link confirms (ADR 0058).
func TestACapturedClickCountsOnlyForACapturedSend(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	s := scoped.New(env.DB, fixtures.DomOptInID)
	confirm := func(captured bool) {
		t.Helper()
		target := linktarget.Confirmation{
			WorkspaceID: fixtures.DomOptInID, ContactID: fixtures.ContactDomOptInID,
			Destination: fixtures.ContactDomOptInEmail, Captured: captured,
		}
		// test writes: the confirmation through its link is the step whose effect on sends the test checks
		err := testhelper.Module[*contacts.Module](env).ConfirmEmail(ctx, s, target, env.ConfirmationProof(t, target))
		require.NoError(t, err)
	}
	audience := func(captured bool) []int64 {
		t.Helper()
		p, err := eligibility.BroadcastAudience(channels.Email, 0, 0, captured)
		require.NoError(t, err)
		ids, err := s.Contact().Query().Where(p).IDs(ctx)
		require.NoError(t, err)
		return ids
	}

	confirm(true)

	outside, inside := audience(false), audience(true)
	assert.NotContains(t, outside, int64(fixtures.ContactDomOptInID))
	assert.Contains(t, inside, int64(fixtures.ContactDomOptInID))
	live := env.QueuedMessages(t, systemevent.EmailConfirmed)
	assert.Empty(t, live, "it starts no Automation and reaches no webhook")
	history, err := env.Unscoped.Event.Query().
		Where(event.WorkspaceID(fixtures.DomOptInID), event.Action(systemevent.EmailConfirmed)).All(ctx)
	require.NoError(t, err)
	kinds := lo.Map(history, func(e *ent.Event, _ int) [2]bool { return [2]bool{events.WasHistory(e), e.Captured} })
	assert.Equal(t, [][2]bool{{true, true}}, kinds, "and is kept in the history as captured")
	delivered, err := newModule(env).Send(ctx, s, marketing(t, env, "bc:outside", fixtures.ContactDomOptInID))
	require.NoError(t, err)
	assert.Equal(t, skipreason.AddressNotVerified, delivered.SkippedReason)

	confirm(false)

	reached := audience(false)
	assert.Contains(t, reached, int64(fixtures.ContactDomOptInID))
	row, err := s.Confirmation().Query().Where(confirmation.Destination(fixtures.ContactDomOptInEmail)).Only(ctx)
	require.NoError(t, err)
	assert.False(t, row.Captured, "the delivered proof replaces the captured one")

	confirm(true)

	kept, err := s.Confirmation().Query().Where(confirmation.Destination(fixtures.ContactDomOptInEmail)).Only(ctx)
	require.NoError(t, err)
	assert.False(t, kept.Captured, "a captured one never replaces a real one")
}

func TestACapturedSendTakesACapturedConfirmation(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	s := scoped.New(env.DB, fixtures.DomOptInID)
	target := linktarget.Confirmation{
		WorkspaceID: fixtures.DomOptInID, ContactID: fixtures.ContactDomOptInID,
		Destination: fixtures.ContactDomOptInEmail, Captured: true,
	}
	// test writes: the captured confirmation is what the send below meets
	err := testhelper.Module[*contacts.Module](env).ConfirmEmail(ctx, s, target, env.ConfirmationProof(t, target))
	require.NoError(t, err)

	res, err := moduleThrough(env, &keepingSender{confirms: true}).Send(ctx, s, marketing(t, env, "bc:inside", fixtures.ContactDomOptInID))
	require.NoError(t, err)

	assert.Equal(t, outboundmessages.Sent, res.Outcome)
}

// A return from an opt-out of everything through a link of a Captured message leaves the opt-out
// standing for every send that delivers outside, whatever makes the send (ADR 0058).
func TestACapturedReturnLeavesTheOptOutStandingForADeliveredSend(t *testing.T) {
	env := testhelper.Setup(t)
	s := scoped.New(env.DB, fixtures.AcmeID)
	const address = fixtures.ContactUnsubscribedEverythingEmail
	returnBy := func(captured bool) {
		t.Helper()
		proof := env.PreferenceProof(t, s, linktarget.Preference{
			WorkspaceID: fixtures.AcmeID, Channel: channels.Email, Destination: address, Captured: captured,
		})
		// test writes: the return through a link is the step whose effect on sends the test checks
		err := testhelper.Module[*contacts.Module](env).ReturnFromEverything(t.Context(), s, address, proof)
		require.NoError(t, err)
	}
	send := func(m *outboundmessages.Module, req outboundmessages.Request) outboundmessages.Result {
		t.Helper()
		// test writes: Send is the operation under test
		res, err := m.Send(t.Context(), s, req)
		require.NoError(t, err)
		return res
	}
	broadcast := func(key string) outboundmessages.Request {
		t.Helper()
		return marketing(t, env, key, fixtures.ContactUnsubscribedEverythingID)
	}
	automation := func(key string) outboundmessages.Request {
		t.Helper()
		req := automationRequest(t, env, key)
		req.Contact = env.Unscoped.Contact.GetX(t.Context(), fixtures.ContactUnsubscribedEverythingID)
		req.Destination = address
		return req
	}

	// stamped are the times the consent states of the address were last set at.
	stamped := func() []time.Time {
		t.Helper()
		stamps, err := s.ConsentStamp().Query().Where(consentstamp.Destination(address)).Order(ent.Asc(consentstamp.FieldID)).All(t.Context())
		require.NoError(t, err)
		var at []time.Time
		for _, st := range stamps {
			for _, set := range []*time.Time{st.OptOutOccurredAt, st.ConfirmationOccurredAt} {
				if set != nil {
					at = append(at, *set)
				}
			}
		}
		return at
	}
	before := stamped()

	returnBy(true)

	after := stamped()
	assert.Equal(t, before, after, "a captured return moves no consent stamp")

	outside := newModule(env)
	assert.Equal(t, skipreason.UnsubscribedEverything, send(outside, broadcast("bc:outside")).SkippedReason)
	assert.Equal(t, skipreason.UnsubscribedEverything, send(outside, automation("auto:outside")).SkippedReason)
	byWorkspace := send(outside, confirmationTo(t, env, "confirmation:ws", fixtures.ContactUnsubscribedEverythingID, outboundmessages.AskedByWorkspace))
	assert.Equal(t, skipreason.UnsubscribedEverything, byWorkspace.SkippedReason)
	byPerson := send(outside, confirmationTo(t, env, "confirmation:person", fixtures.ContactUnsubscribedEverythingID, outboundmessages.AskedByPerson))
	assert.Equal(t, outboundmessages.Sent, byPerson.Outcome, "the person can still ask to return")
	receipt := send(outside, transactional("tx:outside", address))
	assert.Equal(t, outboundmessages.Sent, receipt.Outcome, "a Transactional send never read an opt-out")

	inbox := moduleThrough(env, &keepingSender{confirms: true})
	assert.Equal(t, outboundmessages.Sent, send(inbox, automation("auto:inside")).Outcome)

	returnBy(false)

	assert.Equal(t, outboundmessages.Sent, send(outside, broadcast("bc:returned")).Outcome)
	standing, err := s.Unsubscribe().Query().Where(unsubscribe.Destination(address)).IDs(t.Context())
	require.NoError(t, err)
	assert.Empty(t, standing)
}

// A grant of Engagement tracking given through a link of a Captured message tracks captured
// messages alone. JcNoTrack tracks nobody who granted nothing.
func TestACapturedTrackingGrantTracksCapturedSendsAlone(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	s := scoped.New(env.DB, fixtures.JcNoTrackID)
	target := linktarget.Unsubscribe{
		WorkspaceID: fixtures.JcNoTrackID, Channel: channels.Email,
		Destination: fixtures.ContactJcNoTrackAliceEmail, Captured: true,
	}
	proof := env.PreferenceProof(t, s, linktarget.Preference{
		WorkspaceID: target.WorkspaceID, Channel: target.Channel, Destination: target.Destination, Captured: true,
	})
	// test writes: the grant through a captured link is what the sends below meet
	err := testhelper.Module[*engagementtracking.Module](env).GrantFromPreference(ctx, s, target, proof)
	require.NoError(t, err)

	tracked := func(key string) outboundmessages.Request {
		t.Helper()
		req := marketing(t, env, key, fixtures.ContactJcNoTrackAliceID)
		req.Track = true
		return req
	}

	// test writes: the two sends are what the grant's reach is read from
	_, err = newModule(env).Send(ctx, s, tracked("bc:outside"))
	require.NoError(t, err)
	mail := env.CustomerMail.Messages()
	recipients := testhelper.MailRecipients(mail)
	require.Equal(t, []string{fixtures.ContactJcNoTrackAliceEmail}, recipients)
	assert.NotContains(t, mail[0].HTML, "/e/o/")

	kept := &keepingSender{confirms: true}
	_, err = moduleThrough(env, kept).Send(ctx, s, tracked("bc:inside"))
	require.NoError(t, err)
	recipients = testhelper.MailRecipients(kept.sent)
	require.Equal(t, []string{fixtures.ContactJcNoTrackAliceEmail}, recipients)
	assert.Contains(t, kept.sent[0].HTML, "/e/o/")
}
