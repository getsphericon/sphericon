package integrations_test

import (
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/sending/inbound"
	"github.com/getsphericon/sphericon/internal/domain/sending/integrations"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/origin"
	"github.com/getsphericon/sphericon/internal/kernel/pagination"
	"github.com/getsphericon/sphericon/internal/kernel/paths"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/holdreason"
	"github.com/getsphericon/sphericon/internal/vocabulary/inboundadapter"
	"github.com/getsphericon/sphericon/internal/vocabulary/providers"
)

// An Integration is read with its config and Inbound adapter without a secret, the hook URL its provider
// posts to: what every surface shows of it. Its Provider limit is its Connection's.
func TestViewShowsTheIntegrationWithoutASecret(t *testing.T) {
	env := testhelper.Setup(t)

	v, err := testhelper.Module[*integrations.Module](env).View(t.Context(), scoped.New(env.DB, fixtures.AcmeID), fixtures.IntegrationAcmeSesID)

	require.NoError(t, err)
	assert.Equal(t, int64(fixtures.IntegrationAcmeSesID), v.Row.ID)
	require.NotNil(t, v.Config.Generic)
	assert.Equal(t, providers.ID("ses"), v.Config.Generic.ProviderID)
	assert.Equal(t, map[string]string{"from": "hello@codebasics.dev"}, v.Config.Generic.Values, "the sender shows its settings, the credentials stay with the Connection")
	assert.Equal(t, "hello@codebasics.dev", v.Config.Generic.Address, "a sender is shown by the field its use schema names")
	assert.Equal(t, paths.HookEndpoint.Link("omik_test_integrationacmeses").On(origin.Origin(env.AppURL)), v.HookURL)
	require.NotNil(t, v.Inbound, "the SES Integration reads its callbacks with an SES adapter")
	assert.Equal(t, inbound.Settings{Adapter: inboundadapter.Adapter("sns"), Values: map[string]string{"topic": "arn:aws:sns:eu-west-1:123456789012:acme-ses-events"}}, v.Inbound.Settings)
	assert.Empty(t, v.Inbound.SecretsRetiring)
}

func TestViewOfAnotherWorkspacesIntegrationIsNotFound(t *testing.T) {
	env := testhelper.Setup(t)

	_, err := testhelper.Module[*integrations.Module](env).View(t.Context(), scoped.New(env.DB, fixtures.GlobexID), fixtures.IntegrationAcmeSesID)

	require.ErrorIs(t, err, integrations.ErrNotFound)
}

// The list reads each Integration's view.
func TestListAndAllShowEveryIntegrationAsItsView(t *testing.T) {
	env := testhelper.Setup(t)
	s := scoped.New(env.DB, fixtures.AcmeID)

	all, err := testhelper.Module[*integrations.Module](env).All(t.Context(), s)
	require.NoError(t, err)
	page, err := testhelper.Module[*integrations.Module](env).List(t.Context(), s, pagination.Params{Page: 1, PageSize: 100})
	require.NoError(t, err)

	byID := lo.KeyBy(all, func(v integrations.View) int64 { return v.Row.ID })
	require.Contains(t, byID, int64(fixtures.IntegrationAcmeDefaultID))
	smtp := byID[fixtures.IntegrationAcmeDefaultID]
	assert.Equal(t, "hello@codebasics.dev", smtp.Config.Generic.Address)
	assert.Equal(t, paths.HookEndpoint.Link("omik_test_integrationacmedefault").On(origin.Origin(env.AppURL)), smtp.HookURL)
	assert.Equal(t, ids(all), ids(page.Items), "both lists show the same Integrations")
	assert.Equal(t, hooks(all), hooks(page.Items))
}

func ids(views []integrations.View) []int64 {
	return lo.Map(views, func(v integrations.View, _ int) int64 { return v.Row.ID })
}

func hooks(views []integrations.View) []string {
	return lo.Map(views, func(v integrations.View, _ int) string { return v.HookURL })
}

// An Integration says why its Connection holds it, with no reading of its own (ADR 0327).
func TestViewShowsWhyTheConnectionHoldsTheIntegration(t *testing.T) {
	env := testhelper.Setup(t)
	m := testhelper.Module[*integrations.Module](env)

	held, err := m.View(t.Context(), scoped.New(env.DB, fixtures.MeridianID), fixtures.IntegrationMeridianStoppedID)
	require.NoError(t, err)
	free, err := m.View(t.Context(), scoped.New(env.DB, fixtures.AcmeID), fixtures.IntegrationAcmeDefaultID)
	require.NoError(t, err)

	assert.Equal(t, holdreason.ProviderStopped, held.ConnectionHold)
	assert.Empty(t, free.ConnectionHold)
}
