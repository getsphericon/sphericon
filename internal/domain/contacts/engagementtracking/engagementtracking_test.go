package engagementtracking_test

import (
	"testing"

	"entgo.io/ent/dialect/sql"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/contact"
	"github.com/getsphericon/sphericon/ent/predicate"
	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/domain/contacts/engagementtracking"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/channels"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// The three Contacts the SQL form is read over: Alice refused tracking, Bob granted it, Liam has
// nothing recorded.
var trio = []int64{fixtures.ContactAliceID, fixtures.ContactBobID, fixtures.ContactLiamID}

// recordTrio records Alice's refusal and Bob's grant, as a member does on the Contact card.
func recordTrio(t *testing.T, env *testhelper.TestEnv) {
	t.Helper()
	m := testhelper.Module[*engagementtracking.Module](env)
	s := env.DB.Scoped(fixtures.AcmeID)
	for address, state := range map[string]engagementtracking.State{fixtures.ContactAliceEmail: engagementtracking.Denied, fixtures.ContactBobEmail: engagementtracking.Granted} {
		_, err := m.Record(t.Context(), s, engagementtracking.RecordInput{Channel: channels.Email, Destination: address, State: state, Provenance: engagementtracking.Manual})
		require.NoError(t, err)
	}
}

// trioWhere is the Contacts of the trio the predicate keeps.
func trioWhere(t *testing.T, env *testhelper.TestEnv, where func(channels.Channel, engagementtracking.Decision, string) func(*sql.Selector), d engagementtracking.Decision) []int64 {
	t.Helper()
	ids, err := env.DB.Scoped(fixtures.AcmeID).Contact().Query().
		Where(contact.IDIn(trio...), predicate.Contact(where(channels.Email, d, contact.FieldEmail))).
		IDs(t.Context())
	require.NoError(t, err)
	return ids
}

// Under track, every Destination is tracked but one that refused.
func TestTheSQLFormTracksAllButARefusalUnderTrack(t *testing.T) {
	env := testhelper.Setup(t)
	recordTrio(t, env)

	untracked := trioWhere(t, env, engagementtracking.UntrackedWhere, engagementtracking.Track)

	assert.ElementsMatch(t, []int64{fixtures.ContactAliceID}, untracked)
}

// Under dont_track, only a Destination that granted is tracked.
func TestTheSQLFormTracksOnlyAGrantUnderDontTrack(t *testing.T) {
	env := testhelper.Setup(t)
	recordTrio(t, env)

	untracked := trioWhere(t, env, engagementtracking.UntrackedWhere, engagementtracking.DontTrack)

	assert.ElementsMatch(t, []int64{fixtures.ContactAliceID, fixtures.ContactLiamID}, untracked)
}

// One Destination's effective consent follows the Workspace's default where nothing is recorded,
// and the consent where one is.
func TestTheEffectiveConsentOfOneDestinationFollowsTheDefault(t *testing.T) {
	env := testhelper.Setup(t)
	m := testhelper.Module[*engagementtracking.Module](env)
	s := env.DB.Scoped(fixtures.TrackOffID)

	liam, err := m.Of(t.Context(), s, channels.Email, fixtures.TrackOffLiamEmail)
	require.NoError(t, err)
	bob, err := m.Of(t.Context(), s, channels.Email, fixtures.TrackOffBobEmail)
	require.NoError(t, err)

	assert.Equal(t, engagementtracking.DontTrack, liam.Effective, "nothing recorded: the default")
	assert.Equal(t, engagementtracking.Track, bob.Effective, "granted")
}

// A refusal stands whatever the Workspace's default; a grant, and nothing recorded, are no refusal.
func TestOnlyARecordedRefusalIsRefusedWhateverTheDefault(t *testing.T) {
	env := testhelper.Setup(t)
	m := testhelper.Module[*engagementtracking.Module](env)
	s := env.DB.Scoped(fixtures.TrackOffID)

	alice, err := m.Refused(t.Context(), s, channels.Email, fixtures.TrackOffAliceEmail)
	require.NoError(t, err)
	bob, err := m.Refused(t.Context(), s, channels.Email, fixtures.TrackOffBobEmail)
	require.NoError(t, err)
	liam, err := m.Refused(t.Context(), s, channels.Email, fixtures.TrackOffLiamEmail)
	require.NoError(t, err)

	assert.True(t, alice, "denied")
	assert.False(t, bob, "granted")
	assert.False(t, liam, "nothing recorded, under a default that does not track")
}

// A number's refusal outlives the Erasure of the Contact whose phone it was, kept by the number's
// hash: for a Contact made again with the number, one Destination's answer and the SQL form agree
// that it is not tracked. Initech's ContactRefuser refused tracking of its number.
func TestARefusalOfAnErasedNumberHoldsInTheSQLFormAsForOneDestination(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	number := fixtures.ContactRefuserPhone
	eraser := env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.InitechID, apitokens.ScopeContactsErase))
	// test writes: the Contact erasure is the operation under test: the refusal of the number must outlive it
	erased := eraser.ContactsDelete(ctx, externalapi.ContactsDeleteParams{ID: testhelper.EID[externalapi.EntityId](fixtures.ContactRefuserID)})
	require.NoError(t, erased)
	// test writes: the Contact made again with the number is what the refusal must still hold for: the SQL form and the destination's answer are compared on it
	again, err := env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.InitechID, apitokens.ScopeContactsWrite)).ContactsCreate(ctx, &externalapi.CreateContactInput{Phone: externalapi.NewOptNilString(number)}, externalapi.ContactsCreateParams{})
	require.NoError(t, err)
	s := env.DB.Scoped(fixtures.InitechID)

	one, err := testhelper.Module[*engagementtracking.Module](env).Of(ctx, s, channels.SMS, number)
	require.NoError(t, err)
	untracked, err := s.Contact().Query().
		Where(contact.ID(testhelper.Key(again.Response.ID)), predicate.Contact(engagementtracking.UntrackedWhere(channels.SMS, engagementtracking.Track, contact.FieldPhone))).
		Exist(ctx)
	require.NoError(t, err)

	assert.Equal(t, engagementtracking.DontTrack, one.Effective)
	assert.True(t, untracked)
}
