package site_test

import (
	"context"
	"encoding/json"
	"net/http"
	"sync"
	"testing"

	"github.com/brianvoe/gofakeit/v7"
	providerexec "github.com/getsphericon/integrations"
	v1 "github.com/getsphericon/integrations/gen/integration/v1"
	"github.com/getsphericon/integrations/integrationstest"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// extendedMail is the VersionedMail adapter of one settings version, in the release that knows the
// optional fields added without raising it, or in the one before. It keeps what each call was given.
type extendedMail struct {
	*integrationstest.VersionedMail

	extended bool
	mu       sync.Mutex
	sends    []*v1.SendEmailRequest
	checks   []*v1.CheckConnectionRequest
}

func (p *extendedMail) Provider() providerexec.Provider {
	provider := p.VersionedMail.Provider()
	provider.Manifest = p.Manifest()
	provider.Connection, provider.Email = p, p
	return provider
}

// withSetting is the schema of settings with one more.
func withSetting(schema, name string, setting map[string]any) string {
	var document map[string]any
	lo.Must0(json.Unmarshal([]byte(schema), &document))
	settings, _ := document["properties"].(map[string]any)
	document["properties"] = lo.Assign(settings, map[string]any{name: setting})
	return string(lo.Must(json.Marshal(document)))
}

func (p *extendedMail) Manifest() *v1.ProviderManifest {
	manifest := p.VersionedMail.Manifest()
	if p.extended {
		text := map[string]any{"type": "string"}
		manifest.AccountSchemaJson = withSetting(manifest.GetAccountSchemaJson(), "region", text)
		use := v1.Capability_CAPABILITY_EMAIL_SEND.String()
		manifest.UseSchemasJson[use] = withSetting(manifest.GetUseSchemasJson()[use], "footer", text)
	}
	return manifest
}

func (p *extendedMail) SendEmail(ctx context.Context, req *v1.SendEmailRequest) (*v1.SendEmailResponse, error) {
	p.mu.Lock()
	p.sends = append(p.sends, req)
	p.mu.Unlock()
	return p.VersionedMail.SendEmail(ctx, req)
}

func (p *extendedMail) CheckConnection(ctx context.Context, req *v1.CheckConnectionRequest) (*v1.CheckConnectionResponse, error) {
	p.mu.Lock()
	p.checks = append(p.checks, req)
	p.mu.Unlock()
	return p.VersionedMail.CheckConnection(ctx, req)
}

// release makes the app of one settings version that knows the optional fields, or not, the one reached.
func (a *versionedApps) release(extended bool) *extendedMail {
	a.t.Helper()
	adapter := &extendedMail{VersionedMail: integrationstest.NewVersionedMail(1), extended: extended}
	a.run(adapter.Provider())
	return adapter
}

// Replicas of two releases, and a rollback by one, serve the same account: an optional field one of
// them added raises no version, and the other neither stops the account over it nor loses it (ADR 0349).
func TestAnOlderReleaseDoesNotStopAnAccountOverAFieldItDoesNotKnow(t *testing.T) {
	for _, route := range []string{"embedded", "remote"} {
		t.Run(route, func(t *testing.T) {
			apps := newVersionedApps(t, route == "remote")
			apps.release(false)
			apps.sweep()
			owner := apps.env.SiteActor(t, fixtures.FootedOwnerEmail)
			params := siteapi.SiteConnectionsGetParams{WorkspaceID: eid(fixtures.FootedID), ConnectionID: eid(fixtures.ConnectionFootedID)}

			read, err := owner.SiteConnectionsGet(t.Context(), params)

			require.NoError(t, err)
			assert.Equal(t, int32(1), read.SettingsVersion)
			assertSettingsFault(t, "", read.Standing)
		})
	}
}

// Stored settings pass through the older release as they are.
func TestAFieldTheOlderReleaseDoesNotKnowIsSentWith(t *testing.T) {
	for _, route := range []string{"embedded", "remote"} {
		t.Run(route, func(t *testing.T) {
			apps := newVersionedApps(t, route == "remote")
			older := apps.release(false)
			api, form := receiptOf(t, apps.env, fixtures.FootedID)

			// test writes: the send is the operation under test.
			sent, err := api.EmailsSend(t.Context(), form, externalapi.EmailsSendParams{})

			require.NoError(t, err)
			assert.Equal(t, externalapi.MessageDeliveryStateSent, sent.DeliveryState)
			deliveries := older.Deliveries()
			require.Equal(t, []integrationstest.VersionedDelivery{versionedDelivery(1, "first-key")}, deliveries)
			assert.Equal(t, "north", older.sends[0].GetAccount().GetCredentials().GetValues()["region"])
			assert.Equal(t, "Acme Inc", older.sends[0].GetSettings()["footer"])
		})
	}
}

func TestAnOlderReleaseChecksWithAFieldItDoesNotKnow(t *testing.T) {
	for _, route := range []string{"embedded", "remote"} {
		t.Run(route, func(t *testing.T) {
			apps := newVersionedApps(t, route == "remote")
			older := apps.release(false)
			owner := apps.env.SiteActor(t, fixtures.FootedOwnerEmail)
			params := siteapi.SiteConnectionsCheckParams{WorkspaceID: eid(fixtures.FootedID), ConnectionID: eid(fixtures.ConnectionFootedID)}

			report, err := owner.SiteConnectionsCheck(t.Context(), params)

			require.NoError(t, err)
			assert.Equal(t, siteapi.ConnectionCheckStateAvailable, report.Access)
			require.NotEmpty(t, older.checks)
			assert.Equal(t, "north", older.checks[0].GetAccount().GetCredentials().GetValues()["region"])
		})
	}
}

func TestSiteIntegrationsGetShowsTheOptionalFieldsItsReleaseKnows(t *testing.T) {
	for _, route := range []string{"embedded", "remote"} {
		for name, tc := range map[string]struct {
			extended bool
			want     siteapi.SiteSenderValues
		}{
			"the older": {false, siteapi.SiteSenderValues{"from": versionedSenderAddress, "byline": "Acme Gazette", "pool": "shared"}},
			"the newer": {true, siteapi.SiteSenderValues{"from": versionedSenderAddress, "byline": "Acme Gazette", "pool": "shared", "footer": "Acme Inc"}},
		} {
			t.Run(route+" "+name, func(t *testing.T) {
				apps := newVersionedApps(t, route == "remote")
				apps.release(tc.extended)
				owner := apps.env.SiteActor(t, fixtures.FootedOwnerEmail)
				params := siteapi.SiteIntegrationsGetParams{WorkspaceID: eid(fixtures.FootedID), IntegrationID: eid(fixtures.IntegrationFootedID)}

				sender, err := owner.SiteIntegrationsGet(t.Context(), params)

				require.NoError(t, err)
				assert.Equal(t, tc.want, sender.Config.OneOf.SiteGenericConfig.Values)
			})
		}
	}
}

// An edit through the older release loses none of the fields it does not know.
func TestSiteIntegrationsSaveCredentialsKeepsAFieldTheOlderReleaseDoesNotKnow(t *testing.T) {
	for _, route := range []string{"embedded", "remote"} {
		t.Run(route, func(t *testing.T) {
			apps := newVersionedApps(t, route == "remote")
			apps.release(false)
			owner := apps.env.SiteActor(t, fixtures.FootedOwnerEmail)
			params := siteapi.SiteIntegrationsSaveCredentialsParams{WorkspaceID: eid(fixtures.FootedID), IntegrationID: eid(fixtures.IntegrationFootedID)}
			form := senderForm(fixtures.ConnectionFootedID, siteapi.SiteSenderValues{"from": versionedSenderAddress, "byline": "Acme Weekly", "pool": "shared"})

			_, err := owner.SiteIntegrationsSaveCredentials(t.Context(), form, params)

			require.NoError(t, err)
			apps.release(true)
			saved, version := apps.sender(fixtures.FootedID, fixtures.IntegrationFootedID), apps.storedVersion(fixtures.ConnectionFootedID)
			assert.Equal(t, map[string]string{"from": versionedSenderAddress, "byline": "Acme Weekly", "pool": "shared", "footer": "Acme Inc"}, saved.Config.Generic.Values)
			assert.Equal(t, uint32(1), version)
		})
	}
}

func TestSiteConnectionsUpdateKeepsAFieldTheOlderReleaseDoesNotKnow(t *testing.T) {
	for _, route := range []string{"embedded", "remote"} {
		t.Run(route, func(t *testing.T) {
			apps := newVersionedApps(t, route == "remote")
			apps.release(false)
			owner := apps.env.SiteActor(t, fixtures.FootedOwnerEmail)
			params := siteapi.SiteConnectionsUpdateParams{WorkspaceID: eid(fixtures.FootedID), ConnectionID: eid(fixtures.ConnectionFootedID)}
			form := fakeConnectionForm(gofakeit.New(1))
			form.Authorization = siteapi.NewOptConnectionAuthorizationInput(testhelper.SiteAccess(nil, map[string]string{"key": "second-key"}))

			updated, err := owner.SiteConnectionsUpdate(t.Context(), form, params)

			require.NoError(t, err)
			assert.Equal(t, int32(1), updated.SettingsVersion)
			authorization := apps.authorization(fixtures.ConnectionFootedID)
			assert.Equal(t, map[string]string{"server": "eu", "key": "second-key", "region": "north"}, authorization)
		})
	}
}

// What a Member submits is checked against the release that takes it.
func TestSiteConnectionsUpdateRefusesAFieldTheOlderReleaseDoesNotKnow(t *testing.T) {
	for _, route := range []string{"embedded", "remote"} {
		t.Run(route, func(t *testing.T) {
			apps := newVersionedApps(t, route == "remote")
			apps.release(false)
			owner := apps.env.SiteActor(t, fixtures.FootedOwnerEmail)
			params := siteapi.SiteConnectionsUpdateParams{WorkspaceID: eid(fixtures.FootedID), ConnectionID: eid(fixtures.ConnectionFootedID)}
			form := fakeConnectionForm(gofakeit.New(1))
			form.Authorization = siteapi.NewOptConnectionAuthorizationInput(testhelper.SiteAccess(map[string]string{"region": "south"}, nil))

			_, err := owner.SiteConnectionsUpdate(t.Context(), form, params)

			testhelper.SiteRefusal(t, err, http.StatusBadRequest)
			kept, authorization := apps.env.Unscoped.Connection.GetX(t.Context(), fixtures.ConnectionFootedID), apps.authorization(fixtures.ConnectionFootedID)
			assert.Equal(t, "Footed account", kept.Name)
			assert.Equal(t, map[string]string{"server": "eu", "key": "first-key", "region": "north"}, authorization)
		})
	}
}

func TestSiteIntegrationsSaveCredentialsRefusesAFieldTheOlderReleaseDoesNotKnow(t *testing.T) {
	for _, route := range []string{"embedded", "remote"} {
		t.Run(route, func(t *testing.T) {
			apps := newVersionedApps(t, route == "remote")
			apps.release(false)
			owner := apps.env.SiteActor(t, fixtures.FootedOwnerEmail)
			params := siteapi.SiteIntegrationsSaveCredentialsParams{WorkspaceID: eid(fixtures.FootedID), IntegrationID: eid(fixtures.IntegrationFootedID)}
			form := senderForm(fixtures.ConnectionFootedID, siteapi.SiteSenderValues{"from": versionedSenderAddress, "byline": "Acme Weekly", "pool": "shared", "footer": "Other"})

			_, err := owner.SiteIntegrationsSaveCredentials(t.Context(), form, params)

			testhelper.SiteRefusal(t, err, http.StatusBadRequest)
			apps.release(true)
			kept := apps.sender(fixtures.FootedID, fixtures.IntegrationFootedID)
			assert.Equal(t, map[string]string{"from": versionedSenderAddress, "byline": "Acme Gazette", "pool": "shared", "footer": "Acme Inc"}, kept.Config.Generic.Values)
		})
	}
}

// deskEnv is an app that serves the support desk, where Harbor subscribed its closed tickets.
func deskEnv(t *testing.T) (*testhelper.TestEnv, *integrationstest.ManagedSupportDesk) {
	t.Helper()
	desk := &integrationstest.ManagedSupportDesk{}
	return testhelper.Setup(t, managedSupportDeskExecution(t, desk), testhelper.Committed()), desk
}

// A subscription's parameters are stored settings too: one an older release does not know is no fault.
func TestAnOlderReleaseDoesNotStopASubscriptionParameterItDoesNotKnow(t *testing.T) {
	env, desk := deskEnv(t)
	older := desk.Manifest()
	older.DataSource.SubscriptionTopics[0].ParametersSchemaJson = `{"type":"object","additionalProperties":false,"properties":{}}`
	// test writes: a sequence under test, the job of the older release, which must not stop the account.
	review(t.Context(), t, env, env.Cipher, testhelper.RunningOnly(t, older))
	owner := env.SiteActor(t, fixtures.HarborOwnerEmail)
	params := siteapi.SiteConnectionsGetParams{WorkspaceID: eid(fixtures.HarborID), ConnectionID: eid(fixtures.ConnectionHarborDeskID)}

	read, err := owner.SiteConnectionsGet(t.Context(), params)

	require.NoError(t, err)
	assertSettingsFault(t, "", read.Standing)
}

func TestAnOlderReleaseEditsASubscriptionAroundAParameterItDoesNotKnow(t *testing.T) {
	env, _ := deskEnv(t)
	owner := env.SiteActor(t, fixtures.HarborOwnerEmail)
	params := siteapi.SiteConnectionsPutTopicSubscriptionParams{WorkspaceID: eid(fixtures.HarborID), ConnectionID: eid(fixtures.ConnectionHarborDeskID), TopicID: "ticket-closed"}
	form := &siteapi.SiteTopicSubscriptionChange{Active: true, Parameters: siteapi.TopicParameters{"queue": "priority"}}

	changed, err := owner.SiteConnectionsPutTopicSubscription(t.Context(), form, params)

	require.NoError(t, err)
	assert.Equal(t, siteapi.TopicSubscriptionStateActive, changed.State)
	kept := env.Unscoped.ConnectionTopicSubscription.GetX(t.Context(), fixtures.TopicSubscriptionHarborDeskID)
	assert.Equal(t, map[string]string{"queue": "priority", "tier": "gold"}, kept.Parameters)
}
