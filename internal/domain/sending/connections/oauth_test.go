package connections_test

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"net/url"
	"testing"

	integrationexecutor "github.com/getsphericon/integrations/executor"
	v1 "github.com/getsphericon/integrations/gen/integration/v1"
	"github.com/getsphericon/integrations/providers/shopify"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/config"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/sending/connections"
	"github.com/getsphericon/sphericon/internal/domain/sending/providercatalog"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

type storeExecutor struct{ *integrationexecutor.Registry }

func (e storeExecutor) OAuth(ctx context.Context, req *v1.OAuthRequest) (*v1.OAuthResponse, error) {
	if req.GetExchange() == nil {
		return e.Registry.OAuth(ctx, req)
	}
	return &v1.OAuthResponse{Tokens: &v1.OAuthTokens{
		AccessToken: rand.Text(), RefreshToken: rand.Text(), ExpiresInSeconds: 3600, RefreshExpiresInSeconds: 7200,
	}}, nil
}

func TestTwoAuthorizationsCannotClaimTheSameStore(t *testing.T) {
	registry := integrationexecutor.NewRegistry()
	require.NoError(t, registry.Register(shopify.New(nil)))
	secret := rand.Text()
	env := testhelper.Setup(t, testhelper.WithProviderExecutor(storeExecutor{registry}), testhelper.WithConfig(func(cfg *config.Config) {
		cfg.ProviderOAuthApps = config.ProviderOAuthApps{"shopify": {ClientID: "fixture-app", ClientSecret: secret}}
	}))
	ctx := t.Context()
	scope := env.Bus.Act(scoped.New(env.DB, fixtures.AcmeID), events.Actor{Kind: events.ActorUser, ID: testhelper.ID(fixtures.OwnerJohnID), Name: "John"})
	accounts := testhelper.Module[*connections.Module](env)
	connect := func(name string) error {
		redirect, err := accounts.StartOAuth(ctx, scope, connections.OAuthStartInput{ProviderID: "shopify", Authorization: providercatalog.Fields{Values: map[string]string{"shop": "fixture-store.myshopify.com"}}, Name: name})
		require.NoError(t, err)
		target, err := url.Parse(redirect)
		require.NoError(t, err)
		callback := url.Values{
			"shop": {"fixture-store.myshopify.com"}, "code": {"fixture-code"}, "state": {target.Query().Get("state")}, "timestamp": {"1800000000"},
		}
		mac := hmac.New(sha256.New, []byte(secret))
		_, err = mac.Write([]byte(callback.Encode()))
		require.NoError(t, err)
		callback.Set("hmac", hex.EncodeToString(mac.Sum(nil)))
		_, err = accounts.CompleteOAuth(ctx, scope, callback.Encode())
		return err
	}
	require.NoError(t, connect("First store"))
	require.ErrorIs(t, connect("Second store"), connections.ErrOAuthAccountTaken)
}
