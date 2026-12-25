package contacts_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/confirmation"
	"github.com/getsphericon/sphericon/ent/event"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contacts"
	"github.com/getsphericon/sphericon/internal/domain/contacts/eligibility"
	"github.com/getsphericon/sphericon/internal/domain/contacts/segments"
	"github.com/getsphericon/sphericon/internal/domain/contacts/stateless/consentorder"
	"github.com/getsphericon/sphericon/internal/domain/contacts/unsubscribes"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/events/contactevents"
	"github.com/getsphericon/sphericon/internal/kernel/linktarget"
	"github.com/getsphericon/sphericon/internal/kernel/pagination"
	"github.com/getsphericon/sphericon/internal/kernel/patch"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/contactsource"
	"github.com/getsphericon/sphericon/internal/vocabulary/provenance"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendingsource"
	"github.com/getsphericon/sphericon/internal/vocabulary/skipreason"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
	"github.com/getsphericon/sphericon/internal/vocabulary/unsubscribevia"
)

func changeEmail(t *testing.T, env *testhelper.TestEnv, id int64, to string) {
	t.Helper()
	s := env.DB.Scoped(fixtures.CarrierID)
	// test writes: the change of address is the operation under test, made through the console's update
	_, err := testhelper.Module[*contacts.Module](env).Update(t.Context(), s, id, contacts.UpdateInput{
		Origin: contactsource.Manual, Revision: new(testhelper.ContactRevisionIn(t.Context(), t, s, id)), Email: patch.Set(to),
	})
	require.NoError(t, err)
}

// confirmedAs is how the Confirmation of the destination was obtained, "" when it has none.
func confirmedAs(t *testing.T, env *testhelper.TestEnv, ch channels.Channel, destination string) provenance.Confirmation {
	t.Helper()
	row := confirmationOf(t, env, ch, destination)
	if row == nil {
		return ""
	}
	return row.Provenance
}

func confirmationOf(t *testing.T, env *testhelper.TestEnv, ch channels.Channel, destination string) *ent.Confirmation {
	t.Helper()
	row, err := env.Unscoped.Confirmation.Query().Where(confirmation.WorkspaceID(fixtures.CarrierID), confirmation.ChannelEQ(ch), confirmation.DestinationEQ(destination)).Only(t.Context())
	if ent.IsNotFound(err) {
		return nil
	}
	require.NoError(t, err)
	return row
}

func TestAnEmailChangeCarriesTheConfirmationToTheNewAddress(t *testing.T) {
	env := testhelper.Setup(t)
	id := int64(fixtures.ContactCarryBasicID)

	changeEmail(t, env, id, "carry-new@carried.example.com")

	carried := confirmationOf(t, env, channels.Email, "carry-new@carried.example.com")
	require.NotNil(t, carried)
	assert.Equal(t, provenance.Carried, carried.Provenance)
	assert.Equal(t, id, lo.FromPtr(carried.ContactID))
	old := confirmationOf(t, env, channels.Email, fixtures.ContactCarryBasicEmail)
	require.NotNil(t, old, "the old address keeps its Confirmation")
	assert.Equal(t, provenance.ImportedConfirmation, old.Provenance)

	s := env.DB.Scoped(fixtures.CarrierID)
	fact := channelOf(t, env, s, id, channels.Email).Confirmation
	require.NotNil(t, fact)
	assert.Equal(t, provenance.Carried, fact.Provenance, "the Contact's consent says it was carried")

	confirmed := env.Unscoped.Event.Query().Where(event.WorkspaceID(fixtures.CarrierID), event.Action(systemevent.EmailConfirmed), event.ContactID(id), event.Email("carry-new@carried.example.com")).AllX(t.Context())
	type seen struct {
		history         bool
		provenance, via any
	}
	assert.Equal(t, []seen{{history: true, provenance: "carried", via: contactevents.CarriedByAddressChange}},
		lo.Map(confirmed, func(e *ent.Event, _ int) seen {
			return seen{history: events.WasHistory(e), provenance: e.Properties["provenance"], via: e.Properties["via"]}
		}), "one Event, history that starts nothing, naming the change of address")
}

// A carried Confirmation never replaces one that stands at the new address.
func TestACarriedConfirmationNeverReplacesOneStanding(t *testing.T) {
	env := testhelper.Setup(t)

	changeEmail(t, env, fixtures.ContactCarryKeptID, fixtures.ConfirmationCarryKeptNewAddressDestination)

	got := confirmedAs(t, env, channels.Email, fixtures.ConfirmationCarryKeptNewAddressDestination)
	assert.Equal(t, provenance.ImportedConfirmation, got)
}

func TestAnEverythingOptOutOfTheNewAddressMeansNoConfirmation(t *testing.T) {
	env := testhelper.Setup(t)

	// The new address opted out of everything itself.
	changeEmail(t, env, fixtures.ContactCarryOwnOptOutID, "own-new@carried.example.com")
	got := confirmedAs(t, env, channels.Email, "own-new@carried.example.com")
	assert.Empty(t, got)

	// The old address's own opt-out of everything is carried, and then so is nothing else.
	changeEmail(t, env, fixtures.ContactCarryLeftID, "left-new@carried.example.com")
	got = confirmedAs(t, env, channels.Email, "left-new@carried.example.com")
	assert.Empty(t, got)
}

func TestAPhoneChangeCarriesNoConfirmationAndAFilledOrClearedAddressCarriesNone(t *testing.T) {
	env := testhelper.Setup(t)
	s := env.DB.Scoped(fixtures.CarrierID)
	m := testhelper.Module[*contacts.Module](env)
	id := int64(fixtures.ContactCarryPhoneID)

	_, err := m.Update(t.Context(), s, id, contacts.UpdateInput{Origin: contactsource.Manual, Revision: new(testhelper.ContactRevisionIn(t.Context(), t, s, id)), Phone: patch.Set("+14155573002")})
	require.NoError(t, err)
	got := confirmedAs(t, env, channels.SMS, "+14155573002")
	assert.Empty(t, got, "a phone's Confirmation is not carried")

	// The address is cleared, then filled again: neither carries.
	_, err = m.Update(t.Context(), s, id, contacts.UpdateInput{Origin: contactsource.Manual, Revision: new(testhelper.ContactRevisionIn(t.Context(), t, s, id)), Email: patch.Clear[string]()})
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
	s := env.DB.Scoped(fixtures.CarrierID)

	changeEmail(t, env, fixtures.ContactCarrySuppressedID, fixtures.SuppressionCarryNewAddressDestination)

	got := confirmedAs(t, env, channels.Email, fixtures.SuppressionCarryNewAddressDestination)
	assert.Equal(t, provenance.Carried, got, "the Confirmation is carried, as it is to any address")
	decision, err := eligibility.New().Check(t.Context(), s, eligibility.CheckInput{
		Channel: channels.Email, Destination: fixtures.SuppressionCarryNewAddressDestination, Mode: eligibility.Marketing(sendingsource.Broadcasts()),
	})
	require.NoError(t, err)
	assert.Equal(t, eligibility.Decision{Reason: skipreason.Suppressed}, decision)
}

// A Segment on the confirmed Event includes the Contact the Confirmation was carried for: the old address's own
// confirmation is one Event of the Contact, so two stand only once the carry has recorded its own.
func TestASegmentOnTheConfirmedEventIncludesTheContactAfterTheCarry(t *testing.T) {
	env := testhelper.Setup(t)
	s := env.DB.Scoped(fixtures.CarrierID)
	id := int64(fixtures.ContactCarrySegmentID)
	members := func() []int64 {
		page, err := testhelper.Module[*segments.Module](env).ContactsList(t.Context(), s, segments.ContactsListInput{SegmentID: new(int64(fixtures.SegmentCarrierConfirmedLatelyID)), Page: pagination.Params{Page: 1, PageSize: 100}})
		require.NoError(t, err)
		return lo.Map(page.Items, func(c *ent.Contact, _ int) int64 { return c.ID })
	}

	changeEmail(t, env, id, "seg-new@carried.example.com")

	assert.Equal(t, []int64{id}, members())
}

// A double opt-in the person gives later replaces the carried Confirmation CarryCarried holds.
func TestADoubleOptInAtTheNewAddressReplacesTheCarriedConfirmation(t *testing.T) {
	env := testhelper.Setup(t)
	link, err := env.Tracker.ConfirmURL(linktarget.Confirmation{
		Destination: fixtures.ConfirmationCarryCarriedDestination, WorkspaceID: fixtures.CarrierID, ContactID: fixtures.ContactCarryCarriedID,
	})
	require.NoError(t, err)
	_, token, ok := strings.Cut(link, "/e/confirm/")
	require.True(t, ok)
	req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/ui/confirmations/"+token, nil)
	req.RemoteAddr = "203.0.113.10:12345"

	// test writes: the person following the confirmation link is the operation under test
	require.Equal(t, http.StatusNoContent, env.Serve(req).Code)

	got := confirmedAs(t, env, channels.Email, fixtures.ConfirmationCarryCarriedDestination)
	assert.Equal(t, provenance.DoubleOptIn, got)
	confirmed := env.QueuedOne(t, systemevent.EmailConfirmed, map[string]any{"email": fixtures.ConfirmationCarryCarriedDestination})
	assert.Equal(t, "203.0.113.10", confirmed.Data["ip"])
}

// An opt-out of everything that commits at the same moment as the change of address is not missed: the carry
// holds the new address's consent stamp before it reads the opt-out, so it waits for the opt-out and then sees it.
// The opt-out is held open here, so the change of address meets it uncommitted.
func TestAnOptOutOfEverythingCommittingWithTheChangeOfAddressIsNotMissedByTheCarry(t *testing.T) {
	env := testhelper.Setup(t, testhelper.Committed())
	s := env.DB.Scoped(fixtures.CarrierID)
	const to = "race-new@carried.example.com"
	id := int64(fixtures.ContactCarryRaceID)
	unsubs := testhelper.Module[*unsubscribes.Module](env)
	revision := testhelper.ContactRevisionIn(t.Context(), t, s, id)

	release := env.HoldOpen(t, s, func(ts *ent.Scoped, _ events.Publisher) error {
		// test writes: the opt-out committing at the same moment is the race under test
		_, err := unsubs.Add(t.Context(), ts, unsubscribes.OptOut{
			Channel: channels.Email, Destination: to, Source: sendingsource.Everything(), Via: unsubscribevia.Link, At: consentorder.At(time.Now()),
		})
		return err
	})
	errs := env.QueueBehind(t, release, testhelper.Writer{Name: "change of address", Run: func() error {
		// test writes: the change of address is the operation under test, racing the opt-out
		_, err := testhelper.Module[*contacts.Module](env).Update(t.Context(), s, id, contacts.UpdateInput{
			Origin: contactsource.Manual, Revision: &revision, Email: patch.Set(to),
		})
		return err
	}})

	require.NoError(t, errs["change of address"])
	carried := confirmedAs(t, env, channels.Email, to)
	assert.Empty(t, carried, "the opt-out stands, so no Confirmation is carried over it")
}
