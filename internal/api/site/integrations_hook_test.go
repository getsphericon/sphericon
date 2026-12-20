package site_test

import (
	"net/http"
	"testing"

	integrationv1 "github.com/getsphericon/integrations/gen/integration/v1"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

func hookedSender(connection siteapi.EntityId, username string) siteapi.SiteCreateIntegrationConfigInput {
	return siteapi.SiteCreateIntegrationConfigInput{OneOf: siteapi.NewSiteGenericConfigInputSiteCreateIntegrationConfigInputSum(
		siteapi.SiteGenericConfigInput{
			ProviderId: testhelper.FixtureHookedProviderID, ConnectionId: siteapi.NewOptEntityId(connection),
			Channel: siteapi.IntegrationChannelEmail, Values: siteapi.SiteSenderValues{"username": username},
		},
	)}
}

// A Provider that takes one sender per account and identifies its account by a field is one account
// for the whole Instance: a second Workspace cannot authorize the same one (ADR 0319).
func TestSiteAccountOfAOneSenderProviderIsClaimedOnce(t *testing.T) {
	executor, _ := testhelper.FixtureHookedExecutor(t)
	env := testhelper.Setup(t, testhelper.WithProviderExecutor(executor))
	owner := env.SiteActor(t, fixtures.OwnerJohnEmail)
	other := env.SiteActor(t, fixtures.OwnerJaneEmail)
	create := func(c *siteapi.Client, workspace int64, key string) error {
		// test writes: authorizing the account is the operation under test.
		_, err := c.SiteConnectionsCreate(t.Context(), &siteapi.SiteCreateConnectionInput{
			Name: "Hooked", ProviderId: testhelper.FixtureHookedProviderID, Authorization: siteapi.ConnectionSettings{"apiKey": key},
		}, siteapi.SiteConnectionsCreateParams{WorkspaceId: testhelper.EID[siteapi.EntityId](workspace)})
		return err
	}

	require.NoError(t, create(owner, fixtures.AcmeID, "shared-account"))

	refusal := testhelper.SiteRefusal(t, create(other, fixtures.GlobexID, "shared-account"), http.StatusConflict)
	assert.Contains(t, testhelper.FieldDetails(refusal.Errors), "/authorization/apiKey")
	testhelper.SiteRefusal(t, create(owner, fixtures.AcmeID, "shared-account"), http.StatusConflict)
	require.NoError(t, create(other, fixtures.GlobexID, "another-account"), "another account is free")
}

// Enabling, disabling and regenerating the key of a sender register and release its hook URL at the
// Provider through the one hook operation, and the app keeps the secret it generated.
func TestSiteSenderHookFollowsTheSender(t *testing.T) {
	executor, hooks := testhelper.FixtureHookedExecutor(t)
	env := testhelper.Setup(t, testhelper.WithProviderExecutor(executor))
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()
	workspace := testhelper.EID[siteapi.EntityId](fixtures.AcmeID)
	connection := siteEmailAccount(t, c, workspace, testhelper.FixtureHookedProviderID, siteapi.ConnectionSettings{"apiKey": "hooked-key"})

	register, release := integrationv1.HookAction_HOOK_ACTION_REGISTER, integrationv1.HookAction_HOOK_ACTION_RELEASE

	// test writes: creating an enabled sender registers its hook at the Provider.
	row, err := c.SiteIntegrationsCreate(ctx, &siteapi.SiteCreateIntegrationInput{Config: hookedSender(connection, "acme_sms")},
		siteapi.SiteIntegrationsCreateParams{WorkspaceId: workspace})
	require.NoError(t, err)
	received := hooks.Received()
	require.NotEmpty(t, received)
	secret := received[0].Secret
	assert.NotEmpty(t, secret, "the app generates the secret the Provider sends back")
	call := func(action integrationv1.HookAction, url string, discard bool) testhelper.FixtureHookCall {
		return testhelper.FixtureHookCall{Action: action, URL: url, Secret: secret, APIKey: "hooked-key", Username: "acme_sms", Discard: discard}
	}
	// the first connect clears what was pending
	expected := []testhelper.FixtureHookCall{call(register, row.HookUrl, true)}
	assert.Equal(t, expected, received)

	// test writes: a second sender on an account that takes one is refused.
	_, err = c.SiteIntegrationsCreate(ctx, &siteapi.SiteCreateIntegrationInput{Config: hookedSender(connection, "acme_sms_2")},
		siteapi.SiteIntegrationsCreateParams{WorkspaceId: workspace})
	testhelper.SiteRefusal(t, err, http.StatusBadRequest)

	// test writes: regenerating the key moves the hook and keeps the secret.
	regenerated, err := c.SiteIntegrationsRegenerateKey(ctx, siteapi.SiteIntegrationsRegenerateKeyParams{WorkspaceId: workspace, ID: row.ID})
	require.NoError(t, err)
	expected = append(expected, call(register, regenerated.HookUrl, false))
	assert.Equal(t, expected, hooks.Received())

	update := func(enabled bool) {
		t.Helper()
		// test writes: the enabled flag is the operation under test.
		_, err := c.SiteIntegrationsUpdate(ctx, &siteapi.SiteUpdateIntegrationInput{Enabled: siteapi.NewOptBool(enabled)},
			siteapi.SiteIntegrationsUpdateParams{WorkspaceId: workspace, ID: row.ID})
		require.NoError(t, err)
	}
	update(false)
	// a release carries no secret
	released := call(release, regenerated.HookUrl, false)
	released.Secret = ""
	expected = append(expected, released)
	assert.Equal(t, expected, hooks.Received())

	update(true)
	// enabling again keeps what is pending
	expected = append(expected, call(register, regenerated.HookUrl, false))
	assert.Equal(t, expected, hooks.Received())
}
