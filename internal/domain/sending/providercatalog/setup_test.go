package providercatalog_test

import (
	"context"
	"testing"
	"testing/synctest"
	"time"

	providerexec "github.com/getsphericon/integrations"
	integrationv1 "github.com/getsphericon/integrations/gen/integration/v1"
	"github.com/getsphericon/integrations/providers/ses"
	"github.com/getsphericon/integrations/providers/vonage"
	"github.com/samber/lo"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/proto"

	"github.com/getsphericon/sphericon/internal/domain/sending/providercatalog"
	"github.com/getsphericon/sphericon/internal/infra/providerexecutor"
	"github.com/getsphericon/sphericon/internal/vocabulary/providers"
)

type executorFixture struct {
	providerexec.Executor

	manifest *integrationv1.ProviderManifest
}

func (e executorFixture) ListProviders(context.Context) ([]*integrationv1.ProviderManifest, error) {
	return []*integrationv1.ProviderManifest{e.manifest}, nil
}

func TestAccountSetupValidatesFieldsFromVariantManifest(t *testing.T) {
	manifest := proto.CloneOf(vonage.New(nil, "").Manifest())
	manifest.AccountSchemaJson = `{
		"$schema":"https://json-schema.org/draft/2020-12/schema","type":"object","additionalProperties":false,"required":["apiKey","apiSecret","region"],
		"properties":{
			"apiKey":{"type":"string","writeOnly":true,"minLength":1},
			"apiSecret":{"type":"string","writeOnly":true,"minLength":1},
			"region":{"type":"string","oneOf":[{"const":"eu","title":"EU"},{"const":"us","title":"US"}]}
		}
	}`
	catalog := providercatalog.New(executorFixture{manifest: manifest})
	setup, err := catalog.SMSSetup(t.Context(), vonage.ID)
	require.NoError(t, err)
	values := map[string]string{"apiKey": "fixture-key", "apiSecret": "fixture-secret", "region": "other"}
	require.ErrorContains(t, setup.Account.Validate(values), "refused fields region")
	values["region"] = "eu"
	require.NoError(t, setup.Account.Validate(values))
}

// A connected SMS route has one setup flow, whatever the provider: Vonage's sender rule is the
// manifest's own, not one the app keeps for it.
func TestVonageSenderRuleComesFromItsManifest(t *testing.T) {
	catalog := providercatalog.New(executorFixture{manifest: vonage.New(nil, "").Manifest()})
	entries, err := catalog.Entries(t.Context())
	require.NoError(t, err)
	entry, found := lo.Find(entries, func(e providercatalog.Entry) bool { return e.ProviderID == vonage.ID })
	require.True(t, found)
	require.Equal(t, providercatalog.SetupAccountSchema, entry.Setup)
	setup, err := catalog.SMSSetup(t.Context(), vonage.ID)
	require.NoError(t, err)
	for from, valid := range map[string]bool{
		"Acme": true, "+14155550100": true, "Acme Shop": true,
		"": false, "has!": false, "TwelveChars12": false, "+0123456": false,
	} {
		require.Equal(t, valid, setup.SMS.Validate(map[string]string{"from": from}) == nil, from)
	}
}

func TestSMSSenderUsesTheSchemaIdentity(t *testing.T) {
	manifest := proto.CloneOf(vonage.New(nil, "").Manifest())
	manifest.UseSchemasJson[integrationv1.Capability_CAPABILITY_SMS_SEND.String()] = `{
		"$schema":"https://json-schema.org/draft/2020-12/schema","type":"object","additionalProperties":false,
		"required":["senderAlias"],"x-identity":["senderAlias"],
		"properties":{"senderAlias":{"type":"string","minLength":1}}
	}`
	catalog := providercatalog.New(executorFixture{manifest: manifest})
	setup, err := catalog.SMSSetup(t.Context(), vonage.ID)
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
	return []*integrationv1.ProviderManifest{vonage.New(nil, "").Manifest()}, nil
}

func TestPeriodicQuotaFollowsSelectedManifest(t *testing.T) {
	embedded := executorFixture{manifest: ses.New(nil).Manifest()}
	remote := executorFixture{manifest: proto.CloneOf(embedded.manifest)}
	remote.manifest.PeriodicSendQuota = false
	router, err := providerexecutor.New(embedded, map[string]providerexec.Executor{"remote": remote},
		providerexecutor.Policy{Now: time.Now, Routes: map[string]string{ses.ID: "remote"}})
	require.NoError(t, err)
	catalog := providercatalog.New(router)
	read := func() []providers.ID {
		t.Helper()
		_, err := router.Refresh(t.Context())
		require.NoError(t, err)
		result, err := catalog.PeriodicQuotaProviders(t.Context())
		require.NoError(t, err)
		return result
	}
	require.Empty(t, read(), "the remote manifest overrides the embedded opt-in")
	remote.manifest.PeriodicSendQuota = true
	require.Equal(t, []providers.ID{providers.ID("ses")}, read())
	remote.manifest.Maturity = integrationv1.Maturity_MATURITY_EXPERIMENTAL
	require.Empty(t, read(), "a restricted provider cannot receive background checks")
}

func TestCatalogLogo(t *testing.T) {
	manifest := vonage.New(nil, "").Manifest()
	catalog := providercatalog.New(executorFixture{manifest: manifest})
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
