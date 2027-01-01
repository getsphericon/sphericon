package site_test

import (
	"context"
	"net/http"
	"testing"

	"github.com/brianvoe/gofakeit/v7"
	providerexec "github.com/getsphericon/integrations"
	v1 "github.com/getsphericon/integrations/gen/integration/v1"
	"github.com/getsphericon/integrations/integrationstest"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/scoped"
	externalapi "github.com/getsphericon/sphericon/gen/external"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/sending/integrations"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
)

// readsNewest runs the release that no longer reads version 1.
func (a *versionedApps) readsNewest() *integrationstest.VersionedMail {
	a.t.Helper()
	newer := integrationstest.NewVersionedMail(2)
	a.run(readsOnlyNewest{newer}.Provider())
	return newer
}

func TestSiteConnectionsUpdateRestoresAnAccountOfAVersionNoLongerRead(t *testing.T) {
	for _, route := range []string{"embedded", "remote"} {
		t.Run(route, func(t *testing.T) {
			apps := newVersionedApps(t, route == "remote")
			apps.readsNewest()
			owner := apps.env.SiteActor(t, fixtures.GazetteOwnerEmail)
			params := siteapi.SiteConnectionsUpdateParams{WorkspaceID: eid(fixtures.GazetteID), ConnectionID: eid(fixtures.ConnectionGazetteStoppedID)}
			form := fakeConnectionForm(gofakeit.New(1))
			form.Authorization = siteapi.NewOptConnectionAuthorizationInput(testhelper.SiteAccess(map[string]string{"server": "eu"}, map[string]string{"apiKey": "second-key"}))

			updated, err := owner.SiteConnectionsUpdate(t.Context(), form, params)

			require.NoError(t, err)
			assert.Equal(t, int32(2), updated.SettingsVersion)
			assertSettingsFault(t, "", updated.Standing)
			authorization := apps.authorization(fixtures.ConnectionGazetteStoppedID)
			assert.Equal(t, map[string]string{"server": "eu", "apiKey": "second-key"}, authorization)
		})
	}
}

// The new authorization says nothing of the sender's own settings, which are still of the old version.
func TestSiteNewAuthorizationHoldsASenderOfAVersionNoLongerRead(t *testing.T) {
	for _, route := range []string{"embedded", "remote"} {
		for name, passes := range map[string]int{"at once": 0, "after the job has passed": 1} {
			t.Run(route+" "+name, func(t *testing.T) {
				apps := newVersionedApps(t, route == "remote")
				newer := apps.readsNewest()
				for range passes {
					apps.sweep()
				}
				api, form := receiptOf(t, apps.env, fixtures.OutgrownID)

				// test writes: the send is the operation under test.
				_, err := api.EmailsSend(t.Context(), form, externalapi.EmailsSendParams{})

				testhelper.ExternalRefusal(t, err, http.StatusBadRequest)
				deliveries := newer.Deliveries()
				assert.Empty(t, deliveries)
			})
		}
	}
}

func TestSiteIntegrationsGetWarnsOfASenderOfAVersionNoLongerRead(t *testing.T) {
	for _, route := range []string{"embedded", "remote"} {
		t.Run(route, func(t *testing.T) {
			apps := newVersionedApps(t, route == "remote")
			apps.readsNewest()
			owner := apps.env.SiteActor(t, fixtures.OutgrownOwnerEmail)
			params := siteapi.SiteIntegrationsGetParams{WorkspaceID: eid(fixtures.OutgrownID), IntegrationID: eid(fixtures.IntegrationOutgrownID)}

			sender, err := owner.SiteIntegrationsGet(t.Context(), params)

			require.NoError(t, err)
			codes := lo.Map(sender.Warnings, func(w siteapi.SenderWarning, _ int) siteapi.SenderWarningCode { return w.Code })
			assert.Equal(t, []siteapi.SenderWarningCode{siteapi.SenderWarningCodeSettingsOutdated}, codes)
		})
	}
}

func TestSiteIntegrationsSaveCredentialsOfASenderOfAVersionNoLongerRead(t *testing.T) {
	for _, route := range []string{"embedded", "remote"} {
		t.Run(route, func(t *testing.T) {
			apps := newVersionedApps(t, route == "remote")
			apps.readsNewest()
			owner := apps.env.SiteActor(t, fixtures.OutgrownOwnerEmail)
			params := siteapi.SiteIntegrationsSaveCredentialsParams{WorkspaceID: eid(fixtures.OutgrownID), IntegrationID: eid(fixtures.IntegrationOutgrownID)}
			form := senderForm(fixtures.ConnectionOutgrownID, siteapi.SiteSenderValues{"mailbox": versionedSenderAddress, "byline": "Acme Gazette", "pool": "shared"})

			sender, err := owner.SiteIntegrationsSaveCredentials(t.Context(), form, params)

			require.NoError(t, err)
			assert.Empty(t, sender.Warnings)
			stored := storedSenderConfigOf(t, apps.env, fixtures.IntegrationOutgrownID)
			assert.Equal(t, uint32(2), stored.SettingsVersion)
			assert.Equal(t, map[string]string{"mailbox": versionedSenderAddress, "byline": "Acme Gazette", "pool": "shared"}, stored.Values)
		})
	}
}

// olderLetters is a second sender as the release that writes version 1 saves it.
var olderLetters = map[string]string{"from": "letters@mail.acme.com", "byline": "Acme Letters", "pool": "shared"}

// A release that writes the older version adds a sender while the newer one rewrites the account.
func TestSiteSenderAddedDuringARewriteIsRewrittenToo(t *testing.T) {
	for _, route := range []string{"embedded", "remote"} {
		t.Run(route, func(t *testing.T) {
			apps := newVersionedApps(t, route == "remote")
			older := apps.active.Router
			adapter := apps.translating()
			newer := apps.active.Router
			var added integrations.View
			var saved error
			adapter.before = func(*v1.MigrateSettingsRequest) (*v1.MigrateSettingsResponse, error) {
				adapter.before = nil
				apps.active.Router = older
				sender, account := senderOf(integrationstest.VersionedMailProviderID, channels.Email, olderLetters), int64(fixtures.ConnectionGazetteID)
				sender.Config.Generic.ConnectionID = &account
				// test writes: a sequence under test, a sender saved in the middle of the job's rewrite.
				added, saved = testhelper.Module[*integrations.Module](apps.env).Create(t.Context(), scoped.New(apps.env.DB, fixtures.GazetteID), *sender)
				apps.active.Router = newer
				return nil, nil
			}
			apps.sweep()
			require.NoError(t, saved)
			apps.sweep()
			owner := apps.env.SiteActor(t, fixtures.GazetteOwnerEmail)
			params := siteapi.SiteIntegrationsGetParams{WorkspaceID: eid(fixtures.GazetteID), IntegrationID: eid(added.Row.ID)}

			sender, err := owner.SiteIntegrationsGet(t.Context(), params)

			require.NoError(t, err)
			assert.Equal(t, siteapi.SiteSenderValues{"mailbox": "letters@mail.acme.com", "byline": "Acme Letters", "pool": "shared"}, sender.Config.OneOf.SiteGenericConfig.Values)
			assert.Empty(t, sender.Warnings)
			version := apps.storedVersion(fixtures.ConnectionGazetteID)
			assert.Equal(t, uint32(2), version)
		})
	}
}

// hookedChecks is the adapter with every account check in the test's hand.
type hookedChecks struct {
	*integrationstest.VersionedMail

	during func()
}

func (p *hookedChecks) Provider() providerexec.Provider {
	provider := p.VersionedMail.Provider()
	provider.Connection = p
	return provider
}

func (p *hookedChecks) CheckConnection(ctx context.Context, req *v1.CheckConnectionRequest) (*v1.CheckConnectionResponse, error) {
	if during := p.during; during != nil {
		p.during = nil
		during()
	}
	return p.VersionedMail.CheckConnection(ctx, req)
}

// The rewrite commits after the older release encoded a sender and before it stored it.
func TestSiteSenderEncodedBeforeARewriteIsRefused(t *testing.T) {
	apps := newVersionedApps(t, false)
	owner := apps.env.SiteActor(t, fixtures.GazetteOwnerEmail)
	older := &hookedChecks{VersionedMail: integrationstest.NewVersionedMail(1)}
	apps.app(2)
	newerRouter := apps.active.Router
	apps.run(older.Provider())
	olderRouter := apps.active.Router
	older.during = func() {
		apps.active.Router = newerRouter
		apps.sweep()
		apps.active.Router = olderRouter
	}
	params := siteapi.SiteIntegrationsCreateParams{WorkspaceID: eid(fixtures.GazetteID)}
	config := genericEmailSender(integrationstest.VersionedMailProviderID, eid(fixtures.ConnectionGazetteID), "")
	config.Values = olderLetters
	form := fakeNewSenderForm(gofakeit.New(1), config)

	_, err := owner.SiteIntegrationsCreate(t.Context(), form, params)

	testhelper.SiteRefusal(t, err, http.StatusConflict)
	apps.active.Router = newerRouter
	version, addresses := apps.storedVersion(fixtures.ConnectionGazetteID), senderAddresses(accountSenders(t, apps.env, fixtures.GazetteID, fixtures.ConnectionGazetteID))
	assert.Equal(t, uint32(2), version)
	assert.Equal(t, []string{versionedSenderAddress}, addresses)
}
