package sendingdomains_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/sending/sendingdomains"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

func TestDKIMKeysVerifiedDomain(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	domains := testhelper.Module[*sendingdomains.Module](env)
	scope := scoped.New(env.DB, fixtures.AcmeID)

	dk, err := domains.DKIMKey(ctx, scope, "hello@mail.acme.com")
	require.NoError(t, err)
	assert.NotNil(t, dk, "a verified sending domain must yield a key")
}

func TestDKIMKeysUnverifiedDomain(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	domains := testhelper.Module[*sendingdomains.Module](env)
	scope := scoped.New(env.DB, fixtures.AcmeID)

	dk, err := domains.DKIMKey(ctx, scope, "hello@news.acme.com")
	require.NoError(t, err)
	assert.Nil(t, dk, "an unverified sending domain must not be signed (slice 2)")
}

func TestDKIMKeysLostVerification(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	domains := testhelper.Module[*sendingdomains.Module](env)
	scope := scoped.New(env.DB, fixtures.AcmeID)

	dk, err := domains.DKIMKey(ctx, scope, "hello@"+fixtures.SendingDomainLostDomain)
	require.NoError(t, err)
	assert.Nil(t, dk, "a domain whose verification was lost must not be signed")
	has, err := sendingdomains.NewVerification().HasFrom(ctx, scoped.New(env.DB, fixtures.AcmeID), "hello@"+fixtures.SendingDomainLostDomain)
	require.NoError(t, err)
	assert.False(t, has)
}

func TestDKIMKeysUnknownDomain(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	domains := testhelper.Module[*sendingdomains.Module](env)
	scope := scoped.New(env.DB, fixtures.AcmeID)

	dk, err := domains.DKIMKey(ctx, scope, "hello@nope.example")
	require.NoError(t, err)
	assert.Nil(t, dk, "a domain with no sending domain must not be signed")
}

// A verified domain in another workspace must not sign this workspace's mail.
func TestDKIMKeysWorkspaceScoped(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	domains := testhelper.Module[*sendingdomains.Module](env)
	scope := scoped.New(env.DB, fixtures.GlobexID)

	dk, err := domains.DKIMKey(ctx, scope, "hello@mail.acme.com")
	require.NoError(t, err)
	assert.Nil(t, dk, "mail.acme.com belongs to workspace 1, not 2")
}

func TestDKIMKeysEmptyDomain(t *testing.T) {
	env := testhelper.Setup(t)
	dk, err := testhelper.Module[*sendingdomains.Module](env).DKIMKey(t.Context(), scoped.New(env.DB, fixtures.AcmeID), "no-at-sign")
	require.NoError(t, err)
	assert.Nil(t, dk)
}

func TestDKIMKeysQueryError(t *testing.T) {
	env := testhelper.Setup(t)
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	_, err := testhelper.Module[*sendingdomains.Module](env).DKIMKey(ctx, scoped.New(env.DB, fixtures.AcmeID), "hi@mail.acme.com")
	assert.ErrorIs(t, err, context.Canceled)
}

func TestDKIMKeysBrokenKeyMaterial(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	keyBreak := scoped.New(env.DB, fixtures.DomKeyBreakID)

	// Ciphertext that does not decrypt under the workspace cipher.
	// test writes: a stored key that is no ciphertext is the input refused here, and the shared fixtures cannot hold one: the re-encryption tests sweep every sealed column and stop on it
	env.Unscoped.SendingDomain.UpdateOneID(fixtures.SendingDomainKeyNotSealedID).SetDkimPrivateKeyEncrypted("not-a-ciphertext").ExecX(ctx)
	_, err := testhelper.Module[*sendingdomains.Module](env).DKIMKey(ctx, keyBreak, "hi@"+fixtures.SendingDomainKeyNotSealedDomain)
	require.ErrorContains(t, err, "decrypt dkim key")

	// Decrypts fine but is not a PEM private key.
	_, err = testhelper.Module[*sendingdomains.Module](env).DKIMKey(ctx, keyBreak, "hi@"+fixtures.SendingDomainKeyNotPEMDomain)
	assert.ErrorContains(t, err, "parse dkim key")
}

func TestHasVerifiedSendingDomain(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()

	ok, err := sendingdomains.NewVerification().HasFrom(ctx, scoped.New(env.DB, fixtures.AcmeID), "hi@mail.acme.com")
	require.NoError(t, err)
	assert.True(t, ok)

	ok, err = sendingdomains.NewVerification().HasFrom(ctx, scoped.New(env.DB, fixtures.AcmeID), "hi@news.acme.com")
	require.NoError(t, err)
	assert.False(t, ok, "unverified domain")

	ok, err = sendingdomains.NewVerification().HasFrom(ctx, scoped.New(env.DB, fixtures.GlobexID), "hi@mail.acme.com")
	require.NoError(t, err)
	assert.False(t, ok, "another workspace's domain")

	ok, err = sendingdomains.NewVerification().HasFrom(ctx, scoped.New(env.DB, fixtures.AcmeID), "malformed")
	require.NoError(t, err)
	assert.False(t, ok)
}
