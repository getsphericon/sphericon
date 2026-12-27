package site_test

import (
	"context"
	"net/http"
	"testing"

	providerexec "github.com/getsphericon/integrations"
	v1 "github.com/getsphericon/integrations/gen/integration/v1"
	"github.com/getsphericon/integrations/integrationstest"
	"github.com/go-faster/jx"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// assertSendWaits asserts a send through the account's sender is refused for its settings and that
// the adapter was given nothing.
func (a *versionedApps) assertSendWaits(adapter *integrationstest.VersionedMail) {
	a.t.Helper()
	before := adapter.Deliveries()
	// test writes: observe that nothing goes out.
	_, err := a.env.ExternalScoped(a.t, apitokens.ScopeEmailsSend).EmailsSend(a.t.Context(), &externalapi.SendTransactionalEmailInput{
		TemplateID: testhelper.EID[externalapi.EntityID](fixtures.TemplateWithVariablesID), Destination: "reader@example.com",
		Variables: externalapi.NewOptJSONObject(externalapi.JSONObject{"name": jx.Raw(`"Ada"`)}),
	}, externalapi.EmailsSendParams{})
	testhelper.ExternalRefusal(a.t, err, http.StatusBadRequest)
	assert.Equal(a.t, before, adapter.Deliveries())
}

func TestSiteNewAuthorizationHoldsASenderOfAVersionNoLongerRead(t *testing.T) {
	for _, route := range []string{"embedded", "remote"} {
		t.Run(route, func(t *testing.T) {
			apps := newVersionedApps(t, route == "remote")
			account := apps.connect("Gazette account")

			newer := integrationstest.NewVersionedMail(2)
			apps.run(readsOnlyNewest{newer}.Provider())
			apps.sweep()
			apps.assertStored(account, 1, siteapi.ConnectionSettingsFaultUnsupportedVersion)

			// test writes: the new authorization the stopped Connection takes.
			_, err := apps.owner.SiteConnectionsUpdate(t.Context(), &siteapi.SiteUpdateConnectionInput{
				Name: "Gazette account", Authorization: siteapi.NewOptConnectionSettings(siteapi.ConnectionSettings{"server": "eu", "apiKey": "second-key"}),
			}, siteapi.SiteConnectionsUpdateParams{WorkspaceID: acme(), ConnectionID: account})
			require.NoError(t, err)

			apps.assertSendWaits(newer)
			apps.sweep()
			apps.assertStored(account, 2, "")
			apps.assertSendWaits(newer)
			sender, _ := apps.sender(account)
			assert.Equal(t, []siteapi.SenderWarningCode{siteapi.SenderWarningCodeSettingsOutdated}, warningCodes(&sender))

			apps.saveSender(account, siteapi.SiteSenderValues{"mailbox": versionedSenderAddress})
			apps.assertSends(newer, versionedDelivery(2, "second-key"))
			sender, _ = apps.sender(account)
			assert.Empty(t, sender.Warnings)
		})
	}
}

// A release that writes the older version adds a sender while the newer one rewrites the account.
func TestSiteSenderAddedDuringARewriteIsRewrittenToo(t *testing.T) {
	for _, route := range []string{"embedded", "remote"} {
		t.Run(route, func(t *testing.T) {
			apps := newVersionedApps(t, route == "remote")
			account := apps.connect("Gazette account")
			older := apps.active.Router
			adapter := apps.translating()
			newer := apps.active.Router
			var added siteapi.EntityID
			adapter.before = func(*v1.MigrateSettingsRequest) (*v1.MigrateSettingsResponse, error) {
				adapter.before = nil
				apps.active.Router = older
				config := emailSenderInput(integrationstest.VersionedMailProviderID, account, "")
				config.OneOf.SiteGenericConfigInput.Values = siteapi.SiteSenderValues{"from": "offers@mail.acme.com", "byline": "Acme Offers", "pool": "shared"}
				// test writes: the sender the older release saves meanwhile.
				created, err := apps.owner.SiteIntegrationsCreate(t.Context(), &siteapi.SiteCreateIntegrationInput{Config: config},
					siteapi.SiteIntegrationsCreateParams{WorkspaceID: acme()})
				require.NoError(t, err)
				added = created.ID
				apps.active.Router = newer
				return nil, nil
			}

			apps.sweep()
			apps.sweep()

			apps.assertStored(account, 2, "")
			read, err := apps.owner.SiteIntegrationsGet(t.Context(), siteapi.SiteIntegrationsGetParams{WorkspaceID: acme(), IntegrationID: added})
			require.NoError(t, err)
			config, ok := read.Config.OneOf.GetSiteGenericConfig()
			require.True(t, ok)
			assert.Equal(t, "offers@mail.acme.com", config.Values["mailbox"])
			assert.Empty(t, read.Warnings)
			apps.assertSends(adapter.VersionedMail, versionedDelivery(2, "first-key"))
		})
	}
}

func warningCodes(sender *siteapi.SiteIntegrationResource) []siteapi.SenderWarningCode {
	return lo.Map(sender.Warnings, func(w siteapi.SenderWarning, _ int) siteapi.SenderWarningCode { return w.Code })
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
	account := apps.connect("Gazette account")
	older := &hookedChecks{VersionedMail: integrationstest.NewVersionedMail(1)}
	apps.run(older.Provider())
	olderRouter := apps.active.Router
	newer := apps.app(2)
	newerRouter := apps.active.Router
	apps.active.Router = olderRouter
	older.during = func() {
		apps.active.Router = newerRouter
		apps.sweep()
		apps.active.Router = olderRouter
	}
	config := emailSenderInput(integrationstest.VersionedMailProviderID, account, "")
	config.OneOf.SiteGenericConfigInput.Values = siteapi.SiteSenderValues{"from": "offers@mail.acme.com", "byline": "Acme Offers", "pool": "shared"}

	// test writes: the sender saved while the account is rewritten.
	_, err := apps.owner.SiteIntegrationsCreate(t.Context(), &siteapi.SiteCreateIntegrationInput{Config: config},
		siteapi.SiteIntegrationsCreateParams{WorkspaceID: acme()})

	testhelper.SiteRefusal(t, err, http.StatusConflict)
	apps.active.Router = newerRouter
	apps.assertStored(account, 2, "")
	apps.assertSends(newer, versionedDelivery(2, "first-key"))
}
