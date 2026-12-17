package providercatalog_test

import (
	"context"
	"testing"
	"testing/synctest"

	providerexec "github.com/getsphericon/integrations"
	integrationv1 "github.com/getsphericon/integrations/gen/integration/v1"
	"github.com/getsphericon/integrations/vonage"
	"github.com/samber/lo"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/proto"

	"github.com/getsphericon/sphericon/internal/domain/sending/providercatalog"
	"github.com/getsphericon/sphericon/internal/infra/providerexecutor"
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
		"type":"object","additionalProperties":false,"required":["apiKey","apiSecret","region"],
		"properties":{
			"apiKey":{"type":"string","writeOnly":true,"minLength":1},
			"apiSecret":{"type":"string","writeOnly":true,"minLength":1},
			"region":{"type":"string","enum":["eu","us"]}
		}
	}`
	catalog := providercatalog.New(executorFixture{manifest: manifest})
	setup, err := catalog.VonageSetup(t.Context())
	require.NoError(t, err)
	values := map[string]string{"apiKey": "fixture-key", "apiSecret": "fixture-secret", "region": "other"}
	require.Error(t, setup.Account.Validate(values))
	values["region"] = "eu"
	require.NoError(t, setup.Account.Validate(values))
}

func TestDiscoveryDeadlineKeepsLastCatalogVisible(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		remote := &slowCatalog{Executor: providerexec.NewRegistry()}
		router, err := providerexecutor.New(providerexec.NewRegistry(), map[string]providerexec.Executor{"remote": remote}, providerexecutor.Policy{Routes: map[string]string{"vonage": "remote"}})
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
		require.Equal(t, "vonage", before.Setup)
		remote.stalled = true
		after := read()
		require.Equal(t, providerexecutor.Unavailable, after.Setup)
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
