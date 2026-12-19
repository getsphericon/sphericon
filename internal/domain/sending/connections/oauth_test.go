package connections_test

import (
	"context"
	"crypto/rand"
	"net/url"
	"testing"

	providerexec "github.com/getsphericon/integrations"
	v1 "github.com/getsphericon/integrations/gen/integration/v1"
	"github.com/getsphericon/integrations/providers/shopify"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/config"
	"github.com/getsphericon/sphericon/internal/domain/sending/connections"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

type storeExecutor struct{ *providerexec.Registry }

func (e storeExecutor) OAuth(ctx context.Context, req *v1.OAuthRequest) (*v1.OAuthResponse, error) {
	if req.GetExchange() == nil {
		return e.Registry.OAuth(ctx, req)
	}
	return &v1.OAuthResponse{Tokens: &v1.OAuthTokens{
		AccessToken: rand.Text(), RefreshToken: rand.Text(), ExpiresInSeconds: 3600, RefreshExpiresInSeconds: 7200,
	}}, nil
}

func TestTwoAuthorizationsCannotClaimTheSameStore(t *testing.T) {
	registry := providerexec.NewRegistry()
	require.NoError(t, registry.Register(shopify.New(nil)))
	env := testhelper.Setup(t, testhelper.WithProviderExecutor(storeExecutor{registry}), testhelper.WithConfig(func(cfg *config.Config) {
		cfg.ProviderOAuthApps = config.ProviderOAuthApps{"shopify": {ClientID: "fixture-app", ClientSecret: rand.Text()}}
	}))
	ctx := t.Context()
	scope := env.Bus.Act(env.DB.Scoped(fixtures.AcmeID), events.Actor{Kind: events.ActorUser, ID: testhelper.ID(fixtures.OwnerJohnID), Name: "John"})
	accounts := testhelper.Module[*connections.Module](env)
	connect := func(name string) error {
		redirect, err := accounts.StartOAuth(ctx, scope, connections.OAuthStartInput{ProviderID: "shopify", Account: "fixture-store.myshopify.com", Name: name})
		require.NoError(t, err)
		target, err := url.Parse(redirect)
		require.NoError(t, err)
		_, err = accounts.CompleteOAuth(ctx, scope, url.Values{"state": {target.Query().Get("state")}}.Encode())
		return err
	}
	require.NoError(t, connect("First store"))
	require.ErrorIs(t, connect("Second store"), connections.ErrOAuthAccountTaken)
}
