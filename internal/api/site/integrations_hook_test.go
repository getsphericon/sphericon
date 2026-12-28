package site_test

import (
	"context"
	"net/http"
	"testing"

	"github.com/samber/lo"

	providerexec "github.com/getsphericon/integrations"
	integrationv1 "github.com/getsphericon/integrations/gen/integration/v1"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// senderOfAccount is the one sender that sends through the account.
func senderOfAccount(ctx context.Context, t *testing.T, c *siteapi.Client, workspace, account siteapi.EntityID) siteapi.SiteIntegrationResource {
	t.Helper()
	rows, err := c.SiteIntegrationsList(ctx, siteapi.SiteIntegrationsListParams{WorkspaceID: workspace})
	require.NoError(t, err)
	row, ok := lo.Find(rows, func(r siteapi.SiteIntegrationResource) bool {
		cfg, isGeneric := r.Config.OneOf.GetSiteGenericConfig()
		return isGeneric && cfg.ConnectionID.Or("") == account
	})
	require.True(t, ok)
	return row
}

// A Provider that takes one sender per account and identifies its account by a field is one account
// for the whole Instance: a second Workspace cannot authorize the same one (ADR 0319).
func TestSiteAccountOfAOneSenderProviderIsClaimedOnce(t *testing.T) {
	executor, _ := testhelper.FixtureHookedExecutor(t, true)
	env := testhelper.Setup(t, testhelper.WithProviderExecutor(executor))
	owner := env.SiteActor(t, fixtures.OwnerJohnEmail)
	other := env.SiteActor(t, fixtures.OwnerJaneEmail)
	create := func(c *siteapi.Client, workspace int64, key string) error {
		// test writes: authorizing the account is the operation under test.
		_, err := c.SiteConnectionsCreate(t.Context(), &siteapi.SiteCreateConnectionInput{
			Name: "Hooked", ProviderID: testhelper.FixtureHookedProviderID, Authorization: siteapi.ConnectionSettings{"apiKey": key},
			Sender: firstSenderOf(testhelper.FixtureHookedProviderID, siteapi.IntegrationChannelEmail, siteapi.SiteSenderValues{"username": "claimed_" + key + "@example.com"}),
		}, siteapi.SiteConnectionsCreateParams{WorkspaceID: testhelper.EID[siteapi.EntityID](workspace)})
		return err
	}

	require.NoError(t, create(owner, fixtures.AcmeID, "shared-account"))

	refusal := testhelper.SiteRefusal(t, create(other, fixtures.GlobexID, "shared-account"), http.StatusConflict)
	assert.Contains(t, map[string]string(refusal.Fields), "authorization.apiKey")
	testhelper.SiteRefusal(t, create(owner, fixtures.AcmeID, "shared-account"), http.StatusConflict)
	require.NoError(t, create(other, fixtures.GlobexID, "another-account"), "another account is free")
}

// Enabling, disabling and regenerating the key of a sender register and release its hook URL at the
// Provider through the one hook operation, and the app keeps the secret it generated.
func TestSiteSenderHookFollowsTheSender(t *testing.T) {
	executor, hooks := testhelper.FixtureHookedExecutor(t, true)
	env := testhelper.Setup(t, testhelper.WithProviderExecutor(executor))
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()
	workspace := testhelper.EID[siteapi.EntityID](fixtures.AcmeID)

	register, release := integrationv1.HookAction_HOOK_ACTION_REGISTER, integrationv1.HookAction_HOOK_ACTION_RELEASE

	// test writes: creating the account with its first, enabled sender registers its hook at the Provider.
	created, err := c.SiteConnectionsCreate(ctx, &siteapi.SiteCreateConnectionInput{
		Name: "Hooked", ProviderID: testhelper.FixtureHookedProviderID, Authorization: siteapi.ConnectionSettings{"apiKey": "hooked-key"},
		Sender: firstSenderOf(testhelper.FixtureHookedProviderID, siteapi.IntegrationChannelEmail, siteapi.SiteSenderValues{"username": "acme_sms@example.com"}),
	}, siteapi.SiteConnectionsCreateParams{WorkspaceID: workspace})
	require.NoError(t, err)
	row := senderOfAccount(t.Context(), t, c, workspace, created.ID)
	received := hooks.Received()
	require.NotEmpty(t, received)
	secret := received[0].Secret
	assert.NotEmpty(t, secret, "the app generates the secret the Provider sends back")
	call := func(action integrationv1.HookAction, url string, discard bool) testhelper.FixtureHookCall {
		return testhelper.FixtureHookCall{Action: action, Capability: integrationv1.Capability_CAPABILITY_EMAIL_SEND, URL: url, Secret: secret, APIKey: "hooked-key", Username: "acme_sms@example.com", Discard: discard}
	}
	// the first connect clears what was pending
	expected := make([]testhelper.FixtureHookCall, 0, 4)
	expected = append(expected, call(register, row.HookURL, true))
	assert.Equal(t, expected, received)

	status, err := c.SiteIntegrationsInspectHook(ctx, siteapi.SiteIntegrationsInspectHookParams{WorkspaceID: workspace, IntegrationID: row.ID})
	require.NoError(t, err)
	assert.Equal(t, siteapi.HookOwnershipOwned, status.Ownership)

	// test writes: regenerating the key moves the hook and keeps the secret.
	regenerated, err := rotateIntegrationKey(ctx, t, c, siteapi.SiteIntegrationsCreateKeyRotationParams{WorkspaceID: workspace, IntegrationID: row.ID})
	require.NoError(t, err)
	expected = append(expected, call(register, regenerated.HookURL, false))
	assert.Equal(t, expected, hooks.Received())

	update := func(enabled bool) {
		t.Helper()
		// test writes: the enabled flag is the operation under test.
		_, err := c.SiteIntegrationsUpdate(ctx, &siteapi.SiteUpdateIntegrationInput{Enabled: siteapi.NewOptBool(enabled)},
			siteapi.SiteIntegrationsUpdateParams{WorkspaceID: workspace, IntegrationID: row.ID})
		require.NoError(t, err)
	}
	update(false)
	// a release carries no secret
	released := call(release, regenerated.HookURL, false)
	released.Secret = ""
	expected = append(expected, released)
	assert.Equal(t, expected, hooks.Received())

	update(true)
	// enabling again keeps what is pending
	expected = append(expected, call(register, regenerated.HookURL, false))
	assert.Equal(t, expected, hooks.Received())
	status, err = c.SiteIntegrationsInspectHook(ctx, siteapi.SiteIntegrationsInspectHookParams{WorkspaceID: workspace, IntegrationID: row.ID})
	require.NoError(t, err)
	assert.Equal(t, siteapi.HookOwnershipOwned, status.Ownership)
}

// withoutSecret blanks the secret the app generated, which a test cannot know.
func withoutSecret(calls []testhelper.FixtureHookCall) []testhelper.FixtureHookCall {
	for i := range calls {
		calls[i].Secret = ""
	}
	return calls
}

func TestSiteSMSSenderCallbackGoesThroughTheHookOperation(t *testing.T) {
	executor, hooks := testhelper.FixtureSMSHookExecutor(t, true)
	env := testhelper.Setup(t, testhelper.WithProviderExecutor(executor))
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()
	workspace := testhelper.EID[siteapi.EntityID](fixtures.AcmeID)
	// test writes: creating the account with its first, enabled SMS sender registers its callback at the Provider.
	created, err := c.SiteConnectionsCreate(ctx, &siteapi.SiteCreateConnectionInput{
		Name: "SMS hook", ProviderID: testhelper.FixtureSMSHookProviderID, Authorization: siteapi.ConnectionSettings{"apiKey": "sms-key"},
		Sender: firstSenderOf(testhelper.FixtureSMSHookProviderID, siteapi.IntegrationChannelSMS, siteapi.SiteSenderValues{"from": "NUMBER1"}),
	}, siteapi.SiteConnectionsCreateParams{WorkspaceID: workspace})
	require.NoError(t, err)
	row := senderOfAccount(t.Context(), t, c, workspace, created.ID)
	state := callbackSetupOf(t, &row)
	assert.Equal(t, siteapi.CallbackSetupRegistered, state)
	assert.Equal(t, []testhelper.FixtureHookCall{{
		Action: integrationv1.HookAction_HOOK_ACTION_REGISTER, Capability: integrationv1.Capability_CAPABILITY_SMS_SEND,
		URL: row.HookURL, APIKey: "sms-key", Username: "NUMBER1",
	}}, withoutSecret(hooks.Received()))

	toggle := func(enabled bool) {
		t.Helper()
		// test writes: the enabled flag is the operation under test.
		_, err := c.SiteIntegrationsUpdate(ctx, &siteapi.SiteUpdateIntegrationInput{Enabled: siteapi.NewOptBool(enabled)},
			siteapi.SiteIntegrationsUpdateParams{WorkspaceID: workspace, IntegrationID: row.ID})
		require.NoError(t, err)
	}
	toggle(false)
	toggle(true)
	for _, call := range hooks.Received() {
		assert.Equal(t, integrationv1.Capability_CAPABILITY_SMS_SEND, call.Capability, "every hook call of the sender is for its Capability")
	}

	// test writes: a new key moves the callback through the same operation.
	moved, err := rotateIntegrationKey(ctx, t, c, siteapi.SiteIntegrationsCreateKeyRotationParams{WorkspaceID: workspace, IntegrationID: row.ID})
	require.NoError(t, err)
	last := hooks.Received()[len(hooks.Received())-1]
	assert.Equal(t, integrationv1.HookAction_HOOK_ACTION_REGISTER, last.Action)
	assert.Equal(t, moved.HookURL, last.URL)
}

// A Provider that set the callback and whose answer was lost, the read after it too, leaves the sender
// manual. The repair finds the address set and records it, so the next Key rotation moves it.
func TestSiteHookRepairRecordsACallbackWhoseAnswerWasLost(t *testing.T) {
	executor, hooks := testhelper.FixtureSMSHookExecutor(t, false)
	env := testhelper.Setup(t, testhelper.WithProviderExecutor(executor))
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx, workspace := t.Context(), testhelper.EID[siteapi.EntityID](fixtures.AcmeID)
	hooks.LoseNextReply()
	// test writes: connecting the sender is the write whose answer is lost.
	created, err := c.SiteConnectionsCreate(ctx, &siteapi.SiteCreateConnectionInput{
		Name: "Lost answer", ProviderID: testhelper.FixtureSMSHookProviderID, Authorization: siteapi.ConnectionSettings{"apiKey": "lost-answer"},
		Sender: firstSenderOf(testhelper.FixtureSMSHookProviderID, siteapi.IntegrationChannelSMS, siteapi.SiteSenderValues{"from": "NUMBER1"}),
	}, siteapi.SiteConnectionsCreateParams{WorkspaceID: workspace})
	require.NoError(t, err)
	unconfirmed := senderOfAccount(ctx, t, c, workspace, created.ID)
	before := callbackSetupOf(t, &unconfirmed)
	require.Equal(t, siteapi.CallbackSetupManual, before)

	// test writes: the repair is the operation under test.
	repaired, err := c.SiteIntegrationsConfigureHook(ctx, &siteapi.HookActionInput{Action: siteapi.HookActionInputActionRegister},
		siteapi.SiteIntegrationsConfigureHookParams{WorkspaceID: workspace, IntegrationID: unconfirmed.ID})
	require.NoError(t, err)
	assert.Equal(t, siteapi.HookOwnershipOwned, repaired.Ownership)
	recorded := senderOfAccount(ctx, t, c, workspace, created.ID)
	afterRepair := callbackSetupOf(t, &recorded)
	assert.Equal(t, siteapi.CallbackSetupRegistered, afterRepair)

	moved, err := rotateIntegrationKey(ctx, t, c, siteapi.SiteIntegrationsCreateKeyRotationParams{WorkspaceID: workspace, IntegrationID: unconfirmed.ID})
	require.NoError(t, err)
	assert.Equal(t, moved.HookURL, hooks.URL("lost-answer", "NUMBER1"))

	// A route that took the number since is recorded as well.
	hooks.HoldURL("lost-answer", "NUMBER1", "https://foreign.example/callback")
	// test writes: the repair is the operation under test.
	taken, err := c.SiteIntegrationsConfigureHook(ctx, &siteapi.HookActionInput{Action: siteapi.HookActionInputActionRegister},
		siteapi.SiteIntegrationsConfigureHookParams{WorkspaceID: workspace, IntegrationID: unconfirmed.ID})
	require.NoError(t, err)
	assert.Equal(t, siteapi.HookOwnershipHeld, taken.Ownership)
	lost := senderOfAccount(ctx, t, c, workspace, created.ID)
	afterLoss := callbackSetupOf(t, &lost)
	assert.Equal(t, siteapi.CallbackSetupManual, afterLoss)
}

func TestSiteHookRepairsOnlyAFreeEndpoint(t *testing.T) {
	for _, transport := range []string{"embedded", "remote"} {
		t.Run(transport, func(t *testing.T) {
			t.Run("account endpoint", func(t *testing.T) {
				executor, hooks := testhelper.FixtureHookedExecutor(t, transport == "remote")
				testSiteHookOwnership(t, executor, hooks, testhelper.FixtureHookedProviderID, siteapi.IntegrationChannelEmail, "username", "sender@example.com")
			})
			t.Run("sender endpoint", func(t *testing.T) {
				executor, hooks := testhelper.FixtureSMSHookExecutor(t, transport == "remote")
				testSiteHookOwnership(t, executor, hooks, testhelper.FixtureSMSHookProviderID, siteapi.IntegrationChannelSMS, "from", "NUMBER1")
			})
		})
	}
}

func testSiteHookOwnership(t *testing.T, executor providerexec.Executor, hooks *testhelper.FixtureHookRecorder, provider string, channel siteapi.IntegrationChannel, field, sender string) {
	t.Helper()
	env := testhelper.Setup(t, testhelper.WithProviderExecutor(executor))
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx, workspace := t.Context(), testhelper.EID[siteapi.EntityID](fixtures.AcmeID)
	const account = "hook-ownership"
	// test writes: verify that provisioning claims the sender callback.
	created, err := c.SiteConnectionsCreate(ctx, &siteapi.SiteCreateConnectionInput{
		Name: "Hook ownership", ProviderID: provider, Authorization: siteapi.ConnectionSettings{"apiKey": account},
		Sender: firstSenderOf(provider, channel, siteapi.SiteSenderValues{field: sender}),
	}, siteapi.SiteConnectionsCreateParams{WorkspaceID: workspace})
	require.NoError(t, err)
	row := senderOfAccount(ctx, t, c, workspace, created.ID)
	target := sender
	if channel == siteapi.IntegrationChannelEmail {
		target = ""
	}
	check := func(want siteapi.HookOwnership) {
		t.Helper()
		got, err := c.SiteIntegrationsInspectHook(ctx, siteapi.SiteIntegrationsInspectHookParams{WorkspaceID: workspace, IntegrationID: row.ID})
		require.NoError(t, err)
		assert.Equal(t, want, got.Ownership)
	}
	change := func(action siteapi.HookActionInputAction, want siteapi.HookOwnership) {
		t.Helper()
		// test writes: check ownership after explicit registration or release.
		got, err := c.SiteIntegrationsConfigureHook(ctx, &siteapi.HookActionInput{Action: action},
			siteapi.SiteIntegrationsConfigureHookParams{WorkspaceID: workspace, IntegrationID: row.ID})
		require.NoError(t, err)
		assert.Equal(t, want, got.Ownership)
	}
	check(siteapi.HookOwnershipOwned)
	hooks.HoldURL(account, target, "https://foreign.example/callback")
	check(siteapi.HookOwnershipHeld)
	change(siteapi.HookActionInputActionRegister, siteapi.HookOwnershipHeld)
	change(siteapi.HookActionInputActionRelease, siteapi.HookOwnershipHeld)
	check(siteapi.HookOwnershipHeld)
	hooks.HoldURL(account, target, "")
	check(siteapi.HookOwnershipFree)
	hooks.LoseNextReply()
	change(siteapi.HookActionInputActionRegister, siteapi.HookOwnershipUnknown)
	check(siteapi.HookOwnershipOwned)
	change(siteapi.HookActionInputActionRegister, siteapi.HookOwnershipOwned)
	change(siteapi.HookActionInputActionRelease, siteapi.HookOwnershipFree)
	check(siteapi.HookOwnershipFree)
}

// rotateIntegrationKey rotates an Integration's hook key and answers the Integration under its new key.
func rotateIntegrationKey(ctx context.Context, t *testing.T, c *siteapi.Client, params siteapi.SiteIntegrationsCreateKeyRotationParams) (*siteapi.SiteIntegrationResource, error) {
	t.Helper()
	// test writes: the rotation is what every caller of this helper checks
	rotation, err := c.SiteIntegrationsCreateKeyRotation(ctx, params)
	if err != nil {
		return nil, err
	}
	return &rotation.Integration, nil
}
