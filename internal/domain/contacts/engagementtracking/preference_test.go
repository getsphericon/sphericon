package engagementtracking_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/contacts/engagementtracking"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/destinationproof"
	"github.com/getsphericon/sphericon/internal/kernel/linktarget"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
)

func TestPreferenceTrackingRequiresProofOnlyForGrant(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	s := scoped.New(env.DB, fixtures.AcmeID)
	tracking := testhelper.Module[*engagementtracking.Module](env)
	target := linktarget.Unsubscribe{WorkspaceID: fixtures.AcmeID, Channel: channels.Email, Destination: fixtures.ContactAliceEmail}

	// test writes: the Preference page refusal and proven grant are the transitions under test.
	require.NoError(t, tracking.RefuseFromPreference(ctx, s, target))
	consent, err := tracking.Of(ctx, s, target.Channel, target.Destination)
	require.NoError(t, err)
	assert.Equal(t, engagementtracking.ReadingDenied, consent.State)

	require.ErrorContains(t, tracking.GrantFromPreference(ctx, s, target, destinationproof.Proof{}), "a fresh link is required")
	proof := env.PreferenceProof(t, s, linktarget.Preference{WorkspaceID: target.WorkspaceID, Channel: target.Channel, Destination: target.Destination})
	require.NoError(t, tracking.GrantFromPreference(ctx, s, target, proof))
	consent, err = tracking.Of(ctx, s, target.Channel, target.Destination)
	require.NoError(t, err)
	assert.Equal(t, engagementtracking.ReadingGranted, consent.State)
}
