package messaging_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/messaging"
	"github.com/getsphericon/sphericon/internal/infra/messaging/registry"
	"github.com/getsphericon/sphericon/internal/kernel/channels"
	"github.com/getsphericon/sphericon/internal/kernel/secrets"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

func newTestCipher(t *testing.T) *secrets.Cipher {
	t.Helper()
	ks, err := secrets.GenerateKeysetBase64()
	require.NoError(t, err)
	c, err := secrets.NewCipher(ks)
	require.NoError(t, err)
	return c
}

// Resolver loads the workspace's default email integration, decrypts it and
// builds a live EmailSender via the catalog. Workspace 1 ("acme") is seeded with
// a default SMTP integration.
func TestResolverEmailSender(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()

	resolver := messaging.NewResolver(env.Cipher, registry.Default())

	s := env.DB.Scoped(fixtures.AcmeID)
	integ, err := messaging.Integration(ctx, s, channels.Email, nil)
	require.NoError(t, err)

	sender, err := resolver.EmailSender(ctx, s, integ)
	require.NoError(t, err)
	assert.NotNil(t, sender)
}

// A workspace without any integration has no default to resolve.
func TestResolverNoDefault(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()

	// The Globex fixture tenant has no integration.
	resolver := messaging.NewResolver(newTestCipher(t), registry.Default())

	_, err := messaging.Integration(ctx, env.DB.Scoped(fixtures.GlobexID), channels.Email, nil)
	require.ErrorIs(t, err, messaging.ErrNoProvider)

	_, err = resolver.EmailSender(ctx, env.DB.Scoped(fixtures.GlobexID), nil)
	require.ErrorIs(t, err, messaging.ErrNoProvider)

	// A named Integration of another Workspace, or one that is disabled, is no provider either.
	other := env.DB.Scoped(fixtures.GlobexID)
	acme := int64(fixtures.IntegrationAcmeMailgunID)
	_, err = messaging.Integration(ctx, other, channels.Email, &acme)
	require.ErrorIs(t, err, messaging.ErrNoProvider, "another Workspace's Integration")

	env.DB.Integration.UpdateOneID(fixtures.IntegrationAcmeMailgunID).SetEnabled(false).ExecX(ctx)
	_, err = messaging.Integration(ctx, env.DB.Scoped(fixtures.AcmeID), channels.Email, &acme)
	require.ErrorIs(t, err, messaging.ErrNoProvider, "a disabled Integration")
}

// A stored configuration that builds no sender is ErrUnusableConfig, whichever step refuses it: one
// that does not decrypt under the Instance's key, and one that decrypts to what the provider cannot
// read.
func TestResolverTellsAConfigurationThatBuildsNoSender(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	s := env.DB.Scoped(fixtures.AcmeID)
	integ, err := messaging.Integration(ctx, s, channels.Email, nil)
	require.NoError(t, err)
	unreadable, err := env.Cipher.Encrypt([]byte("not a configuration"))
	require.NoError(t, err)

	_, otherKey := messaging.NewResolver(newTestCipher(t), registry.Default()).EmailSender(ctx, s, integ)
	integ.ConfigEncrypted = unreadable
	_, unread := messaging.NewResolver(env.Cipher, registry.Default()).EmailSender(ctx, s, integ)

	require.ErrorIs(t, otherKey, messaging.ErrUnusableConfig, "a configuration of another key")
	require.ErrorIs(t, unread, messaging.ErrUnusableConfig, "a configuration the provider cannot read")
}
