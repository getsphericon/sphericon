package external_test

import (
	"context"
	"net/http"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// integrationsManager is a token of the Workspace that reads and writes Integrations.
func integrationsManager(t *testing.T, env *testhelper.TestEnv, workspaceID int64) *externalapi.Client {
	t.Helper()
	return env.ExternalWithToken(t, env.ScopedBearerFor(t, workspaceID, apitokens.ScopeIntegrationsRead, apitokens.ScopeIntegrationsWrite))
}

// /api deletes an Integration for good (ADR 0049: it is discarded). The default one is refused
// with a 409 while live work uses it.
func TestExternalDefaultIntegrationInUseIsNotDeleted(t *testing.T) {
	env := testhelper.Setup(t)
	manager := env.ExternalScoped(t, apitokens.ScopeIntegrationsRead, apitokens.ScopeIntegrationsWrite)
	params := externalapi.IntegrationsDeleteParams{IntegrationID: entityIDString(fixtures.IntegrationAcmeDefaultID)}

	err := manager.IntegrationsDelete(t.Context(), params)

	busy := testhelper.ExternalRefusal(t, err, http.StatusConflict)
	assert.NotEmpty(t, busy.UsedBy)
	stored := env.Unscoped.Integration.GetX(t.Context(), fixtures.IntegrationAcmeDefaultID)
	assert.Nil(t, stored.DiscardedAt)
	assert.True(t, stored.IsDefault)
}

// A deleted default Integration gives up the default.
func TestExternalIntegrationsDelete(t *testing.T) {
	env := testhelper.Setup(t)
	manager := env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.UmbrellaID, apitokens.ScopeIntegrationsWrite))
	params := externalapi.IntegrationsDeleteParams{IntegrationID: entityIDString(fixtures.IntegrationUmbrellaDefaultID)}

	err := manager.IntegrationsDelete(t.Context(), params)

	require.NoError(t, err)
	stored := env.Unscoped.Integration.GetX(t.Context(), fixtures.IntegrationUmbrellaDefaultID)
	assert.NotNil(t, stored.DiscardedAt)
	assert.False(t, stored.IsDefault)
}

func TestExternalAnotherWorkspacesIntegrationIsNotDeleted(t *testing.T) {
	env := testhelper.Setup(t)
	manager := env.ExternalScoped(t, apitokens.ScopeIntegrationsRead, apitokens.ScopeIntegrationsWrite)
	params := externalapi.IntegrationsDeleteParams{IntegrationID: entityIDString(fixtures.IntegrationGlobexID)}

	err := manager.IntegrationsDelete(t.Context(), params)

	testhelper.ExternalRefusal(t, err, http.StatusNotFound)
	stored := env.Unscoped.Integration.GetX(t.Context(), fixtures.IntegrationGlobexID)
	assert.Nil(t, stored.DiscardedAt)
}

// A deleted Integration is still read by id.
func TestExternalDeletedIntegrationIsStillReadByID(t *testing.T) {
	env := testhelper.Setup(t)
	manager := env.ExternalScoped(t, apitokens.ScopeIntegrationsRead)
	params := externalapi.IntegrationsGetParams{IntegrationID: entityIDString(fixtures.IntegrationAcmeArchivedID)}

	deleted, err := manager.IntegrationsGet(t.Context(), params)

	require.NoError(t, err)
	assert.Equal(t, "Old relay (archived)", deleted.Response.Name)
	assert.False(t, deleted.Response.DiscardedAt.IsNull())
	assert.False(t, deleted.Response.IsDefault)
}

// A deleted Integration is read, never changed (ADR 0100): an edit and a new hook key answer 404.
func TestExternalIntegrationsDeletedOneIsReadOnly(t *testing.T) {
	env := testhelper.Setup(t)
	manager := env.ExternalScoped(t, apitokens.ScopeIntegrationsRead, apitokens.ScopeIntegrationsWrite)
	id := entityIDString(fixtures.IntegrationAcmeArchivedID)
	for name, change := range map[string]func(context.Context) error{
		"an edit": func(ctx context.Context) error {
			_, err := manager.IntegrationsUpdate(ctx, &externalapi.UpdateIntegrationInput{Name: externalapi.NewOptName("Renamed")},
				externalapi.IntegrationsUpdateParams{IntegrationID: id, IfMatch: testhelper.ETag(env.IntegrationRevision(ctx, t, testhelper.Key(id)))})
			return err
		},
		"a new hook key": func(ctx context.Context) error {
			_, err := manager.IntegrationKeyRotationsCreate(ctx, externalapi.IntegrationKeyRotationsCreateParams{IntegrationID: id})
			return err
		},
	} {
		t.Run(name, func(t *testing.T) {
			before := env.Unscoped.Integration.GetX(t.Context(), fixtures.IntegrationAcmeArchivedID)

			err := change(t.Context())

			testhelper.ExternalRefusal(t, err, http.StatusNotFound)
			after := env.Unscoped.Integration.GetX(t.Context(), fixtures.IntegrationAcmeArchivedID)
			assert.Equal(t, before.Name, after.Name)
			assert.Equal(t, before.IngestKey, after.IngestKey)
		})
	}
}

// usersOfRefusal are the (kind, id) pairs a delete refusal names.
func usersOfRefusal(t *testing.T, err error) []externalapi.UsedBy {
	t.Helper()
	return testhelper.ExternalRefusal(t, err, http.StatusConflict).UsedBy
}

func automationUsers(users []externalapi.UsedBy, id int64) []externalapi.UsedBy {
	return lo.Filter(users, func(u externalapi.UsedBy, _ int) bool {
		return u.Kind == externalapi.UsedByKindAutomation && u.ID == entityIDString(id)
	})
}

// An active Automation with an email step through an Integration uses it, so that Integration is
// refused a delete while it is live. Fixtures: the second email step of "Jobs emails then tag"
// sends through the Mailgun relay.
func TestExternalIntegrationDeleteIsRefusedWhileAnAutomationNamesIt(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeIntegrationsRead, apitokens.ScopeIntegrationsWrite)
	ctx := t.Context()
	del := func(id int64) error {
		return c.IntegrationsDelete(ctx, externalapi.IntegrationsDeleteParams{IntegrationID: entityIDString(id)})
	}

	users := usersOfRefusal(t, del(fixtures.IntegrationAcmeMailgunID))

	jobs := lo.Map(automationUsers(users, fixtures.AutomationJobsEmailsThenTagID), func(u externalapi.UsedBy, _ int) string { return u.Name })
	assert.Equal(t, []string{fixtures.AutomationJobsEmailsThenTagName}, jobs)
	assert.Empty(t, automationUsers(users, fixtures.AutomationJobsGreetingID), "its steps send through the default")
}

// An Automation whose every email step names another Integration is no user of the default one.
// Fixtures: Meridian's welcome names no Integration; its relay welcome names its relay in every step.
func TestExternalDefaultIntegrationIsNotUsedByAnAutomationThatNamesAnother(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.MeridianID, apitokens.ScopeIntegrationsRead, apitokens.ScopeIntegrationsWrite))

	err := c.IntegrationsDelete(t.Context(), externalapi.IntegrationsDeleteParams{IntegrationID: entityIDString(fixtures.IntegrationMeridianDefaultID)})
	users := usersOfRefusal(t, err)

	welcome := lo.Map(automationUsers(users, fixtures.AutomationMeridianWelcomeID), func(u externalapi.UsedBy, _ int) string { return u.Name })
	assert.Equal(t, []string{fixtures.AutomationMeridianWelcomeName}, welcome, "naming none, it uses the default")
	assert.Empty(t, automationUsers(users, fixtures.AutomationMeridianViaRelayID))
}
