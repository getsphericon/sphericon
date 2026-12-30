package providercatalog_test

import (
	"context"
	"errors"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	providerexec "github.com/getsphericon/integrations"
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
	"github.com/getsphericon/sphericon/internal/vocabulary/providers"
)

type executorFixture struct {
	providerexec.Registry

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

func TestDiscoveryDeadlineKeepsLastCatalogVisible(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		remote := &slowCatalog{Executor: providerexec.NewRegistry()}
		router, err := providerexecutor.New(providerexec.NewRegistry(), map[string]providerexec.Executor{"remote": remote}, providerexecutor.Policy{Now: time.Now, Routes: map[string]string{"vonage": "remote"}})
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

// A console page left while the catalog was read was logged as a fault of the server: the module
// answered that the catalog is unavailable, and not that the request was canceled.
func TestAnUnavailableCatalogKeepsItsCause(t *testing.T) {
	account := string(vonage.ID)
	for name, call := range map[string]func(ctx context.Context, catalog *providercatalog.Module) error{
		"the catalog": func(ctx context.Context, catalog *providercatalog.Module) error {
			_, err := catalog.Entries(ctx)
			return err
		},
		"a sender's options": func(ctx context.Context, catalog *providercatalog.Module) error {
			_, err := catalog.SenderOptions(ctx, &integrationv1.ListOptionsRequest{ProviderId: account})
			return err
		},
		"consent forms": func(ctx context.Context, catalog *providercatalog.Module) error {
			_, err := catalog.ConsentForms(ctx, &integrationv1.ListConsentFormsRequest{ProviderId: account})
			return err
		},
		"an authorization": func(ctx context.Context, catalog *providercatalog.Module) error {
			_, err := catalog.OAuth(ctx, &integrationv1.OAuthRequest{ProviderId: account})
			return err
		},
		"a topic subscription": func(ctx context.Context, catalog *providercatalog.Module) error {
			_, err := catalog.SetTopicSubscription(ctx, &integrationv1.TopicSubscriptionRequest{ProviderId: account})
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
		"neither a Data source nor an Ad platform": {manifest(func(m *integrationv1.ProviderManifest) { m.DataSource = nil }), providercatalog.SetupAccountSchema},
		"a Data source": {manifest(func(*integrationv1.ProviderManifest) {}), providercatalog.SetupAccountSchema},
		"a Provider that sends": {manifest(func(m *integrationv1.ProviderManifest) {
			m.Capabilities = []integrationv1.Capability{integrationv1.Capability_CAPABILITY_EMAIL_SEND}
		}), providercatalog.SetupUnsupportedProvider},
		"a Provider that sends events": {manifest(func(m *integrationv1.ProviderManifest) {
			m.DataSource.ReceiveEvents = &integrationv1.EventReception{}
		}), providercatalog.SetupUnsupportedProvider},
		"a Provider with topics": {manifest(func(m *integrationv1.ProviderManifest) {
			m.DataSource.SubscriptionTopics = []*integrationv1.SubscriptionTopic{{Id: "leads"}}
		}), providercatalog.SetupUnsupportedProvider},
		"a setting with options of the account": {manifest(func(m *integrationv1.ProviderManifest) {
			m.AccountSchemaJson = strings.Replace(m.GetAccountSchemaJson(), `"title":"Client ID"`, `"title":"Client ID","x-options":{"source":"clients"}`, 1)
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
