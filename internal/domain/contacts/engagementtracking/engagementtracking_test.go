package engagementtracking_test

import (
	"testing"

	"entgo.io/ent/dialect/sql"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/contact"
	"github.com/getsphericon/sphericon/ent/predicate"
	"github.com/getsphericon/sphericon/ent/workspace"
	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/domain/contacts/engagementtracking"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/domain/identity/workspaces"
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
	recordTrio(t, env)
	m := testhelper.Module[*engagementtracking.Module](env)
	s := env.DB.Scoped(fixtures.AcmeID)
	// test writes: the Workspace default is the setting under test: the effective consent follows it
	_, err := testhelper.Module[*workspaces.Module](env).SetEngagementTrackingDefault(t.Context(), s,
		new(env.WorkspaceRevision(t.Context(), t, fixtures.AcmeID)), workspace.EngagementTrackingDefaultDontTrack)
	require.NoError(t, err)

	liam, err := m.Of(t.Context(), s, channels.Email, fixtures.ContactLiamEmail)
	require.NoError(t, err)
	bob, err := m.Of(t.Context(), s, channels.Email, fixtures.ContactBobEmail)
	require.NoError(t, err)

	assert.Equal(t, engagementtracking.DontTrack, liam.Effective, "nothing recorded: the default")
	assert.Equal(t, engagementtracking.Track, bob.Effective, "granted")
}

// A refusal stands whatever the Workspace's default; a grant, and nothing recorded, are no refusal.
func TestOnlyARecordedRefusalIsRefusedWhateverTheDefault(t *testing.T) {
	env := testhelper.Setup(t)
	recordTrio(t, env)
	m := testhelper.Module[*engagementtracking.Module](env)
	s := env.DB.Scoped(fixtures.AcmeID)
	// test writes: the Workspace default is the setting under test: a recorded refusal stands whatever it is
	_, err := testhelper.Module[*workspaces.Module](env).SetEngagementTrackingDefault(t.Context(), s,
		new(env.WorkspaceRevision(t.Context(), t, fixtures.AcmeID)), workspace.EngagementTrackingDefaultDontTrack)
	require.NoError(t, err)

	alice, err := m.Refused(t.Context(), s, channels.Email, fixtures.ContactAliceEmail)
	require.NoError(t, err)
	bob, err := m.Refused(t.Context(), s, channels.Email, fixtures.ContactBobEmail)
	require.NoError(t, err)
	liam, err := m.Refused(t.Context(), s, channels.Email, fixtures.ContactLiamEmail)
	require.NoError(t, err)

	assert.True(t, alice, "denied")
	assert.False(t, bob, "granted")
	assert.False(t, liam, "nothing recorded, under a default that does not track")
}

// A number's refusal outlives the Erasure of the Contact whose phone it was, kept by the number's
// hash: for a Contact made again with the number, one Destination's answer and the SQL form agree
// that it is not tracked.
func TestARefusalOfAnErasedNumberHoldsInTheSQLFormAsForOneDestination(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	c := env.ExternalScoped(t, apitokens.ScopeContactsWrite, apitokens.ScopeContactsErase)
	number := "+14155550851"
	// test writes: the Contact create is a step of the erasure scenario under test
	first, err := c.ContactsCreate(ctx, &externalapi.CreateContactInput{Phone: externalapi.NewOptNilString(number)}, externalapi.ContactsCreateParams{})
	require.NoError(t, err)
	// test writes: recording the refusal is the step of the erasure scenario under test
	_, err = c.EngagementTrackingCreate(ctx, &externalapi.RecordEngagementTrackingInput{
		Channel: externalapi.EngagementTrackingChannelSMS, Destination: number, State: externalapi.EngagementTrackingStateDenied,
	}, externalapi.EngagementTrackingCreateParams{})
	require.NoError(t, err)
	// test writes: the Contact erasure is the operation under test: the refusal of the number must outlive it
	require.NoError(t, c.ContactsDelete(ctx, externalapi.ContactsDeleteParams{ID: first.Response.ID}))
	// test writes: the Contact made again with the number is the step the SQL form and the destination's answer are compared on
	again, err := c.ContactsCreate(ctx, &externalapi.CreateContactInput{Phone: externalapi.NewOptNilString(number)}, externalapi.ContactsCreateParams{})
	require.NoError(t, err)
	s := env.DB.Scoped(fixtures.AcmeID)

	one, err := testhelper.Module[*engagementtracking.Module](env).Of(ctx, s, channels.SMS, number)
	require.NoError(t, err)
	untracked, err := s.Contact().Query().
		Where(contact.ID(testhelper.Key(again.Response.ID)), predicate.Contact(engagementtracking.UntrackedWhere(channels.SMS, engagementtracking.Track, contact.FieldPhone))).
		Exist(ctx)
	require.NoError(t, err)

	assert.Equal(t, engagementtracking.DontTrack, one.Effective)
	assert.True(t, untracked)
}
