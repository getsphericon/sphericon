package providercatalog_test

import (
	"context"
	"errors"
	"testing"
	"testing/synctest"
	"time"

	providerexec "github.com/getsphericon/integrations"
	integrationexecutor "github.com/getsphericon/integrations/executor"
	integrationv1 "github.com/getsphericon/integrations/gen/integration/v1"
	"github.com/getsphericon/integrations/integrationstest"
	"github.com/getsphericon/integrations/providers/onesignal"
	"github.com/getsphericon/integrations/providers/segment"
	"github.com/getsphericon/integrations/providers/ses"
	"github.com/getsphericon/integrations/providers/vonage"
	"github.com/samber/lo"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/proto"

	"github.com/getsphericon/sphericon/internal/domain/sending/providercatalog"
	"github.com/getsphericon/sphericon/internal/infra/providerexecutor"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/providers"
)

type executorFixture struct {
	integrationexecutor.Registry

	manifest *integrationv1.ProviderManifest
}

func (e *executorFixture) ListProviders(context.Context) ([]*integrationv1.ProviderManifest, error) {
	return []*integrationv1.ProviderManifest{e.manifest}, nil
}

// catalogOf is the catalog of an Instance that runs the Provider of manifest, as it stands at each
// refresh.
func catalogOf(t *testing.T, manifest *integrationv1.ProviderManifest) *providercatalog.Module {
	t.Helper()
	router, err := providerexecutor.New(&executorFixture{manifest: manifest}, nil, providerexecutor.Policy{Now: time.Now})
	require.NoError(t, err)
	return providercatalog.New(router)
}

func TestAccountSetupValidatesFieldsFromVariantManifest(t *testing.T) {
	manifest := proto.CloneOf(vonage.New(nil, "").Manifest)
	manifest.AccountSchemaJson = `{
		"$schema":"https://json-schema.org/draft/2020-12/schema","type":"object","additionalProperties":false,"required":["apiKey","apiSecret","region"],
		"properties":{
			"apiKey":{"type":"string","writeOnly":true,"minLength":1},
			"apiSecret":{"type":"string","writeOnly":true,"minLength":1},
			"region":{"type":"string","oneOf":[{"const":"eu","title":"EU"},{"const":"us","title":"US"}]}
		}
	}`
	catalog := catalogOf(t, manifest)
	setup, err := catalog.AccountSetup(t.Context(), vonage.ID)
	require.NoError(t, err)
	values := map[string]string{"apiKey": "fixture-key", "apiSecret": "fixture-secret", "region": "other"}
	require.ErrorContains(t, setup.Account.Validate(values), "refused fields region")
	values["region"] = "eu"
	require.NoError(t, setup.Account.Validate(values))
}

// A connected SMS route has one setup flow, whatever the provider: Vonage's sender rule is the
// manifest's own, not one the app keeps for it.
func TestVonageSenderRuleComesFromItsManifest(t *testing.T) {
	catalog := catalogOf(t, vonage.New(nil, "").Manifest)
	entries, err := catalog.Entries(t.Context())
	require.NoError(t, err)
	entry, found := lo.Find(entries, func(e providercatalog.Entry) bool { return e.ProviderID == vonage.ID })
	require.True(t, found)
	require.Equal(t, providercatalog.SetupAccountSchema, entry.Setup)
	setup, err := catalog.AccountSetup(t.Context(), vonage.ID)
	require.NoError(t, err)
	for from, valid := range map[string]bool{
		"Acme": true, "+14155550100": true, "Acme Shop": true,
		"": false, "has!": false, "TwelveChars12": false, "+0123456": false,
	} {
		require.Equal(t, valid, setup.SMS.Validate(map[string]string{"from": from}) == nil, from)
	}
}

func TestSMSSenderUsesTheSchemaIdentity(t *testing.T) {
	manifest := proto.CloneOf(vonage.New(nil, "").Manifest)
	manifest.UseSchemasJson[integrationv1.Capability_CAPABILITY_SMS_SEND.String()] = `{
		"$schema":"https://json-schema.org/draft/2020-12/schema","type":"object","additionalProperties":false,
		"required":["senderAlias"],"x-identity":["senderAlias"],
		"properties":{"senderAlias":{"type":"string","minLength":1}}
	}`
	catalog := catalogOf(t, manifest)
	setup, err := catalog.AccountSetup(t.Context(), vonage.ID)
	require.NoError(t, err)
	values := map[string]string{"senderAlias": "Example"}
	require.NoError(t, setup.SMS.Validate(values))
	require.Equal(t, "Example", setup.SMS.Address(values))
}

// A topic may ask for nothing, an account may not: a schema taken for the one stays refused for the
// other.
func TestASchemaWithoutFieldsIsNoAccountSetup(t *testing.T) {
	const noFields = `{"type":"object","additionalProperties":false,"title":"No fields"}`
	require.NoError(t, providercatalog.ValidateTopicParameters(noFields, nil))

	manifest := proto.CloneOf(vonage.New(nil, "").Manifest)
	_, status := providercatalog.ManifestSetup(manifest)
	require.Equal(t, providercatalog.SetupAccountSchema, status)
	manifest.AccountSchemaJson = noFields
	_, status = providercatalog.ManifestSetup(manifest)
	require.Equal(t, providercatalog.SetupUnsupportedProvider, status)
}

func TestDiscoveryDeadlineKeepsLastCatalogVisible(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		remote := &slowCatalog{Executor: integrationexecutor.NewRegistry()}
		router, err := providerexecutor.New(integrationexecutor.NewRegistry(), map[string]providerexec.Executor{"remote": remote}, providerexecutor.Policy{Now: time.Now, Routes: map[string]string{"vonage": "remote"}})
		require.NoError(t, err)
		catalog := providercatalog.New(router)
		read := func() providercatalog.Entry {
			t.Helper()
			entries, err := catalog.Entries(t.Context())
			require.NoError(t, err)
			entry, found := lo.Find(entries, func(e providercatalog.Entry) bool { return e.ProviderID == vonage.ID })
			require.True(t, found)
			return entry
		}
		before := read()
		require.Equal(t, providercatalog.SetupAccountSchema, before.Setup)
		remote.stalled = true
		after := read()
		require.Equal(t, providercatalog.SetupExecutorUnavailable, after.Setup)
		require.Equal(t, before.AccountSchema, after.AccountSchema)
	})
}

type slowCatalog struct {
	providerexec.Executor

	stalled bool
}

func (s *slowCatalog) ListProviders(ctx context.Context) ([]*integrationv1.ProviderManifest, error) {
	if s.stalled {
		<-ctx.Done()
		return nil, ctx.Err()
	}
	return []*integrationv1.ProviderManifest{vonage.New(nil, "").Manifest}, nil
}

// A frontend page left while the catalog was read was logged as a fault of the server: the module
// answered that the catalog is unavailable, and not that the request was canceled.
func TestAnUnavailableCatalogKeepsItsCause(t *testing.T) {
	account := string(vonage.ID)
	for name, call := range map[string]func(ctx context.Context, catalog *providercatalog.Module) error{
		"the catalog": func(ctx context.Context, catalog *providercatalog.Module) error {
			_, err := catalog.Entries(ctx)
			return err
		},
		"a sender's options": func(ctx context.Context, catalog *providercatalog.Module) error {
			_, err := catalog.SenderOptions(ctx, &integrationv1.ListOptionsRequest{Account: &integrationv1.Account{ProviderId: account, Access: providerexec.ByCredentials(nil)}})
			return err
		},
		"consent forms": func(ctx context.Context, catalog *providercatalog.Module) error {
			_, err := catalog.ConsentForms(ctx, &integrationv1.ListConsentFormsRequest{Account: &integrationv1.Account{ProviderId: account, Access: providerexec.ByCredentials(nil)}})
			return err
		},
		"an authorization": func(ctx context.Context, catalog *providercatalog.Module) error {
			_, err := catalog.OAuth(ctx, &integrationv1.OAuthRequest{Account: &integrationv1.Account{ProviderId: account}})
			return err
		},
		"a topic subscription": func(ctx context.Context, catalog *providercatalog.Module) error {
			_, err := catalog.SetTopicSubscription(ctx, &integrationv1.TopicSubscriptionRequest{Account: &integrationv1.Account{ProviderId: account, Access: providerexec.ByCredentials(nil)}})
			return err
		},
	} {
		t.Run(name, func(t *testing.T) {
			router, err := providerexecutor.New(&canceledExecutor{executorFixture{manifest: vonage.New(nil, "").Manifest}}, nil, providerexecutor.Policy{Now: time.Now})
			require.NoError(t, err)
			catalog := providercatalog.New(router)
			_, err = catalog.Entries(t.Context())
			require.NoError(t, err)
			ctx, leave := context.WithCancel(t.Context())
			leave()

			err = call(ctx, catalog)

			require.ErrorIs(t, err, context.Canceled)
			refusal, ok := errors.AsType[*validation.RefusalError](err)
			require.True(t, ok)
			require.Equal(t, validation.KindUnavailable, refusal.Kind())
		})
	}
}

// canceledExecutor answers each operation as an executor whose caller left.
type canceledExecutor struct{ executorFixture }

func (*canceledExecutor) ListOptions(ctx context.Context, _ *integrationv1.ListOptionsRequest) (*integrationv1.ListOptionsResponse, error) {
	return nil, ctx.Err()
}

func (*canceledExecutor) ListConsentForms(ctx context.Context, _ *integrationv1.ListConsentFormsRequest) (*integrationv1.ListConsentFormsResponse, error) {
	return nil, ctx.Err()
}

func (*canceledExecutor) OAuth(ctx context.Context, _ *integrationv1.OAuthRequest) (*integrationv1.OAuthResponse, error) {
	return nil, ctx.Err()
}

func (*canceledExecutor) SetTopicSubscription(ctx context.Context, _ *integrationv1.TopicSubscriptionRequest) (*integrationv1.TopicSubscriptionResponse, error) {
	return nil, ctx.Err()
}

func TestPeriodicQuotaFollowsSelectedManifest(t *testing.T) {
	embedded := &executorFixture{manifest: ses.New(nil).Manifest}
	remote := &executorFixture{manifest: proto.CloneOf(embedded.manifest)}
	remote.manifest.PeriodicSendQuota = false
	router, err := providerexecutor.New(embedded, map[string]providerexec.Executor{"remote": remote},
		providerexecutor.Policy{Now: time.Now, Routes: map[string]string{ses.ID: "remote"}})
	require.NoError(t, err)
	catalog := providercatalog.New(router)
	read := func() []providers.ID {
		t.Helper()
		_, err := router.Refresh(t.Context())
		require.NoError(t, err)
		return catalog.PeriodicQuotaProviders(t.Context())
	}
	require.Empty(t, read(), "the remote manifest overrides the embedded opt-in")
	remote.manifest.PeriodicSendQuota = true
	require.Equal(t, []providers.ID{providers.ID("ses")}, read())
	remote.manifest.Maturity = integrationv1.Maturity_MATURITY_EXPERIMENTAL
	require.Empty(t, read(), "a restricted provider cannot receive background checks")
}

func TestCatalogLogo(t *testing.T) {
	manifest := vonage.New(nil, "").Manifest
	catalog := catalogOf(t, manifest)
	entries, err := catalog.Entries(t.Context())
	require.NoError(t, err)
	hash := entries[0].LogoHash
	require.NotEmpty(t, hash)
	logo, err := catalog.Logo(t.Context(), hash)
	require.NoError(t, err)
	require.Equal(t, manifest.GetLogoPng(), logo)
	for _, invalid := range [][]byte{nil, []byte("not an image"), make([]byte, 16385)} {
		manifest.LogoPng = invalid
		entries, err = catalog.Entries(t.Context())
		require.NoError(t, err)
		require.Empty(t, entries[0].LogoHash)
		_, err = catalog.Logo(t.Context(), hash)
		require.ErrorContains(t, err, "provider logo not found")
	}
}

func TestAnAccountWithKeysIsSetUpByItsSchema(t *testing.T) {
	manifest := func(change func(*integrationv1.ProviderManifest)) *integrationv1.ProviderManifest {
		keyed := (&integrationstest.KeyedFeed{}).Manifest()
		change(keyed)
		return keyed
	}
	for name, tc := range map[string]struct {
		manifest *integrationv1.ProviderManifest
		status   providercatalog.SetupStatus
	}{
		"an Ad platform": {manifest(func(m *integrationv1.ProviderManifest) {
			m.DataSource, m.AdAudiences = nil, &integrationv1.AdAudienceDefinition{MinimumMembers: 1}
		}), providercatalog.SetupAccountSchema},
		"a database of a Warehouse feed":           {(&integrationstest.Warehouse{}).Manifest(), providercatalog.SetupAccountSchema},
		"neither a Data source nor an Ad platform": {manifest(func(m *integrationv1.ProviderManifest) { m.DataSource = nil }), providercatalog.SetupAccountSchema},
		"a Data source":                            {manifest(func(*integrationv1.ProviderManifest) {}), providercatalog.SetupAccountSchema},
		"a Provider that sends": {manifest(func(m *integrationv1.ProviderManifest) {
			m.Capabilities = []integrationv1.Capability{integrationv1.Capability_CAPABILITY_EMAIL_SEND}
		}), providercatalog.SetupUnsupportedProvider},
		"a Provider that sends events": {manifest(func(m *integrationv1.ProviderManifest) {
			m.DataSource.ReceiveEvents = &integrationv1.EventReception{}
		}), providercatalog.SetupUnsupportedProvider},
		"a Provider with topics": {manifest(func(m *integrationv1.ProviderManifest) {
			m.DataSource.SubscriptionTopics = []*integrationv1.SubscriptionTopic{{Id: "leads"}}
		}), providercatalog.SetupUnsupportedProvider},
		"a Warehouse feed beside an authorization of a Member": {manifest(func(m *integrationv1.ProviderManifest) {
			m.DataSource, m.Capabilities = nil, []integrationv1.Capability{integrationv1.Capability_CAPABILITY_WAREHOUSE_FEED}
			m.Oauth.Grant = integrationv1.OAuthGrant_O_AUTH_GRANT_UNSPECIFIED
		}), providercatalog.SetupOAuth},
		"a setting with options of the account": {manifest(func(m *integrationv1.ProviderManifest) {
			m.AccountSchemaJson = testhelper.EditJSON(t, m.GetAccountSchemaJson(), func(schema map[string]any) {
				clientID := schema["properties"].(map[string]any)["clientId"].(map[string]any)
				clientID["x-options"] = map[string]any{"source": "clients"}
			})
		}), providercatalog.SetupUnsupportedProvider},
		"a grant of a later release": {manifest(func(m *integrationv1.ProviderManifest) { m.Oauth.Grant = 99 }), providercatalog.SetupUpgradeRequired},
		"an authorization of a Member": {manifest(func(m *integrationv1.ProviderManifest) {
			m.Oauth.Grant = integrationv1.OAuthGrant_O_AUTH_GRANT_UNSPECIFIED
		}), providercatalog.SetupOAuth},
	} {
		t.Run(name, func(t *testing.T) {
			_, status := providercatalog.ManifestSetup(tc.manifest)
			require.Equal(t, tc.status, status)
		})
	}
}

// What sends is among the Sending providers and not among the integrations (ADR 0422), so the catalog
// says so of a Provider the app cannot send through as well: one of a Channel the app does not have,
// and one whose setup it cannot take.
func TestTheCatalogSaysWhichProvidersSend(t *testing.T) {
	for name, tc := range map[string]struct {
		manifest *integrationv1.ProviderManifest
		sends    bool
	}{
		"text messages":      {vonage.New(nil, "").Manifest, true},
		"push notifications": {onesignal.New(nil).Manifest, true},
		"WhatsApp without its templates": {&integrationv1.ProviderManifest{
			ProviderId: "fixture-whatsapp", DisplayName: "Fixture WhatsApp", SettingsVersion: 1, SettingsVersionsRead: []uint32{1},
			Capabilities: []integrationv1.Capability{integrationv1.Capability_CAPABILITY_WHATSAPP_SEND},
		}, true},
		"a setup of a later release": {&integrationv1.ProviderManifest{
			ProviderId: "fixture-email", DisplayName: "Fixture email", SettingsVersion: 1, SettingsVersionsRead: []uint32{1},
			Capabilities:         []integrationv1.Capability{integrationv1.Capability_CAPABILITY_EMAIL_SEND, 100},
			RequiredCapabilities: []integrationv1.Capability{100},
		}, true},
		"an Ad platform":           {(&integrationstest.AdPlatform{}).Manifest(), false},
		"a customer data platform": {segment.New().Manifest, false},
	} {
		t.Run(name, func(t *testing.T) {
			entries, err := catalogOf(t, tc.manifest).Entries(t.Context())
			require.NoError(t, err)
			sends := lo.Map(entries, func(e providercatalog.Entry, _ int) bool { return e.Sends })
			require.Equal(t, []bool{tc.sends}, sends)
		})
	}
}

// Every Capability of the contract says whether it sends: one a later release of the integrations
// module adds fails here until it is placed, and makes no Provider an integration by being unknown.
func TestEveryCapabilitySaysWhetherItSends(t *testing.T) {
	sending := map[integrationv1.Capability]bool{
		integrationv1.Capability_CAPABILITY_UNSPECIFIED:        false,
		integrationv1.Capability_CAPABILITY_SMS_SEND:           true,
		integrationv1.Capability_CAPABILITY_DELIVERY_CALLBACK:  false,
		integrationv1.Capability_CAPABILITY_TELEGRAM_BOT:       true,
		integrationv1.Capability_CAPABILITY_EMAIL_SEND:         true,
		integrationv1.Capability_CAPABILITY_WHATSAPP_SEND:      true,
		integrationv1.Capability_CAPABILITY_HOOK_SETUP:         false,
		integrationv1.Capability_CAPABILITY_MOBILE_PUSH_SEND:   true,
		integrationv1.Capability_CAPABILITY_WHATSAPP_TEMPLATES: false,
		integrationv1.Capability_CAPABILITY_WAREHOUSE_FEED:     false,
	}
	for number, name := range integrationv1.Capability_name {
		t.Run(name, func(t *testing.T) {
			capability := integrationv1.Capability(number)
			require.Contains(t, sending, capability)
			entries, err := catalogOf(t, &integrationv1.ProviderManifest{
				ProviderId: "fixture-service", DisplayName: "Fixture service", SettingsVersion: 1, SettingsVersionsRead: []uint32{1},
				Capabilities: []integrationv1.Capability{capability},
			}).Entries(t.Context())
			require.NoError(t, err)
			sends := lo.Map(entries, func(e providercatalog.Entry, _ int) bool { return e.Sends })
			require.Equal(t, []bool{sending[capability]}, sends)
		})
	}
}

// A service is used through a Connection by what its manifest declares, whatever holds the setup back
// on this Instance (ADR 0422).
func TestTheCatalogSaysWhichServicesTakeConnections(t *testing.T) {
	change := func(manifest *integrationv1.ProviderManifest, change func(*integrationv1.ProviderManifest)) *integrationv1.ProviderManifest {
		changed := proto.CloneOf(manifest)
		change(changed)
		return changed
	}
	feed := (&integrationstest.KeyedFeed{}).Manifest()
	for name, tc := range map[string]struct {
		manifest *integrationv1.ProviderManifest
		takes    bool
	}{
		"an Ad platform":          {(&integrationstest.AdPlatform{}).Manifest(), true},
		"a Data source with keys": {feed, true},
		"an authorization the operator has not set up": {change(feed, func(m *integrationv1.ProviderManifest) {
			m.Oauth.Grant = integrationv1.OAuthGrant_O_AUTH_GRANT_UNSPECIFIED
		}), true},
		"a setup of a later release": {change(feed, func(m *integrationv1.ProviderManifest) {
			m.RequiredCapabilities = []integrationv1.Capability{100}
		}), true},
		"a Data source with no account": {&integrationv1.ProviderManifest{
			ProviderId: "fixture-callbacks", DisplayName: "Fixture callbacks", SettingsVersion: 1, SettingsVersionsRead: []uint32{1},
			DataSource: &integrationv1.DataSourceDefinition{ReceiveEvents: &integrationv1.EventReception{
				Mode: integrationv1.EventReceptionMode_EVENT_RECEPTION_MODE_DIRECT,
			}},
		}, true},
		"a customer data platform": {segment.New().Manifest, false},
		"a guide": {&integrationv1.ProviderManifest{
			ProviderId: "fixture-guide", DisplayName: "Fixture guide", DataSource: &integrationv1.DataSourceDefinition{},
		}, false},
		"what only sends": {vonage.New(nil, "").Manifest, false},
	} {
		t.Run(name, func(t *testing.T) {
			entries, err := catalogOf(t, tc.manifest).Entries(t.Context())
			require.NoError(t, err)
			takes := lo.Map(entries, func(e providercatalog.Entry, _ int) bool { return e.TakesConnections })
			require.Equal(t, []bool{tc.takes}, takes)
		})
	}
}
