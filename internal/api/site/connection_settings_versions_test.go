package site_test

import (
	"testing"
	"time"

	"github.com/brianvoe/gofakeit/v7"
	providerexec "github.com/getsphericon/integrations"
	integrationexecutor "github.com/getsphericon/integrations/executor"
	v1 "github.com/getsphericon/integrations/gen/integration/v1"
	"github.com/getsphericon/integrations/integrationstest"
	"github.com/go-faster/jx"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/sending/connections"
	"github.com/getsphericon/sphericon/internal/domain/sending/integrations"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/providerexecutor"
	"github.com/getsphericon/sphericon/internal/kernel/credentials"
	"github.com/getsphericon/sphericon/internal/kernel/narrow"
	"github.com/getsphericon/sphericon/internal/kernel/secrets"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
)

const versionedSenderAddress = "news@mail.acme.com"

// versionedApps is one database served by apps whose adapter writes one settings version or the
// other, both reading the two: what a rolling release or a rollback leaves behind.
type versionedApps struct {
	t      *testing.T
	env    *testhelper.TestEnv
	owner  *siteapi.Client
	remote bool
	active *switchingRouter
}

func newVersionedApps(t *testing.T, remote bool) *versionedApps {
	t.Helper()
	a := &versionedApps{t: t, remote: remote, active: &switchingRouter{}}
	a.run(integrationstest.NewVersionedMail(1).Provider())
	a.env = testhelper.Setup(t, testhelper.Committed(), testhelper.WithProviderExecutor(a.active), testhelper.WorkspaceMailThroughExecutor())
	a.owner = a.env.SiteActor(t, fixtures.OwnerJohnEmail)
	return a
}

// run makes adapter the one the app reaches, with no look at what is stored.
func (a *versionedApps) run(adapter providerexec.Provider) {
	a.t.Helper()
	registry := integrationexecutor.NewRegistry()
	require.NoError(a.t, registry.Register(adapter))
	policy := providerexecutor.Policy{Now: time.Now}
	local, remotes := registry, map[string]providerexec.Executor{}
	if a.remote {
		local, remotes = integrationexecutor.NewRegistry(), map[string]providerexec.Executor{"remote": integrationstest.Remote(a.t, registry)}
		policy.Routes = map[string]string{integrationstest.VersionedMailProviderID: "remote"}
	}
	router, err := providerexecutor.New(local, remotes, policy)
	require.NoError(a.t, err)
	_, err = router.ListProviders(a.t.Context())
	require.NoError(a.t, err)
	a.active.Router = router
}

func (a *versionedApps) app(written uint32) *integrationstest.VersionedMail {
	a.t.Helper()
	adapter := integrationstest.NewVersionedMail(written)
	a.run(adapter.Provider())
	return adapter
}

// connect adds an account of Acme and its default sender through the app that writes version 1, for the
// test of the executors that sends Acme's own Broadcast.
func (a *versionedApps) connect(name string) siteapi.EntityID {
	a.t.Helper()
	sender := senderOf(integrationstest.VersionedMailProviderID, channels.Email,
		map[string]string{"from": versionedSenderAddress, "byline": "Acme Gazette", "pool": "shared"})
	sender.IsDefault = true
	// test writes: a state no row of Acme may hold, the default account of the test of the executors' copies.
	account, err := testhelper.Module[*integrations.Module](a.env).CreateAccount(a.t.Context(), a.env.DB.Scoped(fixtures.AcmeID), connections.CreateInput{
		ProviderID: integrationstest.VersionedMailProviderID, Name: name, Authorization: map[string]string{"server": "eu", "key": "first-key"},
	}, sender)
	require.NoError(a.t, err)
	return eid(account.Connection.ID)
}

// sender is a stored sender of the Workspace, read through the app that runs.
func (a *versionedApps) sender(workspace, id int64) integrations.View {
	a.t.Helper()
	senders, err := testhelper.Module[*integrations.Module](a.env).All(a.t.Context(), a.env.DB.Scoped(workspace))
	require.NoError(a.t, err)
	found, ok := lo.Find(senders, func(sender integrations.View) bool { return sender.Row.ID == id })
	require.True(a.t, ok)
	return found
}

// storedVersion is the settings version the account's row is written in.
func (a *versionedApps) storedVersion(account int64) uint32 {
	a.t.Helper()
	row, err := a.env.Unscoped.Connection.Get(a.t.Context(), account)
	require.NoError(a.t, err)
	return narrow.Uint32(int64(row.SettingsVersion))
}

// senderForm is the form of the account's sender with the values.
func senderForm(account int64, values siteapi.SiteSenderValues) *siteapi.SiteSaveIntegrationCredentialsInput {
	config := genericEmailSender(integrationstest.VersionedMailProviderID, eid(account), "")
	config.Values = values
	return &siteapi.SiteSaveIntegrationCredentialsInput{
		Config: siteapi.SiteIntegrationConfigInput{OneOf: siteapi.NewSiteGenericConfigInputSiteIntegrationConfigInputSum(config)},
	}
}

// sendingWorkspaces are the Workspaces whose default sender goes through an account of a made-up Provider, by
// their key: the token that sends there and the Transactional template it sends.
var sendingWorkspaces = map[int64]struct {
	token    string
	template int64
}{
	fixtures.GazetteID:   {credentials.APIToken.Value(fixtures.GazetteSendTokenPrefix, fixtures.GazetteSendTokenSecret), fixtures.TemplateGazetteReceiptID},
	fixtures.WeeklyID:    {credentials.APIToken.Value(fixtures.WeeklySendTokenPrefix, fixtures.WeeklySendTokenSecret), fixtures.TemplateWeeklyReceiptID},
	fixtures.OutgrownID:  {credentials.APIToken.Value(fixtures.OutgrownSendTokenPrefix, fixtures.OutgrownSendTokenSecret), fixtures.TemplateOutgrownReceiptID},
	fixtures.FootedID:    {credentials.APIToken.Value(fixtures.FootedSendTokenPrefix, fixtures.FootedSendTokenSecret), fixtures.TemplateFootedReceiptID},
	fixtures.SwitchedID:  {credentials.APIToken.Value(fixtures.SwitchedSendTokenPrefix, fixtures.SwitchedSendTokenSecret), fixtures.TemplateSwitchedReceiptID},
	fixtures.HaltedID:    {credentials.APIToken.Value(fixtures.HaltedSendTokenPrefix, fixtures.HaltedSendTokenSecret), fixtures.TemplateHaltedReceiptID},
	fixtures.TradingID:   {credentials.APIToken.Value(fixtures.TradingSendTokenPrefix, fixtures.TradingSendTokenSecret), fixtures.TemplateTradingReceiptID},
	fixtures.BystanderID: {credentials.APIToken.Value(fixtures.BystanderSendTokenPrefix, fixtures.BystanderSendTokenSecret), fixtures.TemplateBystanderReceiptID},
}

// receiptOf is the request of a Transactional message that goes out through the Workspace's default sender.
func receiptOf(t *testing.T, env *testhelper.TestEnv, workspace int64) (*externalapi.Client, *externalapi.SendTransactionalEmailInput) {
	t.Helper()
	from := sendingWorkspaces[workspace]
	return env.ExternalWithToken(t, from.token), &externalapi.SendTransactionalEmailInput{
		TemplateID: testhelper.EID[externalapi.EntityID](from.template), Destination: "reader@example.com",
		Variables: externalapi.NewOptJSONObject(externalapi.JSONObject{"name": jx.Raw(`"Ada"`)}),
	}
}

func versionedDelivery(version uint32, key string) integrationstest.VersionedDelivery {
	return integrationstest.VersionedDelivery{Version: version, Server: "eu", Key: key, Address: versionedSenderAddress, To: "reader@example.com"}
}

// Each release sends with what either of them saved, and leaves the row as it is.
func TestSiteAccountOfEitherSettingsVersionSends(t *testing.T) {
	for _, route := range []string{"embedded", "remote"} {
		for name, tc := range map[string]struct {
			release            uint32
			workspace, account int64
			want               integrationstest.VersionedDelivery
		}{
			"the newer release, of the older's account": {2, fixtures.GazetteID, fixtures.ConnectionGazetteID, versionedDelivery(1, "first-key")},
			"the newer release, of its own":             {2, fixtures.WeeklyID, fixtures.ConnectionWeeklyID, versionedDelivery(2, "second-key")},
			"the older release, of the newer's account": {1, fixtures.WeeklyID, fixtures.ConnectionWeeklyID, versionedDelivery(2, "second-key")},
		} {
			t.Run(route+" "+name, func(t *testing.T) {
				apps := newVersionedApps(t, route == "remote")
				adapter := apps.app(tc.release)
				api, form := receiptOf(t, apps.env, tc.workspace)

				// test writes: the send is the operation under test.
				sent, err := api.EmailsSend(t.Context(), form, externalapi.EmailsSendParams{})

				require.NoError(t, err)
				assert.Equal(t, externalapi.MessageDeliveryStateSent, sent.DeliveryState)
				deliveries, version := adapter.Deliveries(), apps.storedVersion(tc.account)
				assert.Equal(t, []integrationstest.VersionedDelivery{tc.want}, deliveries)
				assert.Equal(t, tc.want.Version, version)
			})
		}
	}
}

func TestSiteConnectionsCheckOfAnOlderSettingsVersion(t *testing.T) {
	for _, route := range []string{"embedded", "remote"} {
		t.Run(route, func(t *testing.T) {
			apps := newVersionedApps(t, route == "remote")
			apps.app(2)
			owner := apps.env.SiteActor(t, fixtures.GazetteOwnerEmail)
			params := siteapi.SiteConnectionsCheckParams{WorkspaceID: eid(fixtures.GazetteID), ConnectionID: eid(fixtures.ConnectionGazetteID)}

			report, err := owner.SiteConnectionsCheck(t.Context(), params)

			require.NoError(t, err)
			assert.Equal(t, siteapi.ConnectionCheckStateAvailable, report.Access)
			version := apps.storedVersion(fixtures.ConnectionGazetteID)
			assert.Equal(t, uint32(1), version)
		})
	}
}

func TestSiteConnectionsSenderOptionsOfAnOlderSettingsVersion(t *testing.T) {
	for _, route := range []string{"embedded", "remote"} {
		t.Run(route, func(t *testing.T) {
			apps := newVersionedApps(t, route == "remote")
			apps.app(2)
			owner := apps.env.SiteActor(t, fixtures.GazetteOwnerEmail)
			params := siteapi.SiteConnectionsSenderOptionsParams{WorkspaceID: eid(fixtures.GazetteID), ConnectionID: eid(fixtures.ConnectionGazetteID)}
			form := &siteapi.ConnectionOptionsInput{Channel: siteapi.IntegrationChannelEmail, Field: "pool"}

			page, err := owner.SiteConnectionsSenderOptions(t.Context(), form, params)

			require.NoError(t, err)
			assert.Equal(t, []siteapi.ConnectionOption{{Value: "shared", Label: "Shared pool"}}, page.Options)
			version := apps.storedVersion(fixtures.ConnectionGazetteID)
			assert.Equal(t, uint32(1), version)
		})
	}
}

// The form opens with the fields the release that serves it knows, whichever release saved the sender.
func TestSiteIntegrationsGetShowsTheFieldsOfTheReleaseThatServesIt(t *testing.T) {
	for _, route := range []string{"embedded", "remote"} {
		for name, tc := range map[string]struct {
			release           uint32
			email             string
			workspace, sender int64
			want              siteapi.SiteSenderValues
		}{
			"the newer, of an older's sender": {
				2, fixtures.GazetteOwnerEmail, fixtures.GazetteID, fixtures.IntegrationGazetteID,
				siteapi.SiteSenderValues{"mailbox": versionedSenderAddress, "byline": "Acme Gazette", "pool": "shared"},
			},
			"the older, of a newer's sender": {
				1, fixtures.WeeklyOwnerEmail, fixtures.WeeklyID, fixtures.IntegrationWeeklyID,
				siteapi.SiteSenderValues{"from": versionedSenderAddress, "byline": "Acme Weekly", "pool": "shared"},
			},
		} {
			t.Run(route+" "+name, func(t *testing.T) {
				apps := newVersionedApps(t, route == "remote")
				apps.app(tc.release)
				owner := apps.env.SiteActor(t, tc.email)
				params := siteapi.SiteIntegrationsGetParams{WorkspaceID: eid(tc.workspace), IntegrationID: eid(tc.sender)}

				sender, err := owner.SiteIntegrationsGet(t.Context(), params)

				require.NoError(t, err)
				assert.Equal(t, tc.want, sender.Config.OneOf.SiteGenericConfig.Values)
			})
		}
	}
}

// A saved sender brings its account to the settings version of the release that saved it, its key kept.
func TestSiteIntegrationsSaveCredentialsWritesTheVersionOfItsRelease(t *testing.T) {
	for _, route := range []string{"embedded", "remote"} {
		for name, tc := range map[string]struct {
			release                    uint32
			email                      string
			workspace, account, sender int64
			values                     siteapi.SiteSenderValues
			authorization              map[string]string
		}{
			"the newer, of the older's account": {
				2, fixtures.GazetteOwnerEmail, fixtures.GazetteID, fixtures.ConnectionGazetteID, fixtures.IntegrationGazetteID,
				siteapi.SiteSenderValues{"mailbox": versionedSenderAddress, "byline": "Acme Daily", "pool": "shared"},
				map[string]string{"server": "eu", "apiKey": "first-key"},
			},
			"the older, of the newer's account": {
				1, fixtures.WeeklyOwnerEmail, fixtures.WeeklyID, fixtures.ConnectionWeeklyID, fixtures.IntegrationWeeklyID,
				siteapi.SiteSenderValues{"from": versionedSenderAddress, "byline": "Acme Daily", "pool": "shared"},
				map[string]string{"server": "eu", "key": "second-key"},
			},
		} {
			t.Run(route+" "+name, func(t *testing.T) {
				apps := newVersionedApps(t, route == "remote")
				apps.app(tc.release)
				owner := apps.env.SiteActor(t, tc.email)
				params := siteapi.SiteIntegrationsSaveCredentialsParams{WorkspaceID: eid(tc.workspace), IntegrationID: eid(tc.sender)}
				form := senderForm(tc.account, tc.values)

				sender, err := owner.SiteIntegrationsSaveCredentials(t.Context(), form, params)

				require.NoError(t, err)
				assert.Equal(t, tc.values, sender.Config.OneOf.SiteGenericConfig.Values)
				version, authorization := apps.storedVersion(tc.account), apps.authorization(tc.account)
				assert.Equal(t, tc.release, version)
				assert.Equal(t, tc.authorization, authorization)
				stored := storedSenderConfigOf(t, apps.env, tc.sender)
				assert.Equal(t, tc.release, stored.SettingsVersion)
				assert.Equal(t, tc.values, siteapi.SiteSenderValues(stored.Values))
			})
		}
	}
}

// authorization is the account's stored authorization, opened.
func (a *versionedApps) authorization(account int64) map[string]string {
	a.t.Helper()
	row, err := a.env.Unscoped.Connection.Get(a.t.Context(), account)
	require.NoError(a.t, err)
	opened, err := secrets.OpenJSON[map[string]string](a.env.Cipher, row.AuthorizationEncrypted)
	require.NoError(a.t, err)
	return opened
}

func TestSiteConnectionsUpdateOfAnOlderAccountKeepsItsSender(t *testing.T) {
	for _, route := range []string{"embedded", "remote"} {
		t.Run(route, func(t *testing.T) {
			apps := newVersionedApps(t, route == "remote")
			apps.app(2)
			owner := apps.env.SiteActor(t, fixtures.GazetteOwnerEmail)
			params := siteapi.SiteConnectionsUpdateParams{WorkspaceID: eid(fixtures.GazetteID), ConnectionID: eid(fixtures.ConnectionGazetteID)}
			form := fakeConnectionForm(gofakeit.New(1))
			form.Authorization = siteapi.NewOptConnectionSettings(siteapi.ConnectionSettings{"apiKey": "second-key"})

			updated, err := owner.SiteConnectionsUpdate(t.Context(), form, params)

			require.NoError(t, err)
			assert.Equal(t, int32(2), updated.SettingsVersion)
			sender := apps.sender(fixtures.GazetteID, fixtures.IntegrationGazetteID)
			assert.Equal(t, map[string]string{"mailbox": versionedSenderAddress, "byline": "Acme Gazette", "pool": "shared"}, sender.Config.Generic.Values)
			stored := storedSenderConfigOf(t, apps.env, fixtures.IntegrationGazetteID)
			assert.Equal(t, uint32(2), stored.SettingsVersion)
			assert.Equal(t, map[string]string{"mailbox": versionedSenderAddress, "byline": "Acme Gazette", "pool": "shared"}, stored.Values)
		})
	}
}

func TestSiteIntegrationsCreateOnAnAccountOfAnOlderSettingsVersion(t *testing.T) {
	apps := newVersionedApps(t, false)
	apps.app(2)
	owner := apps.env.SiteActor(t, fixtures.GazetteOwnerEmail)
	params := siteapi.SiteIntegrationsCreateParams{WorkspaceID: eid(fixtures.GazetteID)}
	form := fakeNewSenderForm(gofakeit.New(1), siteapi.SiteGenericConfigInput{
		Kind: siteapi.SiteGenericConfigInputKindGeneric, ProviderID: integrationstest.VersionedMailProviderID, Channel: siteapi.IntegrationChannelEmail,
		ConnectionID: siteapi.NewOptEntityID(eid(fixtures.ConnectionGazetteID)),
		Values:       siteapi.SiteSenderValues{"mailbox": "letters@mail.acme.com", "byline": "Acme Letters", "pool": "shared"},
	})

	sender, err := owner.SiteIntegrationsCreate(t.Context(), form, params)

	require.NoError(t, err)
	assert.Equal(t, "letters@mail.acme.com", sender.Config.OneOf.SiteGenericConfig.Address)
	version := apps.storedVersion(fixtures.ConnectionGazetteID)
	assert.Equal(t, uint32(2), version)
	stored := storedSenderConfigOf(t, apps.env, testhelper.Key(sender.ID))
	assert.Equal(t, uint32(2), stored.SettingsVersion)
	assert.Equal(t, map[string]string{"mailbox": "letters@mail.acme.com", "byline": "Acme Letters", "pool": "shared"}, stored.Values)
}

// The rewrite of the account is not a change the caller has not seen.
func TestExternalEditOfASenderOfAnOlderAccountKeepsItsRevision(t *testing.T) {
	apps := newVersionedApps(t, false)
	apps.app(2)
	api := apps.env.ExternalWithToken(t, credentials.APIToken.Value(fixtures.GazetteIntegrationsTokenPrefix, fixtures.GazetteIntegrationsTokenSecret))
	params := externalapi.IntegrationsUpdateParams{IntegrationID: testhelper.EID[externalapi.EntityID](fixtures.IntegrationGazetteID), IfMatch: testhelper.ETag(1)}
	form := &externalapi.UpdateIntegrationInput{
		Config: externalapi.NewOptIntegrationConfigInput(externalapi.IntegrationConfigInput{
			OneOf: externalapi.NewGenericConfigInputIntegrationConfigInputSum(externalapi.GenericConfigInput{
				Kind: externalapi.GenericConfigInputKindGeneric, ProviderID: integrationstest.VersionedMailProviderID,
				Channel: externalapi.IntegrationChannelEmail, ConnectionID: externalapi.NewOptEntityID(testhelper.EID[externalapi.EntityID](fixtures.ConnectionGazetteID)),
				Values: externalapi.SenderValues{"mailbox": versionedSenderAddress, "byline": "Acme Weekly", "pool": "shared"},
			}),
		}),
	}

	// test writes: the edit through /api is the operation under test.
	_, err := api.IntegrationsUpdate(t.Context(), form, params)

	require.NoError(t, err)
	version, saved := apps.storedVersion(fixtures.ConnectionGazetteID), apps.sender(fixtures.GazetteID, fixtures.IntegrationGazetteID)
	assert.Equal(t, uint32(2), version)
	assert.Equal(t, map[string]string{"mailbox": versionedSenderAddress, "byline": "Acme Weekly", "pool": "shared"}, saved.Config.Generic.Values)
}

// readsOnlyNewest is the adapter once it no longer declares the older version.
type readsOnlyNewest struct {
	*integrationstest.VersionedMail
}

func (a readsOnlyNewest) Provider() providerexec.Provider {
	provider := a.VersionedMail.Provider()
	provider.Manifest = a.Manifest()
	return provider
}

func (a readsOnlyNewest) Manifest() *v1.ProviderManifest {
	manifest := a.VersionedMail.Manifest()
	manifest.SettingsVersionsRead = []uint32{2}
	return manifest
}

// declare runs provider as the one the app reaches, held to the manifest rules of a release.
func (a *versionedApps) declare(provider providerexec.Provider) {
	a.t.Helper()
	registry := integrationexecutor.NewRegistry()
	require.NoError(a.t, registry.Register(provider))
	router, err := providerexecutor.New(registry, nil, providerexecutor.Policy{Now: time.Now, CheckCompatibility: connections.CheckManifest})
	require.NoError(a.t, err)
	_, err = router.ListProviders(a.t.Context())
	require.NoError(a.t, err)
	a.active.Router = router
}

func TestSiteUndeclaredSettingsVersionStopsItsConnectionOnly(t *testing.T) {
	apps := newVersionedApps(t, false)
	apps.declare(readsOnlyNewest{integrationstest.NewVersionedMail(2)}.Provider())
	apps.sweep()
	owner := apps.env.SiteActor(t, fixtures.GazetteOwnerEmail)
	params := siteapi.SiteConnectionsGetParams{WorkspaceID: eid(fixtures.GazetteID), ConnectionID: eid(fixtures.ConnectionGazetteID)}

	read, err := owner.SiteConnectionsGet(t.Context(), params)

	require.NoError(t, err)
	assertSettingsFault(t, siteapi.ConnectionSettingsFaultUnsupportedVersion, read.Standing)
	assert.Empty(t, apps.active.Availability(integrationstest.VersionedMailProviderID), "the Provider stays available")
}
