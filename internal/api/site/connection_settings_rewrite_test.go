package site_test

import (
	"context"
	"testing"
	"time"

	providerexec "github.com/getsphericon/integrations"
	integrationexecutor "github.com/getsphericon/integrations/executor"
	v1 "github.com/getsphericon/integrations/gen/integration/v1"
	"github.com/getsphericon/integrations/integrationstest"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/sending/connections"
	"github.com/getsphericon/sphericon/internal/domain/sending/integrations"
	"github.com/getsphericon/sphericon/internal/domain/sending/providercatalog"
	"github.com/getsphericon/sphericon/internal/infra/providerexecutor"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// translatingMail is the VersionedMail adapter with a test's hand in its translations: before answers
// in place of the adapter when it returns anything.
type translatingMail struct {
	*integrationstest.VersionedMail

	before func(*v1.MigrateSettingsRequest) (*v1.MigrateSettingsResponse, error)
}

func (p *translatingMail) Provider() providerexec.Provider {
	provider := p.VersionedMail.Provider()
	provider.Settings = p
	return provider
}

func (p *translatingMail) MigrateSettings(ctx context.Context, req *v1.MigrateSettingsRequest) (*v1.MigrateSettingsResponse, error) {
	if p.before != nil {
		if out, err := p.before(req); out != nil || err != nil {
			return out, err
		}
	}
	return p.VersionedMail.MigrateSettings(ctx, req)
}

// translating makes the app that writes version 2 the one the apps reach, its translations in the
// test's hand.
func (a *versionedApps) translating() *translatingMail {
	adapter := &translatingMail{VersionedMail: integrationstest.NewVersionedMail(2)}
	a.run(adapter.Provider())
	return adapter
}

// sweep runs the background job over the stored settings.
func (a *versionedApps) sweep() {
	a.t.Helper()
	a.env.EnqueueJob(a.t, jobs.SweepConnectionSettingsArgs{})
	a.env.PerformEnqueuedJobs(a.t, jobs.SweepConnectionSettingsArgs{})
}

// another adds a second account, with no default sender.
func (a *versionedApps) another(key, address string) siteapi.EntityID {
	a.t.Helper()
	// test writes: connecting through the app of one version is the operation under test.
	account, err := a.owner.SiteConnectionsCreate(a.t.Context(), &siteapi.SiteCreateConnectionInput{
		ProviderID: integrationstest.VersionedMailProviderID, Name: siteapi.Name(address),
		Authorization: siteapi.ConnectionSettings{"server": "eu", "key": key},
		Sender: firstSenderOf(integrationstest.VersionedMailProviderID, siteapi.IntegrationChannelEmail,
			siteapi.SiteSenderValues{"from": address, "byline": "Acme Offers", "pool": "shared"}),
	}, siteapi.SiteConnectionsCreateParams{WorkspaceID: acme()})
	require.NoError(a.t, err)
	return account.ID
}

// authorizeAgain saves a second key for the account.
func (a *versionedApps) authorizeAgain(account siteapi.EntityID) {
	a.t.Helper()
	// test writes: the authorization saved while the job translates the one before it.
	_, err := a.owner.SiteConnectionsUpdate(a.t.Context(), &siteapi.SiteUpdateConnectionInput{
		Name: "Gazette account", Authorization: siteapi.NewOptConnectionSettings(siteapi.ConnectionSettings{"apiKey": "second-key"}),
	}, siteapi.SiteConnectionsUpdateParams{WorkspaceID: acme(), ConnectionID: account})
	require.NoError(a.t, err)
}

// assertStored asserts the settings version the account is stored in and the fault of its settings.
func (a *versionedApps) assertStored(account siteapi.EntityID, version int32, fault siteapi.ConnectionSettingsFault) {
	a.t.Helper()
	read, err := a.owner.SiteConnectionsGet(a.t.Context(), siteapi.SiteConnectionsGetParams{WorkspaceID: acme(), ConnectionID: account})
	require.NoError(a.t, err)
	assert.Equal(a.t, version, read.SettingsVersion)
	assertSettingsFault(a.t, fault, read.Standing)
}

func TestActivatingAManifestChangesNoConnection(t *testing.T) {
	apps := newVersionedApps(t, false)
	account := apps.connect("Gazette account")

	for _, adapter := range []providerexec.Provider{integrationstest.NewVersionedMail(2).Provider(), readsOnlyNewest{integrationstest.NewVersionedMail(2)}.Provider()} {
		registry := integrationexecutor.NewRegistry()
		require.NoError(t, registry.Register(adapter))
		router, err := providerexecutor.New(registry, nil, providerexecutor.Policy{Now: time.Now, CheckCompatibility: connections.CheckManifest})
		require.NoError(t, err)
		_, err = router.ListProviders(t.Context())
		require.NoError(t, err)
		apps.active.Router = router

		require.Empty(t, router.Availability(integrationstest.VersionedMailProviderID))
		apps.assertStored(account, 1, "")
	}
}

func TestSettingsSweepRewritesEveryOlderAccountWhileItSends(t *testing.T) {
	for _, route := range []string{"embedded", "remote"} {
		t.Run(route, func(t *testing.T) {
			apps := newVersionedApps(t, route == "remote")
			account := apps.connect("Gazette account")
			second := apps.another("other-key", "offers@mail.acme.com")

			adapter := integrationstest.NewVersionedMail(2)
			during := &translatingMail{VersionedMail: adapter}
			apps.run(during.Provider())
			apps.assertSends(adapter, versionedDelivery(1, "first-key"))
			sent := false
			during.before = func(req *v1.MigrateSettingsRequest) (*v1.MigrateSettingsResponse, error) {
				if !sent && req.GetSettings()["key"] == "first-key" {
					sent = true
					apps.assertSends(adapter, versionedDelivery(1, "first-key"))
				}
				return nil, nil
			}
			apps.sweep()
			require.True(t, sent, "the job translated the account")

			apps.assertStored(account, 2, "")
			apps.assertStored(second, 2, "")
			_, config := apps.sender(second)
			assert.Equal(t, "offers@mail.acme.com", config.Values["mailbox"])
			older := versionedDelivery(1, "first-key")
			assert.Equal(t, []integrationstest.VersionedDelivery{older, older}, adapter.Deliveries(), "the job sends nothing")
			apps.assertSends(adapter, versionedDelivery(2, "first-key"))

			// A rollback: the older app's job leaves the newer rows, which it reads, as they are.
			rolledBack := apps.app(1)
			apps.sweep()
			apps.assertStored(account, 2, "")
			apps.assertSends(rolledBack, versionedDelivery(2, "first-key"))
		})
	}
}

func TestSettingsSweepKeepsAnEditSavedMeanwhile(t *testing.T) {
	cases := map[string]struct {
		edit        func(*versionedApps, siteapi.EntityID)
		key, byline string
	}{
		"authorization": {edit: (*versionedApps).authorizeAgain, key: "second-key", byline: "Acme Gazette"},
		"sender": {
			edit: func(a *versionedApps, account siteapi.EntityID) {
				a.saveSender(account, siteapi.SiteSenderValues{"byline": "Acme Weekly"})
			},
			key: "first-key", byline: "Acme Weekly",
		},
	}
	for name, edited := range cases {
		t.Run(name, func(t *testing.T) {
			apps := newVersionedApps(t, false)
			account := apps.connect("Gazette account")
			adapter := apps.translating()
			adapter.before = func(*v1.MigrateSettingsRequest) (*v1.MigrateSettingsResponse, error) {
				adapter.before = nil
				edited.edit(apps, account)
				return nil, nil
			}
			apps.sweep()

			apps.assertStored(account, 2, "")
			apps.assertSends(adapter.VersionedMail, versionedDelivery(2, edited.key))
			_, config := apps.sender(account)
			assert.Equal(t, edited.byline, config.Values["byline"])
		})
	}
}

func TestSettingsSweepStopsOnlyTheAccountItCannotTranslate(t *testing.T) {
	apps := newVersionedApps(t, false)
	broken := apps.another("broken-key", "offers@mail.acme.com")
	account := apps.connect("Gazette account")
	adapter := apps.translating()
	adapter.before = func(req *v1.MigrateSettingsRequest) (*v1.MigrateSettingsResponse, error) {
		if req.GetSettings()["key"] == "broken-key" {
			return &v1.MigrateSettingsResponse{Issue: &v1.Issue{Kind: v1.IssueKind_ISSUE_KIND_SETUP_REQUIRED}}, nil
		}
		return nil, nil
	}
	apps.sweep()

	apps.assertStored(broken, 1, siteapi.ConnectionSettingsFaultInvalid)
	apps.assertStored(account, 2, "")
}

// deafExecutor declares its manifests and answers no translation, as one that went away does.
type deafExecutor struct{ providerexec.Executor }

func (deafExecutor) MigrateSettings(context.Context, *v1.MigrateSettingsRequest) (*v1.MigrateSettingsResponse, error) {
	return nil, status.Error(codes.Unavailable, "no connection")
}

func TestSettingsSweepSaysNothingOfARowItsExecutorDoesNotAnswerFor(t *testing.T) {
	answers := map[string]func(*versionedApps){
		"temporarily unavailable": func(a *versionedApps) {
			a.translating().before = func(*v1.MigrateSettingsRequest) (*v1.MigrateSettingsResponse, error) {
				return &v1.MigrateSettingsResponse{Issue: &v1.Issue{Kind: v1.IssueKind_ISSUE_KIND_TEMPORARILY_UNAVAILABLE}}, nil
			}
		},
		"unreachable": func(a *versionedApps) {
			registry := integrationexecutor.NewRegistry()
			require.NoError(a.t, registry.Register(integrationstest.NewVersionedMail(2).Provider()))
			router, err := providerexecutor.New(integrationexecutor.NewRegistry(),
				map[string]providerexec.Executor{"remote": deafExecutor{integrationstest.Remote(a.t, registry)}},
				providerexecutor.Policy{Now: time.Now, Routes: map[string]string{integrationstest.VersionedMailProviderID: "remote"}})
			require.NoError(a.t, err)
			a.active.Router = router
		},
	}
	for name, answer := range answers {
		t.Run(name, func(t *testing.T) {
			apps := newVersionedApps(t, false)
			account := apps.connect("Gazette account")
			answer(apps)
			apps.sweep()
			apps.assertStored(account, 1, "")

			apps.app(2)
			apps.sweep()
			apps.assertStored(account, 2, "")
		})
	}
}

func TestSettingsSweepStoppedInTheMiddleGoesOnWithWhatIsLeft(t *testing.T) {
	apps := newVersionedApps(t, false)
	first := apps.connect("Gazette account")
	second := apps.another("other-key", "offers@mail.acme.com")
	adapter := apps.translating()
	ctx, stop := context.WithCancel(t.Context())
	defer stop()
	adapter.before = func(req *v1.MigrateSettingsRequest) (*v1.MigrateSettingsResponse, error) {
		if req.GetSettings()["key"] == "other-key" {
			stop()
		}
		return nil, nil
	}
	// test writes: a job cancelled between two accounts, as a stop of the app cancels it.
	err := settingsJudge(apps.env, apps.env.Cipher, apps.active).ReviewSettings(ctx, apps.env.Unscoped)
	require.ErrorIs(t, err, context.Canceled)
	apps.assertStored(first, 2, "")
	apps.assertStored(second, 1, "")

	adapter.before = nil
	apps.sweep()
	apps.assertStored(second, 2, "")
}

// A pass over rows it has nothing to write to opens no transaction: it would take one of the
// Instance for every Connection, and the module here has none to give.
func TestSettingsSweepOpensNoTransactionWhenNothingChanged(t *testing.T) {
	apps := newVersionedApps(t, false)
	account := apps.connect("Gazette account")
	catalog := testhelper.Module[*providercatalog.Module](apps.env)
	accounts := connections.New(connections.Deps{Cipher: apps.env.Cipher, Catalog: catalog, Now: time.Now, Executor: apps.active})
	senders := integrations.New(nil, apps.env.Cipher, accounts, catalog, time.Now, integrations.Config{})

	// test writes: the background job over settings already judged is the operation under test.
	err := senders.ReviewSettings(t.Context(), apps.env.Unscoped)

	require.NoError(t, err)
	apps.assertStored(account, 1, "")
}
