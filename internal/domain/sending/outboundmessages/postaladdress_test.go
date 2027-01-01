package outboundmessages_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// postalAddressMissing is whether the Workspace's marketing email lacks its postal address.
func postalAddressMissing(t *testing.T, env *testhelper.TestEnv, workspaceID int64) bool {
	t.Helper()
	s := scoped.New(env.DB, workspaceID)
	ws, err := s.Workspace(t.Context())
	require.NoError(t, err)
	missing, err := testhelper.Module[*outboundmessages.Module](env).PostalAddressMissing(t.Context(), s, ws)
	require.NoError(t, err)
	return missing
}

// Fixtures: Acme and Postless have email Integrations, Acme an address and Postless none; Sandbox has
// no Integration and no address.
func TestOnlyAWorkspaceThatSendsEmailMissesItsPostalAddress(t *testing.T) {
	env := testhelper.Setup(t)

	withAddress := postalAddressMissing(t, env, fixtures.AcmeID)
	postless := postalAddressMissing(t, env, fixtures.PostlessID)
	sandbox := postalAddressMissing(t, env, fixtures.SandboxID)

	assert.False(t, withAddress)
	assert.True(t, postless, "its marketing email cannot be armed")
	assert.False(t, sandbox, "a Workspace that sends no email needs no address")
}
