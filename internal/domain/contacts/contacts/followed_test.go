package contacts_test

import (
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/event"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contactconsent"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contacts"
	"github.com/getsphericon/sphericon/internal/domain/contacts/eligibility"
	"github.com/getsphericon/sphericon/internal/domain/contacts/stateless/consentorder"
	"github.com/getsphericon/sphericon/internal/domain/contacts/unsubscribes"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events/contactevents"
	"github.com/getsphericon/sphericon/internal/kernel/patch"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/createdvia"
	"github.com/getsphericon/sphericon/internal/vocabulary/emailverifiedvia"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendingsource"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
	"github.com/getsphericon/sphericon/internal/vocabulary/unsubscribevia"
)

func channelOf(t *testing.T, env *testhelper.TestEnv, s *scoped.Scoped, id int64, ch channels.Channel) contactconsent.Channel {
	t.Helper()
	read, err := testhelper.Module[*contactconsent.Module](env).Read(t.Context(), s, id)
	require.NoError(t, err)
	for i := range read.Channels {
		if read.Channels[i].Channel == ch {
			return read.Channels[i]
		}
	}
	t.Fatalf("no %s channel in the consent read", ch)
	return contactconsent.Channel{}
}

// viasBySource is the way each standing opt-out of the Channel came, by its Sending source.
func viasBySource(c contactconsent.Channel) map[sendingsource.Source]unsubscribevia.Via {
	out := map[sendingsource.Source]unsubscribevia.Via{}
	for _, o := range c.OptOuts {
		out[o.Source] = lo.FromPtr(o.Via)
	}
	return out
}

func TestAnEmailChangeCarriesTheOldAddressUnsubscribesToTheNewOne(t *testing.T) {
	env := testhelper.Setup(t)
	m := testhelper.Module[*contacts.Module](env)
	s := scoped.New(env.DB, fixtures.StarkID)
	ctx := t.Context()
	id := int64(fixtures.ContactFollowedEmailID)
	welcome := sendingsource.Automation(fixtures.AutomationStarkRenewalsID)

	_, err := m.Update(ctx, s, id, contacts.UpdateInput{Origin: createdvia.Manual, Revision: new(testhelper.ContactRevisionIn(ctx, t, s, id)),
		Email: patch.Set("new@followed.example.com")})
	require.NoError(t, err)

	email := channelOf(t, env, s, id, channels.Email)
	assert.Equal(t, "new@followed.example.com", *email.Destination)
	assert.Equal(t, eligibility.StateOptedOut, email.State)
	assert.Equal(t, map[sendingsource.Source]unsubscribevia.Via{
		sendingsource.Broadcasts(): unsubscribevia.Link, welcome: unsubscribevia.Link, sendingsource.Everything(): unsubscribevia.Link,
	}, viasBySource(email), "every scope follows, keeping the way the person stopped (ADR 0270)")
	assert.Empty(t, email.Confirmation, "no Confirmation moves to the new address")
	assert.Nil(t, email.Suppression)

	carried := env.Unscoped.Event.Query().Where(event.WorkspaceID(fixtures.StarkID), event.Action(systemevent.ContactOptOutsCarried), event.ContactID(id)).AllX(ctx)
	sources := lo.Flatten(lo.Map(carried, func(e *ent.Event, _ int) []any {
		listed, _ := e.Properties["sources"].([]any)
		return listed
	}))
	assert.ElementsMatch(t, []any{
		map[string]any{"kind": "broadcasts"},
		map[string]any{"kind": "automation", "automationId": float64(fixtures.AutomationStarkRenewalsID)},
		map[string]any{"kind": "everything"},
	}, sources, "the Channel's one Event names every source carried")
	assert.Equal(t, []string{"new@followed.example.com"}, lo.Map(carried, func(e *ent.Event, _ int) string { return e.Email.String() }), "it names the new address")
	assert.Equal(t, []any{contactevents.CarriedByAddressChange}, lo.Map(carried, func(e *ent.Event, _ int) any { return e.Properties["via"] }))
	unsubscribed := env.Unscoped.Event.Query().Where(event.WorkspaceID(fixtures.StarkID), event.ActionIn(systemevent.EmailUnsubscribed, systemevent.SmsUnsubscribed), event.ContactID(id)).AllX(ctx)
	assert.Empty(t, unsubscribed, "an address change is no unsubscribe")

	old, err := testhelper.Module[*unsubscribes.Module](env).Get(ctx, s, unsubscribes.Key{Channel: channels.Email, Destination: fixtures.ContactFollowedEmailEmail, Source: sendingsource.Everything()})
	require.NoError(t, err)
	assert.Equal(t, unsubscribevia.Link, *old.Via, "the old destination keeps its own row")
}

func TestAPhoneChangeCarriesTheSMSUnsubscribe(t *testing.T) {
	env := testhelper.Setup(t)
	m := testhelper.Module[*contacts.Module](env)
	s := scoped.New(env.DB, fixtures.StarkID)
	ctx := t.Context()
	id := int64(fixtures.ContactFollowedPhoneID)

	_, err := m.Update(ctx, s, id, contacts.UpdateInput{Origin: createdvia.Manual, Revision: new(testhelper.ContactRevisionIn(ctx, t, s, id)),
		Phone: patch.Set("+14155572791")})
	require.NoError(t, err)

	sms := channelOf(t, env, s, id, channels.SMS)
	assert.Equal(t, "+14155572791", *sms.Destination)
	assert.Equal(t, eligibility.StateOptedOut, sms.State)
	assert.Equal(t, map[sendingsource.Source]unsubscribevia.Via{sendingsource.Everything(): unsubscribevia.Link}, viasBySource(sms))
	carried := env.Unscoped.Event.Query().Where(event.WorkspaceID(fixtures.StarkID), event.Action(systemevent.ContactOptOutsCarried), event.ContactID(id)).AllX(ctx)
	assert.Equal(t, []string{"+14155572791"}, lo.Map(carried, func(e *ent.Event, _ int) string { return lo.FromPtr(e.Phone) }), "one Event for the Channel names the new number")
	unsubscribed := env.Unscoped.Event.Query().Where(event.WorkspaceID(fixtures.StarkID), event.Action(systemevent.SmsUnsubscribed), event.ContactID(id)).AllX(ctx)
	assert.Empty(t, unsubscribed, "an address change is no unsubscribe")
	_, err = testhelper.Module[*unsubscribes.Module](env).Get(ctx, s, unsubscribes.Key{Channel: channels.SMS, Destination: fixtures.ContactFollowedPhonePhone, Source: sendingsource.Everything()})
	assert.NoError(t, err, "the old number keeps its Unsubscribe")
}

func TestANewDestinationThatOptedOutAlreadyKeepsASingleUnsubscribe(t *testing.T) {
	env := testhelper.Setup(t)
	m := testhelper.Module[*contacts.Module](env)
	s := scoped.New(env.DB, fixtures.StarkID)
	ctx := t.Context()
	id := int64(fixtures.ContactFollowedTwiceID)

	_, err := m.Update(ctx, s, id, contacts.UpdateInput{Origin: createdvia.Manual, Revision: new(testhelper.ContactRevisionIn(ctx, t, s, id)),
		Email: patch.Set(fixtures.UnsubscribeFollowedTwiceBDestination)})
	require.NoError(t, err)

	email := channelOf(t, env, s, id, channels.Email)
	assert.Equal(t, map[sendingsource.Source]unsubscribevia.Via{sendingsource.Everything(): unsubscribevia.Link}, viasBySource(email), "the row the address held stays as it was")
}

func TestFillingOrClearingAnAliasKeyCarriesNothing(t *testing.T) {
	env := testhelper.Setup(t)
	m := testhelper.Module[*contacts.Module](env)
	s := scoped.New(env.DB, fixtures.StarkID)
	ctx := t.Context()
	id := int64(fixtures.ContactFollowedOnlyID)

	// Filling a phone the Contact lacked, and clearing the email.
	_, err := m.Update(ctx, s, id, contacts.UpdateInput{Origin: createdvia.Manual, Revision: new(testhelper.ContactRevisionIn(ctx, t, s, id)),
		Phone: patch.Set("+14155572792"), Email: patch.Clear[string]()})
	require.NoError(t, err)
	_, err = m.Update(ctx, s, id, contacts.UpdateInput{Origin: createdvia.Manual, Revision: new(testhelper.ContactRevisionIn(ctx, t, s, id)),
		Email: patch.Set("filled@nothing.example.com")})
	require.NoError(t, err)

	smsOptOuts := channelOf(t, env, s, id, channels.SMS).OptOuts
	emailOptOuts := channelOf(t, env, s, id, channels.Email).OptOuts
	assert.Empty(t, smsOptOuts, "a phone filled where there was none carries nothing")
	assert.Empty(t, emailOptOuts, "an address filled after a clear inherits nothing")
}

// An opt-out of a Topic follows the person to a changed address like any other (ADR 0276), and it
// stays the Topic's, which renaming does not move.
func TestAnEmailChangeCarriesATopicOptOutToTheNewAddress(t *testing.T) {
	env := testhelper.Setup(t)
	m := testhelper.Module[*contacts.Module](env)
	s := scoped.New(env.DB, fixtures.AcmeID)
	ctx := t.Context()
	id := int64(fixtures.ContactAliceID)
	promotions := sendingsource.Topic(fixtures.TopicPromotionsID)
	// test writes: the opt-out of a Topic that the address change must carry is the input of the test, and no fixture holds one
	_, err := testhelper.Module[*unsubscribes.Module](env).Add(ctx, s, unsubscribes.OptOut{
		Channel: channels.Email, Destination: fixtures.ContactAliceEmail, Source: promotions, ContactID: id,
		Via: unsubscribevia.Manual, At: consentorder.At(time.Now()),
	})
	require.NoError(t, err)

	_, err = m.Update(ctx, s, id, contacts.UpdateInput{Origin: createdvia.Manual, Revision: new(testhelper.ContactRevisionIn(ctx, t, s, id)),
		Email: patch.Set("alice.new@example.com"), EmailVerified: patch.Set(emailverifiedvia.Server)})
	require.NoError(t, err)

	email := channelOf(t, env, s, id, channels.Email)
	assert.Equal(t, "alice.new@example.com", *email.Destination)
	assert.Equal(t, eligibility.StateMayReceive, email.State, "an opt-out of a Topic changes no Channel state")
	assert.Equal(t, map[sendingsource.Source]unsubscribevia.Via{promotions: unsubscribevia.Manual}, viasBySource(email))
}
