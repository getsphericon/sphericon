package eligibility_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/contacts/eligibility"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendingsource"
	"github.com/getsphericon/sphericon/internal/vocabulary/skipreason"
)

// The check reads the scoped Workspace only: another Workspace's Suppression never
// blocks, and a Workspace with no Suppression at all still gets a decision.
func TestCheckIsConfinedToTheScopedWorkspace(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()

	d, err := eligibility.New().Check(ctx, scoped.New(env.DB, fixtures.GlobexID), eligibility.CheckInput{Channel: channels.Email, Destination: fixtures.SuppressionGlobexDestination, Mode: eligibility.Marketing(sendingsource.Broadcasts())})
	require.NoError(t, err)
	assert.Equal(t, skipreason.Suppressed, d.Reason)

	d, err = eligibility.New().Check(ctx, scoped.New(env.DB, fixtures.AcmeID), eligibility.CheckInput{Channel: channels.Email, Destination: fixtures.SuppressionGlobexDestination, Mode: eligibility.Marketing(sendingsource.Broadcasts())})
	require.NoError(t, err)
	assert.Equal(t, skipreason.AddressNotVerified, d.Reason, "a Globex suppression does not reach Acme, where only the last layer holds the address back")

	d, err = eligibility.New().Check(ctx, scoped.New(env.DB, fixtures.HooliID), eligibility.CheckInput{Channel: channels.Email, Destination: "anyone@example.com", Mode: eligibility.Marketing(sendingsource.Broadcasts())})
	require.NoError(t, err)
	assert.True(t, d.Eligible, "a Workspace without Suppression rows is still decided")
}
