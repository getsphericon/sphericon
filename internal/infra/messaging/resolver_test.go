package messaging_test

import (
	"context"
	"testing"
	"time"

	providerexec "github.com/getsphericon/integrations"
	integrationexecutor "github.com/getsphericon/integrations/executor"
	v1 "github.com/getsphericon/integrations/gen/integration/v1"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/sending/integrations"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/messaging"
	"github.com/getsphericon/sphericon/internal/infra/messaging/inbox"
	"github.com/getsphericon/sphericon/internal/infra/providerexecutor"
	"github.com/getsphericon/sphericon/internal/kernel/secrets"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/providers"
)

func newTestCipher(t *testing.T) *secrets.Cipher {
	t.Helper()
	ks, err := secrets.GenerateKeysetBase64()
	require.NoError(t, err)
	c, err := secrets.NewCipher(ks)
	require.NoError(t, err)
	return c
}

// Resolver decrypts the workspace's selected email integration and
// builds a live EmailSender. Workspace 1 ("acme") is seeded with
// a default SMTP integration.
func TestResolverEmailSender(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()

	// The account's authorization is another module's (ADR 0319): the Resolver takes it as given.
	authorize := func(context.Context, *scoped.Scoped, int64) (messaging.AccountAuthorization, error) {
		return messaging.AccountAuthorization{Account: &v1.Account{ProviderId: "smtp", Access: providerexec.ByCredentials(nil)}}, nil
	}
	resolver := messaging.NewResolver(env.Cipher, running(t, integrationexecutor.NewRegistry()), authorize)

	s := scoped.New(env.DB, fixtures.AcmeID)
	integ, err := integrations.NewRoutes().ForSend(ctx, s, channels.Email, nil)
	require.NoError(t, err)

	sender, err := resolver.EmailSender(ctx, s, integ)
	require.NoError(t, err)
	assert.NotNil(t, sender)
}

// Without a selected Integration the Resolver has no sender to build.
func TestResolverNoDefault(t *testing.T) {
	env := testhelper.Setup(t)
	resolver := messaging.NewResolver(newTestCipher(t), running(t, integrationexecutor.NewRegistry()), noAccount)

	_, err := resolver.EmailSender(t.Context(), scoped.New(env.DB, fixtures.GlobexID), nil)
	require.ErrorIs(t, err, messaging.ErrNoProvider)
}

// A stored configuration that builds no sender is ErrUnusableConfig, whichever step refuses it: one
// that does not decrypt under the Instance's key, and one that decrypts to what the provider cannot
// read.
func TestResolverTellsAConfigurationThatBuildsNoSender(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	s := scoped.New(env.DB, fixtures.AcmeID)
	integ, err := integrations.NewRoutes().ForSend(ctx, s, channels.Email, nil)
	require.NoError(t, err)
	unreadable, err := env.Cipher.Encrypt([]byte("not a configuration"))
	require.NoError(t, err)

	_, otherKey := messaging.NewResolver(newTestCipher(t), running(t, integrationexecutor.NewRegistry()), noAccount).EmailSender(ctx, s, integ)
	integ.ConfigEncrypted = unreadable
	_, unread := messaging.NewResolver(env.Cipher, running(t, integrationexecutor.NewRegistry()), noAccount).EmailSender(ctx, s, integ)

	require.ErrorIs(t, otherKey, messaging.ErrUnusableConfig, "a configuration of another key")
	require.ErrorIs(t, unread, messaging.ErrUnusableConfig, "a configuration the provider cannot read")
}

// noAccount is the authorization of a test whose senders send through no account.
func noAccount(context.Context, *scoped.Scoped, int64) (messaging.AccountAuthorization, error) {
	return messaging.AccountAuthorization{}, nil
}

// running are the Providers of an Instance that runs those of registry.
func running(t *testing.T, registry *integrationexecutor.Registry) providerexecutor.Providers {
	t.Helper()
	router, err := providerexecutor.New(registry, nil, providerexecutor.Policy{Now: time.Now})
	require.NoError(t, err)
	return router
}

// stored is an Integration of the Channel with no Connection, its config sealed under cipher.
func stored(t *testing.T, cipher *secrets.Cipher, channel channels.Channel, config string) *ent.Integration {
	t.Helper()
	sealed, err := cipher.Encrypt([]byte(config))
	require.NoError(t, err)
	return &ent.Integration{ID: 1, Channel: channel, ConfigEncrypted: sealed}
}

// resolved is sender as the Resolver answers it for an Integration of the Built-in provider.
func resolved(t *testing.T, provider providers.ID, sender messaging.EmailSender) messaging.EmailSender {
	t.Helper()
	cipher := newTestCipher(t)
	adapter := inbox.Adapter()
	adapter.Manifest.ProviderId = string(provider)
	executor := integrationexecutor.NewRegistry()
	require.NoError(t, executor.Register(adapter))
	builtIn := messaging.WithBuiltIn(func(*scoped.Scoped, int64, messaging.GenericSenderConfig) (messaging.EmailSender, error) {
		return sender, nil
	})
	row := stored(t, cipher, channels.Email, testhelper.Document(t, map[string]any{"providerId": provider}))
	built, err := messaging.NewResolver(cipher, running(t, executor), noAccount, builtIn).EmailSender(t.Context(), nil, row)
	require.NoError(t, err)
	return built
}

func TestResolverBuildsTheBuiltInProviderSenderWithNoConnection(t *testing.T) {
	cipher := newTestCipher(t)
	executor := integrationexecutor.NewRegistry()
	require.NoError(t, executor.Register(inbox.Adapter()))
	row := stored(t, cipher, channels.Email, `{"providerId":"inbox","values":{"from":"news@example.com"}}`)
	builtIn := messaging.WithBuiltIn(func(_ *scoped.Scoped, _ int64, config messaging.GenericSenderConfig) (messaging.EmailSender, error) {
		return inbox.NewSender(config, nil)
	})

	sender, err := messaging.NewResolver(cipher, running(t, executor), noAccount, builtIn).EmailSender(t.Context(), nil, row)
	require.NoError(t, err)
	_, unbound := messaging.NewResolver(cipher, running(t, executor), noAccount).EmailSender(t.Context(), nil, row)

	from, _ := messaging.EffectiveFrom(sender, "", "")
	assert.Equal(t, "news@example.com", from.String())
	assert.False(t, messaging.DeliversOutside(sender))
	require.ErrorIs(t, unbound, messaging.ErrUnusableConfig)
}

func TestResolverRefusesASenderOfAnotherProviderWithNoConnection(t *testing.T) {
	cipher := newTestCipher(t)
	row := stored(t, cipher, channels.SMS, `{"providerId":"vonage","address":"Example"}`)

	_, err := messaging.NewResolver(cipher, running(t, integrationexecutor.NewRegistry()), noAccount).SMSSender(t.Context(), nil, row)

	require.ErrorIs(t, err, messaging.ErrNoConnection)
}

func TestResolverRefusesAnIntegrationOfAnotherChannel(t *testing.T) {
	cipher := newTestCipher(t)
	row := stored(t, cipher, channels.SMS, `{}`)

	_, err := messaging.NewResolver(cipher, running(t, integrationexecutor.NewRegistry()), noAccount).EmailSender(t.Context(), nil, row)

	require.ErrorContains(t, err, `of channel "sms" does not send on "email"`)
}

func TestResolverRefusesANumberSavedWithoutItsAddress(t *testing.T) {
	cipher := newTestCipher(t)
	row := stored(t, cipher, channels.SMS, `{"providerId":"vonage"}`)
	row.ConnectionID = new(int64(1))
	account := func(context.Context, *scoped.Scoped, int64) (messaging.AccountAuthorization, error) {
		return messaging.AccountAuthorization{Account: &v1.Account{ProviderId: "vonage", Access: providerexec.ByCredentials(nil)}}, nil
	}

	_, err := messaging.NewResolver(cipher, running(t, integrationexecutor.NewRegistry()), account).SMSSender(t.Context(), nil, row)

	require.ErrorIs(t, err, messaging.ErrUnusableConfig)
}
