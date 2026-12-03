package outboundmessages_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// postalAddressMissing is whether the Workspace's marketing email lacks its postal address.
func postalAddressMissing(t *testing.T, env *testhelper.TestEnv, workspaceID int64) bool {
	t.Helper()
	s := env.DB.Scoped(workspaceID)
	ws, err := s.Workspace(t.Context())
	require.NoError(t, err)
	missing, err := testhelper.Module[*outboundmessages.Module](env).PostalAddressMissing(t.Context(), s, ws)
	require.NoError(t, err)
	return missing
}

// Fixtures: Acme has email Integrations; Lacuna sends SMS and Telegram only.
func TestOnlyAWorkspaceThatSendsEmailMissesItsPostalAddress(t *testing.T) {
	env := testhelper.Setup(t)
	withAddress := postalAddressMissing(t, env, fixtures.AcmeID)
	env.ClearPostalAddress(t, fixtures.AcmeID)
	env.ClearPostalAddress(t, fixtures.LacunaID)

	acme := postalAddressMissing(t, env, fixtures.AcmeID)
	lacuna := postalAddressMissing(t, env, fixtures.LacunaID)

	assert.False(t, withAddress)
	assert.True(t, acme, "its marketing email cannot be armed")
	assert.False(t, lacuna, "a Workspace that sends no email needs no address")
}
