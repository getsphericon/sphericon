package contacterasure_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/engagementtrackingconsent"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/contacts/engagementtracking"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/usecase/contacterasure"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
)

// An Erasure keeps the tracking refusal of the Contact's number by the number's hash, as it keeps
// its opt-out (ADR 0120, ADR 0021): the number leaves only its hash.
func TestAnErasureKeepsTheTrackingRefusalOfANumberByItsHash(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()

	err := erase(t, env, fixtures.TrackErasureID, contacterasure.Identifier{ContactID: fixtures.TrackErasureTessID})
	require.NoError(t, err)

	named, err := env.Unscoped.EngagementTrackingConsent.Query().Where(engagementtrackingconsent.Destination(fixtures.TrackErasureTessPhone)).Exist(ctx)
	require.NoError(t, err)
	kept, err := env.Unscoped.EngagementTrackingConsent.Query().Where(
		engagementtrackingconsent.ChannelEQ(channels.SMS), engagementtrackingconsent.Destination(sha256Hex(fixtures.TrackErasureTessPhone)),
	).Only(ctx)
	require.NoError(t, err)
	assert.False(t, named, "no consent names the number")
	assert.Equal(t, engagementtracking.Denied, kept.State)
}

// An Erasure deletes the tracking grant of the Contact's Telegram chat, as it deletes a
// Confirmation: the user id follows the default again.
func TestAnErasureDropsTheTrackingGrantOfAChat(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()

	err := erase(t, env, fixtures.TrackErasureID, contacterasure.Identifier{ContactID: fixtures.TrackErasureLiaID})
	require.NoError(t, err)

	after, err := testhelper.Module[*engagementtracking.Module](env).Of(ctx, scoped.New(env.DB, fixtures.TrackErasureID), channels.Telegram, fixtures.BindingTrackErasureLiaDestination)
	require.NoError(t, err)
	assert.Equal(t, engagementtracking.ReadingDefault, after.State)
}
