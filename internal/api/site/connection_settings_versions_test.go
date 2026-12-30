package site_test

import (
	"testing"
	"time"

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
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/domain/sending/connections"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/providerexecutor"
	"github.com/getsphericon/sphericon/internal/testhelper"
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
	// sentKey is the key the next send of an extendedMail is expected to go out with.
	sentKey string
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

// connect adds an account and its default sender through the app that writes version 1.
func (a *versionedApps) connect(name string) siteapi.EntityID {
	a.t.Helper()
	sender := firstSenderOf(integrationstest.VersionedMailProviderID, siteapi.IntegrationChannelEmail,
		siteapi.SiteSenderValues{"from": versionedSenderAddress, "byline": "Acme Gazette", "pool": "shared"})
	sender.Value.IsDefault = siteapi.NewOptBool(true)
	// test writes: connecting through the app of one version is the operation under test.
	account, err := a.owner.SiteConnectionsCreate(a.t.Context(), &siteapi.SiteCreateConnectionInput{
		ProviderID: integrationstest.VersionedMailProviderID, Name: siteapi.Name(name),
		Authorization: siteapi.ConnectionSettings{"server": "eu", "key": "first-key"}, Sender: sender,
	}, siteapi.SiteConnectionsCreateParams{WorkspaceID: acme()})
	require.NoError(a.t, err)
	return account.ID
}

// assertSends sends one message and asserts what the adapter was given to deliver it with.
func (a *versionedApps) assertSends(adapter *integrationstest.VersionedMail, want integrationstest.VersionedDelivery) {
	a.t.Helper()
	before := adapter.Deliveries()
	// test writes: observe the settings a send goes out with.
	out, err := a.env.ExternalScoped(a.t, apitokens.ScopeEmailsSend).EmailsSend(a.t.Context(), &externalapi.SendTransactionalEmailInput{
		TemplateID: testhelper.EID[externalapi.EntityID](fixtures.TemplateWithVariablesID), Destination: "reader@example.com",
		Variables: externalapi.NewOptJSONObject(externalapi.JSONObject{"name": jx.Raw(`"Ada"`)}),
	}, externalapi.EmailsSendParams{})
	require.NoError(a.t, err)
	require.Equal(a.t, externalapi.MessageDeliveryStateSent, out.DeliveryState)
	assert.Equal(a.t, append(before, want), adapter.Deliveries())
}

func (a *versionedApps) sender(account siteapi.EntityID) (siteapi.SiteIntegrationResource, siteapi.SiteGenericConfig) {
	a.t.Helper()
	row := senderOfAccount(a.t.Context(), a.t, a.owner, acme(), account)
	config, ok := row.Config.OneOf.GetSiteGenericConfig()
	require.True(a.t, ok)
	return row, config
}

// saveSender saves the sender as its form does: the values it opened with, some of them changed.
func (a *versionedApps) saveSender(account siteapi.EntityID, changes siteapi.SiteSenderValues) {
	a.t.Helper()
	row, config := a.sender(account)
	values := siteapi.SiteSenderValues(lo.Assign(map[string]string(config.Values), map[string]string(changes)))
	input := genericEmailSender(integrationstest.VersionedMailProviderID, account, "")
	input.Values = values
	// test writes: saving a sender of an account of another version is the operation under test.
	_, err := a.owner.SiteIntegrationsSaveCredentials(a.t.Context(), &siteapi.SiteSaveIntegrationCredentialsInput{
		Config: siteapi.SiteIntegrationConfigInput{OneOf: siteapi.NewSiteGenericConfigInputSiteIntegrationConfigInputSum(input)},
	}, siteapi.SiteIntegrationsSaveCredentialsParams{WorkspaceID: acme(), IntegrationID: row.ID})
	require.NoError(a.t, err)
}

func versionedDelivery(version uint32, key string) integrationstest.VersionedDelivery {
	return integrationstest.VersionedDelivery{Version: version, Server: "eu", Key: key, Address: versionedSenderAddress, To: "reader@example.com"}
}

func TestSiteAccountOfAnOlderSettingsVersionIsServedUnrewritten(t *testing.T) {
	for _, route := range []string{"embedded", "remote"} {
		t.Run(route, func(t *testing.T) {
			apps := newVersionedApps(t, route == "remote")
			ctx := t.Context()
			account := apps.connect("Gazette account")

			newer := apps.app(2)
			apps.assertSends(newer, versionedDelivery(1, "first-key"))
			report, err := apps.owner.SiteConnectionsCheck(ctx, siteapi.SiteConnectionsCheckParams{WorkspaceID: acme(), ConnectionID: account})
			require.NoError(t, err)
			assert.Equal(t, siteapi.ConnectionCheckStateAvailable, report.Access)
			page, err := apps.owner.SiteConnectionsSenderOptions(ctx, &siteapi.ConnectionOptionsInput{
				Channel: siteapi.IntegrationChannelEmail, Field: "pool",
			}, siteapi.SiteConnectionsSenderOptionsParams{WorkspaceID: acme(), ConnectionID: account})
			require.NoError(t, err)
			assert.NotEmpty(t, page.Options)
			_, config := apps.sender(account)
			assert.Equal(t, siteapi.SiteSenderValues{"mailbox": versionedSenderAddress, "byline": "Acme Gazette", "pool": "shared"},
				config.Values, "the form opens with the present fields")

			// The reads, the send and the check left the row as the older app wrote it, so that app serves it.
			older := apps.app(1)
			apps.assertSends(older, versionedDelivery(1, "first-key"))
		})
	}
}

func TestSiteEditOfAnOlderAccountKeepsWhatWasNotChanged(t *testing.T) {
	for _, route := range []string{"embedded", "remote"} {
		t.Run(route+" sender", func(t *testing.T) {
			apps := newVersionedApps(t, route == "remote")
			account := apps.connect("Gazette account")

			newer := apps.app(2)
			apps.saveSender(account, siteapi.SiteSenderValues{"byline": "Acme Weekly"})
			apps.assertSends(newer, versionedDelivery(2, "first-key"))
			_, config := apps.sender(account)
			assert.Equal(t, siteapi.SiteSenderValues{"mailbox": versionedSenderAddress, "byline": "Acme Weekly", "pool": "shared"}, config.Values)

			// The older app serves the account the newer one wrote, and edits it in turn.
			older := apps.app(1)
			apps.assertSends(older, versionedDelivery(2, "first-key"))
			_, config = apps.sender(account)
			assert.Equal(t, siteapi.SiteSenderValues{"from": versionedSenderAddress, "byline": "Acme Weekly", "pool": "shared"}, config.Values)
			apps.saveSender(account, siteapi.SiteSenderValues{"byline": "Acme Daily"})
			apps.assertSends(older, versionedDelivery(1, "first-key"))
		})
		t.Run(route+" authorization", func(t *testing.T) {
			apps := newVersionedApps(t, route == "remote")
			account := apps.connect("Gazette account")

			newer := apps.app(2)
			_, err := apps.owner.SiteConnectionsUpdate(t.Context(), &siteapi.SiteUpdateConnectionInput{
				Name: "Gazette account", Authorization: siteapi.NewOptConnectionSettings(siteapi.ConnectionSettings{"apiKey": "second-key"}),
			}, siteapi.SiteConnectionsUpdateParams{WorkspaceID: acme(), ConnectionID: account})
			require.NoError(t, err)
			apps.assertSends(newer, versionedDelivery(2, "second-key"))
			_, config := apps.sender(account)
			assert.Equal(t, versionedSenderAddress, config.Values["mailbox"])
		})
	}
}

func TestSiteAccountOfAnOlderSettingsVersionTakesANewSender(t *testing.T) {
	apps := newVersionedApps(t, false)
	account := apps.connect("Gazette account")

	newer := apps.app(2)
	config := emailSenderInput(integrationstest.VersionedMailProviderID, account, "")
	config.OneOf.SiteGenericConfigInput.Values = siteapi.SiteSenderValues{"mailbox": "offers@mail.acme.com", "byline": "Acme Offers", "pool": "shared"}
	_, err := apps.owner.SiteIntegrationsCreate(t.Context(), &siteapi.SiteCreateIntegrationInput{Config: config}, siteapi.SiteIntegrationsCreateParams{WorkspaceID: acme()})
	require.NoError(t, err)

	// The sender saved before it is served beside the new one, both in the version the account has now.
	apps.assertSends(newer, versionedDelivery(2, "first-key"))
}

func TestExternalEditOfASenderOfAnOlderAccountKeepsItsRevision(t *testing.T) {
	apps := newVersionedApps(t, false)
	ctx := t.Context()
	account := apps.connect("Gazette account")
	sender := senderOfAccount(ctx, t, apps.owner, acme(), account)

	newer := apps.app(2)
	id := externalapi.EntityID(sender.ID)
	// test writes: the edit on a revision is the operation under test.
	_, err := apps.env.ExternalScoped(t, apitokens.ScopeIntegrationsWrite).IntegrationsUpdate(ctx, &externalapi.UpdateIntegrationInput{
		Config: externalapi.NewOptIntegrationConfigInput(externalapi.IntegrationConfigInput{
			OneOf: externalapi.NewGenericConfigInputIntegrationConfigInputSum(externalapi.GenericConfigInput{
				Kind: externalapi.GenericConfigInputKindGeneric, ProviderID: integrationstest.VersionedMailProviderID,
				Channel: externalapi.IntegrationChannelEmail, ConnectionID: externalapi.NewOptEntityID(externalapi.EntityID(account)),
				Values: externalapi.SenderValues{"mailbox": versionedSenderAddress, "byline": "Acme Weekly", "pool": "shared"},
			}),
		}),
	}, externalapi.IntegrationsUpdateParams{IntegrationID: id, IfMatch: testhelper.ETag(apps.env.IntegrationRevision(ctx, t, testhelper.Key(id)))})
	require.NoError(t, err, "the rewrite of the account is not a change the caller has not seen")
	apps.assertSends(newer, versionedDelivery(2, "first-key"))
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

func TestSiteUndeclaredSettingsVersionStopsItsConnectionOnly(t *testing.T) {
	apps := newVersionedApps(t, false)
	account := apps.connect("Gazette account")

	registry := integrationexecutor.NewRegistry()
	require.NoError(t, registry.Register(readsOnlyNewest{integrationstest.NewVersionedMail(2)}.Provider()))
	router, err := providerexecutor.New(registry, nil, providerexecutor.Policy{Now: time.Now, CheckCompatibility: connections.CheckManifest})
	require.NoError(t, err)
	_, err = router.ListProviders(t.Context())
	require.NoError(t, err)
	apps.active.Router = router
	apps.sweep()

	require.Empty(t, router.Availability(integrationstest.VersionedMailProviderID), "the Provider stays available")
	read, err := apps.owner.SiteConnectionsGet(t.Context(), siteapi.SiteConnectionsGetParams{WorkspaceID: acme(), ConnectionID: account})
	require.NoError(t, err)
	assertSettingsFault(t, siteapi.ConnectionSettingsFaultUnsupportedVersion, read.Standing)
}
