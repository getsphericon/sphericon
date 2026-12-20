package site_test

import (
	"context"
	"net/http"
	"testing"

	"github.com/samber/lo"

	integrationv1 "github.com/getsphericon/integrations/gen/integration/v1"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// senderOfAccount is the one sender that sends through the account.
func senderOfAccount(ctx context.Context, t *testing.T, c *siteapi.Client, workspace, account siteapi.EntityId) siteapi.SiteIntegrationResource {
	t.Helper()
	rows, err := c.SiteIntegrationsList(ctx, siteapi.SiteIntegrationsListParams{WorkspaceId: workspace})
	require.NoError(t, err)
	row, ok := lo.Find(rows, func(r siteapi.SiteIntegrationResource) bool {
		cfg, isGeneric := r.Config.OneOf.GetSiteGenericConfig()
		return isGeneric && cfg.ConnectionId.Or("") == account
	})
	require.True(t, ok)
	return row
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
			Sender: firstSenderOf(testhelper.FixtureHookedProviderID, siteapi.IntegrationChannelEmail, siteapi.SiteSenderValues{"username": "claimed_" + key}),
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

	register, release := integrationv1.HookAction_HOOK_ACTION_REGISTER, integrationv1.HookAction_HOOK_ACTION_RELEASE

	// test writes: creating the account with its first, enabled sender registers its hook at the Provider.
	created, err := c.SiteConnectionsCreate(ctx, &siteapi.SiteCreateConnectionInput{
		Name: "Hooked", ProviderId: testhelper.FixtureHookedProviderID, Authorization: siteapi.ConnectionSettings{"apiKey": "hooked-key"},
		Sender: firstSenderOf(testhelper.FixtureHookedProviderID, siteapi.IntegrationChannelEmail, siteapi.SiteSenderValues{"username": "acme_sms"}),
	}, siteapi.SiteConnectionsCreateParams{WorkspaceId: workspace})
	require.NoError(t, err)
	row := senderOfAccount(t.Context(), t, c, workspace, created.ID)
	received := hooks.Received()
	require.NotEmpty(t, received)
	secret := received[0].Secret
	assert.NotEmpty(t, secret, "the app generates the secret the Provider sends back")
	call := func(action integrationv1.HookAction, url string, discard bool) testhelper.FixtureHookCall {
		return testhelper.FixtureHookCall{Action: action, Capability: integrationv1.Capability_CAPABILITY_EMAIL_SEND, URL: url, Secret: secret, APIKey: "hooked-key", Username: "acme_sms", Discard: discard}
	}
	// the first connect clears what was pending
	expected := make([]testhelper.FixtureHookCall, 0, 4)
	expected = append(expected, call(register, row.HookUrl, true))
	assert.Equal(t, expected, received)

	// test writes: regenerating the key moves the hook and keeps the secret.
	regenerated, err := c.SiteIntegrationsRegenerateKey(ctx, siteapi.SiteIntegrationsRegenerateKeyParams{WorkspaceId: workspace, IntegrationId: row.ID})
	require.NoError(t, err)
	expected = append(expected, call(register, regenerated.HookUrl, false))
	assert.Equal(t, expected, hooks.Received())

	update := func(enabled bool) {
		t.Helper()
		// test writes: the enabled flag is the operation under test.
		_, err := c.SiteIntegrationsUpdate(ctx, &siteapi.SiteUpdateIntegrationInput{Enabled: siteapi.NewOptBool(enabled)},
			siteapi.SiteIntegrationsUpdateParams{WorkspaceId: workspace, IntegrationId: row.ID})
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

// An SMS sender of a Provider that sets up callbacks is registered through the one hook operation, not
// through a callback operation of its own (ADR 0319): creating it asks the Provider to register its hook
// URL for the SMS Capability, and the Provider is asked nothing of the old operation.
// withoutSecret blanks the secret the app generated, which a test cannot know.
func withoutSecret(calls []testhelper.FixtureHookCall) []testhelper.FixtureHookCall {
	for i := range calls {
		calls[i].Secret = ""
	}
	return calls
}

func TestSiteSMSSenderCallbackGoesThroughTheHookOperation(t *testing.T) {
	executor, hooks, legacy := testhelper.FixtureSMSHookExecutor(t)
	env := testhelper.Setup(t, testhelper.WithProviderExecutor(executor))
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()
	workspace := testhelper.EID[siteapi.EntityId](fixtures.AcmeID)
	// test writes: creating the account with its first, enabled SMS sender registers its callback at the Provider.
	created, err := c.SiteConnectionsCreate(ctx, &siteapi.SiteCreateConnectionInput{
		Name: "SMS hook", ProviderId: testhelper.FixtureSMSHookProviderID, Authorization: siteapi.ConnectionSettings{"apiKey": "sms-key"},
		Sender: firstSenderOf(testhelper.FixtureSMSHookProviderID, siteapi.IntegrationChannelSMS, siteapi.SiteSenderValues{"from": "NUMBER1"}),
	}, siteapi.SiteConnectionsCreateParams{WorkspaceId: workspace})
	require.NoError(t, err)
	row := senderOfAccount(t.Context(), t, c, workspace, created.ID)
	state := callbackSetupOf(t, &row)
	assert.Equal(t, siteapi.CallbackSetupRegistered, state)
	assert.Equal(t, []testhelper.FixtureHookCall{{
		Action: integrationv1.HookAction_HOOK_ACTION_REGISTER, Capability: integrationv1.Capability_CAPABILITY_SMS_SEND,
		URL: row.HookUrl, APIKey: "sms-key", Username: "NUMBER1",
	}}, withoutSecret(hooks.Received()))

	toggle := func(enabled bool) {
		t.Helper()
		// test writes: the enabled flag is the operation under test.
		_, err := c.SiteIntegrationsUpdate(ctx, &siteapi.SiteUpdateIntegrationInput{Enabled: siteapi.NewOptBool(enabled)},
			siteapi.SiteIntegrationsUpdateParams{WorkspaceId: workspace, IntegrationId: row.ID})
		require.NoError(t, err)
	}
	toggle(false)
	toggle(true)
	for _, call := range hooks.Received() {
		assert.Equal(t, integrationv1.Capability_CAPABILITY_SMS_SEND, call.Capability, "every hook call of the sender is for its Capability")
	}

	// test writes: a new key moves the callback through the same operation.
	moved, err := c.SiteIntegrationsRegenerateKey(ctx, siteapi.SiteIntegrationsRegenerateKeyParams{WorkspaceId: workspace, IntegrationId: row.ID})
	require.NoError(t, err)
	last := hooks.Received()[len(hooks.Received())-1]
	assert.Equal(t, integrationv1.HookAction_HOOK_ACTION_REGISTER, last.Action)
	assert.Equal(t, moved.HookUrl, last.URL)
	assert.Zero(t, legacy.Load(), "the Provider is never asked through the callback operation of its own")
}
