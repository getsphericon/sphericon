package contacts_test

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
	"github.com/getsphericon/sphericon/internal/domain/contacts/confirmations"
	"github.com/getsphericon/sphericon/internal/domain/contacts/consentstamps"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contacts"
	"github.com/getsphericon/sphericon/internal/domain/contacts/eligibility"
	"github.com/getsphericon/sphericon/internal/domain/contacts/segments"
	"github.com/getsphericon/sphericon/internal/domain/contacts/suppressions"
	"github.com/getsphericon/sphericon/internal/domain/contacts/unsubscribes"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/events/contactevents"
	"github.com/getsphericon/sphericon/internal/kernel/linktarget"
	"github.com/getsphericon/sphericon/internal/kernel/patch"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/usecase/segmentsaving"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendingsource"
	"github.com/getsphericon/sphericon/internal/vocabulary/skipreason"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

// confirmedContact makes a Contact of Stark with the email and phone given ("" for none) and
// confirms each by the evidence an API client collected.
func confirmedContact(t *testing.T, env *testhelper.TestEnv, email, phone string) int64 {
	t.Helper()
	s := env.DB.Scoped(fixtures.StarkID)
	// test writes: the Contact an address change then replaces is the setup, made the way the console makes one
	c, err := testhelper.Module[*contacts.Module](env).Create(t.Context(), s, contact.SourceManual, contacts.CreateInput{
		Email: lo.EmptyableToPtr(email), Phone: lo.EmptyableToPtr(phone),
	})
	require.NoError(t, err)
	for ch, dest := range map[channels.Channel]string{channels.Email: email, channels.SMS: phone} {
		if dest == "" {
			continue
		}
		// test writes: the consent standing before the change is the setup, recorded the way a caller records it
		_, err = testhelper.Module[*confirmations.Module](env).Confirm(t.Context(), s, confirmations.ConfirmInput{
			Channel: ch, Destination: dest, Evidence: confirmations.Evidence{Wording: "I agree", Source: "form", Brand: "Stark"},
		})
		require.NoError(t, err)
	}
	return c.ID
}

func changeEmail(t *testing.T, env *testhelper.TestEnv, id int64, to string) {
	t.Helper()
	s := env.DB.Scoped(fixtures.StarkID)
	// test writes: the change of address is the operation under test, made through the console's update
	_, err := testhelper.Module[*contacts.Module](env).Update(t.Context(), s, id, contacts.UpdateInput{
		Origin: contact.SourceManual, Revision: new(testhelper.ContactRevisionIn(t.Context(), t, s, id)), Email: patch.Set(to),
	})
	require.NoError(t, err)
}

// confirmedAs is how the Confirmation of the destination was obtained, "" when it has none.
func confirmedAs(t *testing.T, env *testhelper.TestEnv, ch channels.Channel, destination string) confirmation.Provenance {
	t.Helper()
	row := confirmationOf(t, env, ch, destination)
	if row == nil {
		return ""
	}
	return row.Provenance
}

func confirmationOf(t *testing.T, env *testhelper.TestEnv, ch channels.Channel, destination string) *ent.Confirmation {
	t.Helper()
	row, err := env.Unscoped.Confirmation.Query().Where(confirmation.WorkspaceID(fixtures.StarkID), confirmation.ChannelEQ(ch), confirmation.DestinationEQ(destination)).Only(t.Context())
	if ent.IsNotFound(err) {
		return nil
	}
	require.NoError(t, err)
	return row
}

func TestAnEmailChangeCarriesTheConfirmationToTheNewAddress(t *testing.T) {
	env := testhelper.Setup(t)
	id := confirmedContact(t, env, "carry-old@carried.example.com", "")

	changeEmail(t, env, id, "carry-new@carried.example.com")

	carried := confirmationOf(t, env, channels.Email, "carry-new@carried.example.com")
	require.NotNil(t, carried)
	assert.Equal(t, confirmation.ProvenanceCarried, carried.Provenance)
	assert.Equal(t, id, lo.FromPtr(carried.ContactID))
	old := confirmationOf(t, env, channels.Email, "carry-old@carried.example.com")
	require.NotNil(t, old, "the old address keeps its Confirmation")
	assert.Equal(t, confirmation.ProvenanceImported, old.Provenance)

	s := env.DB.Scoped(fixtures.StarkID)
	fact := channelOf(t, env, s, id, channels.Email).Confirmation
	require.NotNil(t, fact)
	assert.Equal(t, confirmation.ProvenanceCarried, fact.Provenance, "the Contact's consent says it was carried")

	confirmed := env.Unscoped.Event.Query().Where(event.WorkspaceID(fixtures.StarkID), event.Action(systemevent.MarketingConfirmed), event.ContactID(id), event.Email("carry-new@carried.example.com")).AllX(t.Context())
	type seen struct {
		history         bool
		provenance, via any
	}
	assert.Equal(t, []seen{{history: true, provenance: "carried", via: contactevents.CarriedByAddressChange}},
		lo.Map(confirmed, func(e *ent.Event, _ int) seen {
			return seen{history: events.WasHistory(e), provenance: e.Properties["provenance"], via: e.Properties["via"]}
		}), "one Event, history that starts nothing, naming the change of address")
}

func TestACarriedConfirmationNeverReplacesOneStandingAndALaterOneReplacesIt(t *testing.T) {
	env := testhelper.Setup(t)
	s := env.DB.Scoped(fixtures.StarkID)
	evidence := confirmations.Evidence{Wording: "I agree", Source: "form", Brand: "Stark"}
	confs := testhelper.Module[*confirmations.Module](env)

	// The new address stands confirmed already.
	kept := confirmedContact(t, env, "keep-old@carried.example.com", "")
	// test writes: the consent standing before the change is the setup, recorded the way a caller records it
	_, err := confs.Confirm(t.Context(), s, confirmations.ConfirmInput{Channel: channels.Email, Destination: "keep-new@carried.example.com", Evidence: evidence})
	require.NoError(t, err)
	changeEmail(t, env, kept, "keep-new@carried.example.com")
	got := confirmedAs(t, env, channels.Email, "keep-new@carried.example.com")
	assert.Equal(t, confirmation.ProvenanceImported, got)

	// A double opt-in given later replaces the carried one.
	moved := confirmedContact(t, env, "later-old@carried.example.com", "")
	changeEmail(t, env, moved, "later-new@carried.example.com")
	got = confirmedAs(t, env, channels.Email, "later-new@carried.example.com")
	require.Equal(t, confirmation.ProvenanceCarried, got)
	// test writes: the consent standing before the change is the setup, recorded the way a caller records it
	_, err = confs.Confirm(t.Context(), s, confirmations.ConfirmInput{Channel: channels.Email, Destination: "later-new@carried.example.com", Evidence: evidence})
	require.NoError(t, err)
	got = confirmedAs(t, env, channels.Email, "later-new@carried.example.com")
	assert.Equal(t, confirmation.ProvenanceImported, got)
}

func TestAnEverythingOptOutOfTheNewAddressMeansNoConfirmation(t *testing.T) {
	env := testhelper.Setup(t)
	s := env.DB.Scoped(fixtures.StarkID)
	unsubs := testhelper.Module[*unsubscribes.Module](env)

	// The new address opted out of everything itself.
	own := confirmedContact(t, env, "own-old@carried.example.com", "")
	// test writes: the consent standing before the change is the setup, recorded the way a caller records it
	_, err := unsubs.Add(t.Context(), s, unsubscribes.OptOut{
		Channel: channels.Email, Destination: "own-new@carried.example.com", Source: sendingsource.Everything(), Via: unsubscribe.ViaLink, At: consentstamps.At(time.Now()),
	})
	require.NoError(t, err)
	changeEmail(t, env, own, "own-new@carried.example.com")
	got := confirmedAs(t, env, channels.Email, "own-new@carried.example.com")
	assert.Empty(t, got)

	// The old address's own opt-out of everything is carried, and then so is nothing else.
	left := confirmedContact(t, env, "left-old@carried.example.com", "")
	// test writes: the consent standing before the change is the setup, recorded the way a caller records it
	_, err = unsubs.Add(t.Context(), s, unsubscribes.OptOut{
		Channel: channels.Email, Destination: "left-old@carried.example.com", Source: sendingsource.Everything(), ContactID: left, Via: unsubscribe.ViaLink, At: consentstamps.At(time.Now()),
	})
	require.NoError(t, err)
	changeEmail(t, env, left, "left-new@carried.example.com")
	got = confirmedAs(t, env, channels.Email, "left-new@carried.example.com")
	assert.Empty(t, got)
}

func TestAPhoneChangeCarriesNoConfirmationAndAFilledOrClearedAddressCarriesNone(t *testing.T) {
	env := testhelper.Setup(t)
	s := env.DB.Scoped(fixtures.StarkID)
	m := testhelper.Module[*contacts.Module](env)
	id := confirmedContact(t, env, "plain@carried.example.com", "+14155573001")

	_, err := m.Update(t.Context(), s, id, contacts.UpdateInput{Origin: contact.SourceManual, Revision: new(testhelper.ContactRevisionIn(t.Context(), t, s, id)), Phone: patch.Set("+14155573002")})
	require.NoError(t, err)
	got := confirmedAs(t, env, channels.SMS, "+14155573002")
	assert.Empty(t, got, "a phone's Confirmation is not carried")

	// The address is cleared, then filled again: neither carries.
	_, err = m.Update(t.Context(), s, id, contacts.UpdateInput{Origin: contact.SourceManual, Revision: new(testhelper.ContactRevisionIn(t.Context(), t, s, id)), Email: patch.Clear[string]()})
	require.NoError(t, err)
	changeEmail(t, env, id, "filled@carried.example.com")
	got = confirmedAs(t, env, channels.Email, "filled@carried.example.com")
	assert.Empty(t, got)
	// Written again unchanged carries nothing either.
	changeEmail(t, env, id, "filled@carried.example.com")
	got = confirmedAs(t, env, channels.Email, "filled@carried.example.com")
	assert.Empty(t, got)
}

// A Suppression of the new address stands: the carry lifts nothing.
func TestASuppressionOfTheNewAddressStillStopsMailAfterTheCarry(t *testing.T) {
	env := testhelper.Setup(t)
	s := env.DB.Scoped(fixtures.StarkID)
	id := confirmedContact(t, env, "supp-old@carried.example.com", "")
	// test writes: the Suppression the new address already holds is the setup
	_, err := testhelper.Module[*suppressions.Module](env).AddManual(t.Context(), s, channels.Email, "supp-new@carried.example.com")
	require.NoError(t, err)

	changeEmail(t, env, id, "supp-new@carried.example.com")

	got := confirmedAs(t, env, channels.Email, "supp-new@carried.example.com")
	assert.Equal(t, confirmation.ProvenanceCarried, got, "the Confirmation is carried, as it is to any address")
	decision, err := eligibility.New().Check(t.Context(), s, eligibility.CheckInput{
		Channel: channels.Email, Destination: "supp-new@carried.example.com", Mode: eligibility.Marketing(sendingsource.Broadcasts()),
	})
	require.NoError(t, err)
	assert.Equal(t, eligibility.Decision{Reason: skipreason.Suppressed}, decision)
}

// A Segment on the confirmed Event includes the Contact the Confirmation was carried for.
func TestASegmentOnTheConfirmedEventIncludesTheContactAfterTheCarry(t *testing.T) {
	env := testhelper.Setup(t)
	s := env.DB.Scoped(fixtures.StarkID)
	// The old address's own confirmation is one Event of the Contact, so two stand only once the carry has recorded its own.
	id := confirmedContact(t, env, "seg-old@carried.example.com", "")
	// test writes: the Segment on the confirmed Event is the setup the Contact is read against
	seg, err := testhelper.Module[*segmentsaving.UseCase](env).Create(t.Context(), s, segments.CreateInput{Name: "Confirmed lately", Condition: new(testhelper.SegmentCondition(t,
		`{"kind":"group","combinator":"and","entries":[{"kind":"event","action":"marketing.confirmed","operator":"atLeast","times":2,"withinDays":1},`+
			`{"kind":"attribute","attribute":"email","test":{"kind":"text","operator":"eq","value":"seg-new@carried.example.com"}}]}`))})
	require.NoError(t, err)
	members := func() []int64 {
		page, err := testhelper.Module[*segments.Module](env).Contacts(t.Context(), s, segments.ContactsInput{SegmentID: &seg.ID, Limit: 1000})
		require.NoError(t, err)
		return lo.Map(page.Items, func(c *ent.Contact, _ int) int64 { return c.ID })
	}

	changeEmail(t, env, id, "seg-new@carried.example.com")

	assert.Equal(t, []int64{id}, members())
}

// A double opt-in the person gives later replaces the carried Confirmation.
func TestADoubleOptInAtTheNewAddressReplacesTheCarriedConfirmation(t *testing.T) {
	env := testhelper.Setup(t)
	s := env.DB.Scoped(fixtures.StarkID)
	id := confirmedContact(t, env, "dopt-old@carried.example.com", "")
	changeEmail(t, env, id, "dopt-new@carried.example.com")
	carried := confirmedAs(t, env, channels.Email, "dopt-new@carried.example.com")
	require.Equal(t, confirmation.ProvenanceCarried, carried)

	// test writes: the person following the confirmation link is the operation under test
	err := testhelper.Module[*confirmations.Module](env).RecordConfirmation(t.Context(), s, linktarget.Confirmation{
		Destination: "dopt-new@carried.example.com", WorkspaceID: fixtures.StarkID, ContactID: id,
	}, "203.0.113.10")
	require.NoError(t, err)

	got := confirmedAs(t, env, channels.Email, "dopt-new@carried.example.com")
	assert.Equal(t, confirmation.ProvenanceDoubleOptIn, got)
}
