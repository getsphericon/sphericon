package site_test

import (
	"context"
	"net/http"
	"testing"

	"github.com/brianvoe/gofakeit/v7"
	providerexec "github.com/getsphericon/integrations"
	integrationv1 "github.com/getsphericon/integrations/gen/integration/v1"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/config"
	"github.com/getsphericon/sphericon/ent/connection"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/messaging"
	"github.com/getsphericon/sphericon/internal/kernel/origin"
	"github.com/getsphericon/sphericon/internal/kernel/paths"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// A Provider that takes one sender per account and identifies its account by a field is one account
// for the whole Instance: neither its own Workspace nor another can authorize it again (ADR 0319).
func TestSiteAccountOfAOneSenderProviderIsClaimedOnce(t *testing.T) {
	for email, workspaceID := range map[string]int64{fixtures.CourierOwnerEmail: fixtures.CourierID, fixtures.PapermillOwnerEmail: fixtures.PapermillID} {
		t.Run(email, func(t *testing.T) {
			executor, _ := testhelper.FixtureHookedExecutor(t, true)
			env := testhelper.Setup(t, testhelper.WithProviderExecutor(executor))
			owner := env.SiteActor(t, email)
			params := siteapi.SiteConnectionsCreateParams{WorkspaceID: eid(workspaceID)}
			sender := firstSenderOf(testhelper.FixtureHookedProviderID, siteapi.IntegrationChannelEmail, siteapi.SiteSenderValues{"username": "claimed@example.com"})
			form := fakeIntegrationAccountForm(gofakeit.New(1), testhelper.FixtureHookedProviderID, siteapi.ConnectionSettings{"apiKey": "courier-hooked"}, sender)

			_, err := owner.SiteConnectionsCreate(t.Context(), form, params)

			refusal := testhelper.SiteRefusal(t, err, http.StatusConflict)
			assert.Contains(t, refusal.Fields, "authorization.apiKey")
			saved, err := env.Unscoped.Connection.Query().Where(connection.WorkspaceID(workspaceID), connection.Name(string(form.Name))).Exist(t.Context())
			require.NoError(t, err)
			assert.False(t, saved)
		})
	}
}

// ingestOrigin is the configured origin the Integrations' hooks are served on.
func ingestOrigin(env *testhelper.TestEnv) origin.Origin {
	return testhelper.Module[*config.Config](env).IngestOrigin()
}

// hookURLOf is the address the callbacks of the sender with the Ingest key come to.
func hookURLOf(env *testhelper.TestEnv, ingestKey string) string {
	return paths.HookEndpoint.Link(ingestKey).On(ingestOrigin(env))
}

// A sender registers its hook at the Provider when it is created, with a secret the app generates and
// keeps. The first connect clears what was pending.
func TestSiteSenderRegistersItsHookWhenItIsCreated(t *testing.T) {
	executor, hooks := testhelper.FixtureHookedExecutor(t, true)
	env := testhelper.Setup(t, testhelper.WithProviderExecutor(executor))
	cora := env.SiteActor(t, fixtures.CourierOwnerEmail)
	params := siteapi.SiteIntegrationsCreateParams{WorkspaceID: eid(fixtures.CourierID)}
	form := fakeIntegrationChannelForm(gofakeit.New(1), testhelper.FixtureHookedProviderID, siteapi.IntegrationChannelEmail, fixtures.ConnectionCourierHookedFreeID, siteapi.SiteSenderValues{"username": "reserve@example.com"})

	created, err := cora.SiteIntegrationsCreate(t.Context(), form, params)

	require.NoError(t, err)
	assert.Equal(t, []string{"secret"}, created.Inbound.Value.SecretsSet)
	received := hooks.Received()
	require.NotEmpty(t, received)
	assert.NotEmpty(t, received[0].Secret, "the app generates the secret the Provider sends back")
	assert.Equal(t, []testhelper.FixtureHookCall{{
		Action: integrationv1.HookAction_HOOK_ACTION_REGISTER, Capability: integrationv1.Capability_CAPABILITY_EMAIL_SEND,
		URL: created.HookURL, Secret: received[0].Secret, APIKey: "courier-reserve", Username: "reserve@example.com", Discard: true,
	}}, received)
	adapter, settings := storedInbound(t, env, testhelper.Key(created.ID))
	assert.Equal(t, "fixture-hook", adapter)
	assert.Contains(t, settings, received[0].Secret, "the sender keeps the secret the Provider was given")
}

// Regenerating the key moves the hook and keeps the secret and what is pending.
func TestSiteSenderMovesItsHookToANewKey(t *testing.T) {
	executor, hooks := testhelper.FixtureHookedExecutor(t, true)
	env := testhelper.Setup(t, testhelper.WithProviderExecutor(executor))
	hooks.HoldURL("courier-hooked", "", hookURLOf(env, fixtures.IntegrationCourierHookedIngestKey))
	cora := env.SiteActor(t, fixtures.CourierOwnerEmail)
	params := siteapi.SiteIntegrationsCreateKeyRotationParams{WorkspaceID: eid(fixtures.CourierID), IntegrationID: eid(fixtures.IntegrationCourierHookedID)}

	rotation, err := cora.SiteIntegrationsCreateKeyRotation(t.Context(), params)

	require.NoError(t, err)
	received := hooks.Received()
	assert.Equal(t, []testhelper.FixtureHookCall{{
		Action: integrationv1.HookAction_HOOK_ACTION_REGISTER, Capability: integrationv1.Capability_CAPABILITY_EMAIL_SEND,
		URL: rotation.Integration.HookURL, Secret: "fixture-hook-secret", APIKey: "courier-hooked", Username: "hooked@example.com",
	}}, received)
	held := hooks.URL("courier-hooked", "")
	assert.Equal(t, rotation.Integration.HookURL, held)
	stored, err := env.Unscoped.Integration.Get(t.Context(), fixtures.IntegrationCourierHookedID)
	require.NoError(t, err)
	assert.Equal(t, rotation.Integration.HookURL, hookURLOf(env, stored.IngestKey))
}

func TestSiteSenderReleasesItsHookWhenItIsDisabled(t *testing.T) {
	executor, hooks := testhelper.FixtureHookedExecutor(t, true)
	env := testhelper.Setup(t, testhelper.WithProviderExecutor(executor))
	hookURL := hookURLOf(env, fixtures.IntegrationCourierHookedIngestKey)
	hooks.HoldURL("courier-hooked", "", hookURL)
	cora := env.SiteActor(t, fixtures.CourierOwnerEmail)
	params := siteapi.SiteIntegrationsUpdateParams{WorkspaceID: eid(fixtures.CourierID), IntegrationID: eid(fixtures.IntegrationCourierHookedID)}
	form := &siteapi.SiteUpdateIntegrationInput{Enabled: siteapi.NewOptBool(false)}

	_, err := cora.SiteIntegrationsUpdate(t.Context(), form, params)

	require.NoError(t, err)
	received := hooks.Received()
	// A release carries no secret.
	assert.Equal(t, []testhelper.FixtureHookCall{{
		Action: integrationv1.HookAction_HOOK_ACTION_RELEASE, Capability: integrationv1.Capability_CAPABILITY_EMAIL_SEND,
		URL: hookURL, APIKey: "courier-hooked", Username: "hooked@example.com",
	}}, received)
	held := hooks.URL("courier-hooked", "")
	assert.Empty(t, held)
	stored, err := env.Unscoped.Integration.Get(t.Context(), fixtures.IntegrationCourierHookedID)
	require.NoError(t, err)
	assert.False(t, stored.Enabled)
}

// Enabling again registers the hook with the secret it had, and keeps what is pending.
func TestSiteSenderRegistersItsHookWhenItIsEnabledAgain(t *testing.T) {
	executor, hooks := testhelper.FixtureHookedExecutor(t, true)
	env := testhelper.Setup(t, testhelper.WithProviderExecutor(executor))
	cora := env.SiteActor(t, fixtures.CourierOwnerEmail)
	params := siteapi.SiteIntegrationsUpdateParams{WorkspaceID: eid(fixtures.CourierID), IntegrationID: eid(fixtures.IntegrationCourierUnhookedID)}
	form := &siteapi.SiteUpdateIntegrationInput{Enabled: siteapi.NewOptBool(true)}

	_, err := cora.SiteIntegrationsUpdate(t.Context(), form, params)

	require.NoError(t, err)
	received := hooks.Received()
	assert.Equal(t, []testhelper.FixtureHookCall{{
		Action: integrationv1.HookAction_HOOK_ACTION_REGISTER, Capability: integrationv1.Capability_CAPABILITY_EMAIL_SEND,
		URL: hookURLOf(env, fixtures.IntegrationCourierUnhookedIngestKey), Secret: "fixture-hook-secret", APIKey: "courier-unhooked", Username: "unhooked@example.com",
	}}, received)
	stored, err := env.Unscoped.Integration.Get(t.Context(), fixtures.IntegrationCourierUnhookedID)
	require.NoError(t, err)
	assert.True(t, stored.Enabled)
}

// An SMS sender sets its callback through the same operation, for its own Capability.
func TestSiteSMSSenderRegistersItsCallbackThroughTheHookOperation(t *testing.T) {
	executor, hooks := testhelper.FixtureSMSHookExecutor(t, true)
	env := testhelper.Setup(t, testhelper.WithProviderExecutor(executor))
	cora := env.SiteActor(t, fixtures.CourierOwnerEmail)
	params := siteapi.SiteIntegrationsCreateParams{WorkspaceID: eid(fixtures.CourierID)}
	form := fakeIntegrationChannelForm(gofakeit.New(1), testhelper.FixtureSMSHookProviderID, siteapi.IntegrationChannelSMS, fixtures.ConnectionCourierSmsFreeID, siteapi.SiteSenderValues{"from": "COURIER3"})

	created, err := cora.SiteIntegrationsCreate(t.Context(), form, params)

	require.NoError(t, err)
	assert.Equal(t, siteapi.NewOptCallbackSetup(siteapi.CallbackSetupRegistered), created.Config.OneOf.SiteGenericConfig.CallbackSetup)
	received := hooks.Received()
	assert.Equal(t, []testhelper.FixtureHookCall{{
		Action: integrationv1.HookAction_HOOK_ACTION_REGISTER, Capability: integrationv1.Capability_CAPABILITY_SMS_SEND,
		URL: created.HookURL, APIKey: "courier-sms-reserve", Username: "COURIER3",
	}}, received)
	stored := integrationConfig(t, env, testhelper.Key(created.ID))
	assert.Equal(t, messaging.CallbacksRegistered, stored.CallbackSetup)
}

func TestSiteSMSSenderMovesItsCallbackToANewKey(t *testing.T) {
	executor, hooks := testhelper.FixtureSMSHookExecutor(t, true)
	env := testhelper.Setup(t, testhelper.WithProviderExecutor(executor))
	hooks.HoldURL("courier-smshooked", "COURIER1", hookURLOf(env, fixtures.IntegrationCourierSmsHookedIngestKey))
	cora := env.SiteActor(t, fixtures.CourierOwnerEmail)
	params := siteapi.SiteIntegrationsCreateKeyRotationParams{WorkspaceID: eid(fixtures.CourierID), IntegrationID: eid(fixtures.IntegrationCourierSmsHookedID)}

	rotation, err := cora.SiteIntegrationsCreateKeyRotation(t.Context(), params)

	require.NoError(t, err)
	received := hooks.Received()
	assert.Equal(t, []testhelper.FixtureHookCall{{
		Action: integrationv1.HookAction_HOOK_ACTION_REGISTER, Capability: integrationv1.Capability_CAPABILITY_SMS_SEND,
		URL: rotation.Integration.HookURL, APIKey: "courier-smshooked", Username: "COURIER1",
	}}, received)
	held := hooks.URL("courier-smshooked", "COURIER1")
	assert.Equal(t, rotation.Integration.HookURL, held)
	stored, err := env.Unscoped.Integration.Get(t.Context(), fixtures.IntegrationCourierSmsHookedID)
	require.NoError(t, err)
	assert.Equal(t, rotation.Integration.HookURL, hookURLOf(env, stored.IngestKey))
}

// A number answers to its sender while the sender is disabled: turning it off or on moves no callback.
func TestSiteSMSSenderKeepsItsCallbackWhenItIsDisabled(t *testing.T) {
	executor, hooks := testhelper.FixtureSMSHookExecutor(t, true)
	env := testhelper.Setup(t, testhelper.WithProviderExecutor(executor))
	cora := env.SiteActor(t, fixtures.CourierOwnerEmail)
	params := siteapi.SiteIntegrationsUpdateParams{WorkspaceID: eid(fixtures.CourierID), IntegrationID: eid(fixtures.IntegrationCourierSmsHookedID)}
	form := &siteapi.SiteUpdateIntegrationInput{Enabled: siteapi.NewOptBool(false)}

	updated, err := cora.SiteIntegrationsUpdate(t.Context(), form, params)

	require.NoError(t, err)
	assert.False(t, updated.Enabled)
	received := hooks.Received()
	assert.Empty(t, received)
	stored, err := env.Unscoped.Integration.Get(t.Context(), fixtures.IntegrationCourierSmsHookedID)
	require.NoError(t, err)
	assert.False(t, stored.Enabled)
}

// A Provider that set the callback and whose answer was lost, the read after it too, leaves the sender
// manual, for the Member to repair (TestSiteHookRepairRecordsWhatTheProviderHolds).
func TestSiteSMSSenderWhoseCallbackIsNotConfirmedIsManual(t *testing.T) {
	executor, hooks := testhelper.FixtureSMSHookExecutor(t, false)
	env := testhelper.Setup(t, testhelper.WithProviderExecutor(executor))
	hooks.LoseNextReply()
	cora := env.SiteActor(t, fixtures.CourierOwnerEmail)
	params := siteapi.SiteIntegrationsCreateParams{WorkspaceID: eid(fixtures.CourierID)}
	form := fakeIntegrationChannelForm(gofakeit.New(1), testhelper.FixtureSMSHookProviderID, siteapi.IntegrationChannelSMS, fixtures.ConnectionCourierSmsFreeID, siteapi.SiteSenderValues{"from": "COURIER3"})

	created, err := cora.SiteIntegrationsCreate(t.Context(), form, params)

	require.NoError(t, err)
	assert.Equal(t, siteapi.NewOptCallbackSetup(siteapi.CallbackSetupManual), created.Config.OneOf.SiteGenericConfig.CallbackSetup)
	stored := integrationConfig(t, env, testhelper.Key(created.ID))
	assert.Equal(t, messaging.CallbacksManual, stored.CallbackSetup)
}

// The repair of a callback records what the Provider holds: the address of a sender left manual is
// found set, so the next Key rotation moves it, and one that another route took since is not the
// sender's any more.
func TestSiteHookRepairRecordsWhatTheProviderHolds(t *testing.T) {
	for name, tc := range map[string]struct {
		sender          int64
		account, number string
		held            string
		ownership       siteapi.HookOwnership
		setup           messaging.CallbackSetup
	}{
		"the address was set and its answer lost": {fixtures.IntegrationCourierSmsManualID, "courier-smsmanual", "COURIER2", paths.HookEndpoint.Link(fixtures.IntegrationCourierSmsManualIngestKey).String(), siteapi.HookOwnershipOwned, messaging.CallbacksRegistered},
		"another route took the number":           {fixtures.IntegrationCourierSmsHookedID, "courier-smshooked", "COURIER1", "/foreign", siteapi.HookOwnershipHeld, messaging.CallbacksManual},
	} {
		t.Run(name, func(t *testing.T) {
			executor, hooks := testhelper.FixtureSMSHookExecutor(t, false)
			env := testhelper.Setup(t, testhelper.WithProviderExecutor(executor))
			hooks.HoldURL(tc.account, tc.number, env.AppURL+tc.held)
			cora := env.SiteActor(t, fixtures.CourierOwnerEmail)
			params := siteapi.SiteIntegrationsConfigureHookParams{WorkspaceID: eid(fixtures.CourierID), IntegrationID: eid(tc.sender)}
			form := &siteapi.HookActionInput{Action: siteapi.HookActionInputActionRegister}

			repaired, err := cora.SiteIntegrationsConfigureHook(t.Context(), form, params)

			require.NoError(t, err)
			assert.Equal(t, tc.ownership, repaired.Ownership)
			stored := integrationConfig(t, env, tc.sender)
			assert.Equal(t, tc.setup, stored.CallbackSetup)
		})
	}
}

// hookedSender is a fixture sender whose Provider holds one callback address for it: one per account,
// or one per number of the account.
type hookedSender struct {
	executor        func(*testing.T, bool) (providerexec.Executor, *testhelper.FixtureHookRecorder)
	remote          bool
	id              int64
	account, number string
	hookPath        string
}

func hookedSenders() map[string]hookedSender {
	account := hookedSender{testhelper.FixtureHookedExecutor, false, fixtures.IntegrationCourierHookedID, "courier-hooked", "", paths.HookEndpoint.Link(fixtures.IntegrationCourierHookedIngestKey).String()}
	number := hookedSender{testhelper.FixtureSMSHookExecutor, false, fixtures.IntegrationCourierSmsHookedID, "courier-smshooked", "COURIER1", paths.HookEndpoint.Link(fixtures.IntegrationCourierSmsHookedIngestKey).String()}
	remoteAccount, remoteNumber := account, number
	remoteAccount.remote, remoteNumber.remote = true, true
	return map[string]hookedSender{
		"account endpoint, embedded": account, "account endpoint, remote": remoteAccount,
		"sender endpoint, embedded": number, "sender endpoint, remote": remoteNumber,
	}
}

func TestSiteHookInspectionSaysWhoHoldsTheEndpoint(t *testing.T) {
	const foreign = "https://foreign.example/callback"
	for endpoint, sender := range hookedSenders() {
		for name, tc := range map[string]struct {
			held      func(*testhelper.TestEnv) string
			ownership siteapi.HookOwnership
		}{
			"the sender":    {func(env *testhelper.TestEnv) string { return env.AppURL + sender.hookPath }, siteapi.HookOwnershipOwned},
			"another route": {func(*testhelper.TestEnv) string { return foreign }, siteapi.HookOwnershipHeld},
			"nobody":        {func(*testhelper.TestEnv) string { return "" }, siteapi.HookOwnershipFree},
		} {
			t.Run(endpoint+"/"+name, func(t *testing.T) {
				executor, hooks := sender.executor(t, sender.remote)
				env := testhelper.Setup(t, testhelper.WithProviderExecutor(executor))
				hooks.HoldURL(sender.account, sender.number, tc.held(env))
				cora := env.SiteActor(t, fixtures.CourierOwnerEmail)
				params := siteapi.SiteIntegrationsInspectHookParams{WorkspaceID: eid(fixtures.CourierID), IntegrationID: eid(sender.id)}

				status, err := cora.SiteIntegrationsInspectHook(t.Context(), params)

				require.NoError(t, err)
				assert.Equal(t, tc.ownership, status.Ownership)
			})
		}
	}
}

// Only a free endpoint or the sender's own is changed: one another route holds stays with it.
func TestSiteHookRepairsOnlyAFreeEndpoint(t *testing.T) {
	const (
		register, release = siteapi.HookActionInputActionRegister, siteapi.HookActionInputActionRelease
		foreign, nobody   = "https://foreign.example/callback", ""
	)
	own := func(env *testhelper.TestEnv, sender hookedSender) string { return env.AppURL + sender.hookPath }
	at := func(address string) func(*testhelper.TestEnv, hookedSender) string {
		return func(*testhelper.TestEnv, hookedSender) string { return address }
	}
	for endpoint, sender := range hookedSenders() {
		for name, tc := range map[string]struct {
			before    func(*testhelper.TestEnv, hookedSender) string
			action    siteapi.HookActionInputAction
			ownership siteapi.HookOwnership
			after     func(*testhelper.TestEnv, hookedSender) string
		}{
			"register a free one":    {at(nobody), register, siteapi.HookOwnershipOwned, own},
			"register its own again": {own, register, siteapi.HookOwnershipOwned, own},
			"register a held one":    {at(foreign), register, siteapi.HookOwnershipHeld, at(foreign)},
			"release its own":        {own, release, siteapi.HookOwnershipFree, at(nobody)},
			"release a held one":     {at(foreign), release, siteapi.HookOwnershipHeld, at(foreign)},
		} {
			t.Run(endpoint+"/"+name, func(t *testing.T) {
				executor, hooks := sender.executor(t, sender.remote)
				env := testhelper.Setup(t, testhelper.WithProviderExecutor(executor))
				hooks.HoldURL(sender.account, sender.number, tc.before(env, sender))
				cora := env.SiteActor(t, fixtures.CourierOwnerEmail)
				params := siteapi.SiteIntegrationsConfigureHookParams{WorkspaceID: eid(fixtures.CourierID), IntegrationID: eid(sender.id)}
				form := &siteapi.HookActionInput{Action: tc.action}

				status, err := cora.SiteIntegrationsConfigureHook(t.Context(), form, params)

				require.NoError(t, err)
				assert.Equal(t, tc.ownership, status.Ownership)
				held, want := hooks.URL(sender.account, sender.number), tc.after(env, sender)
				assert.Equal(t, want, held)
			})
		}
	}
}

// A registration whose answer is lost, with the read after it, says that nobody knows who holds the
// endpoint, though the Provider has set it.
func TestSiteHookRepairWhoseAnswerIsLostIsUnknown(t *testing.T) {
	for endpoint, sender := range hookedSenders() {
		t.Run(endpoint, func(t *testing.T) {
			executor, hooks := sender.executor(t, sender.remote)
			env := testhelper.Setup(t, testhelper.WithProviderExecutor(executor))
			hooks.LoseNextReply()
			cora := env.SiteActor(t, fixtures.CourierOwnerEmail)
			params := siteapi.SiteIntegrationsConfigureHookParams{WorkspaceID: eid(fixtures.CourierID), IntegrationID: eid(sender.id)}
			form := &siteapi.HookActionInput{Action: siteapi.HookActionInputActionRegister}

			status, err := cora.SiteIntegrationsConfigureHook(t.Context(), form, params)

			require.NoError(t, err)
			assert.Equal(t, siteapi.HookOwnershipUnknown, status.Ownership)
			held := hooks.URL(sender.account, sender.number)
			assert.Equal(t, env.AppURL+sender.hookPath, held)
		})
	}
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
