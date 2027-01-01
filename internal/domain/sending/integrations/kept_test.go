package integrations_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/sending/integrations"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/messaging"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
)

// New work may name an Integration of the Workspace that is kept; an archived one leaves new
// work (ADR 0049), and one of another Workspace or none at all is not there.
func TestIntegrationKeptIsTrueOnlyForAKeptIntegrationOfTheWorkspace(t *testing.T) {
	env := testhelper.Setup(t)
	acme := scoped.New(env.DB, fixtures.AcmeID)

	for name, tc := range map[string]struct {
		id   int64
		want bool
	}{
		"kept":                  {fixtures.IntegrationAcmeMailgunID, true},
		"archived":              {fixtures.IntegrationAcmeArchivedID, false},
		"another workspace's":   {fixtures.IntegrationGlobexID, false},
		"no such Integration":   {999999, false},
		"kept but not default":  {fixtures.IntegrationAcmeSesID, true},
		"the Workspace default": {fixtures.IntegrationAcmeDefaultID, true},
	} {
		got, err := integrations.NewRoutes().Kept(t.Context(), acme, tc.id)
		require.NoError(t, err, name)
		assert.Equal(t, tc.want, got, name)
	}
}

func TestASendRequiresAnEnabledIntegrationOfItsWorkspace(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	routes := integrations.NewRoutes()
	other := scoped.New(env.DB, fixtures.GlobexID)
	id := int64(fixtures.IntegrationAcmeMailgunID)

	_, err := routes.ForSend(ctx, other, channels.Email, nil)
	require.ErrorIs(t, err, messaging.ErrNoProvider, "no default")
	_, err = routes.ForSend(ctx, other, channels.Email, &id)
	require.ErrorIs(t, err, messaging.ErrNoProvider, "another Workspace's Integration")

	disabled := int64(fixtures.IntegrationAcmeSesID)
	_, err = routes.ForSend(ctx, scoped.New(env.DB, fixtures.AcmeID), channels.Email, &disabled)
	require.ErrorIs(t, err, messaging.ErrNoProvider, "a disabled Integration")
}
