package instancestates_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/domain/instance/instancestates"
	"github.com/getsphericon/sphericon/internal/kernel/secrets"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// newKeyset is a keyset no other holds a key of, and its cipher.
func newKeyset(t *testing.T) (string, *secrets.Cipher) {
	t.Helper()
	keyset, err := secrets.GenerateKeysetBase64()
	require.NoError(t, err)
	return keyset, cipherOf(t, keyset)
}

func cipherOf(t *testing.T, keyset string) *secrets.Cipher {
	t.Helper()
	cipher, err := secrets.NewCipher(keyset)
	require.NoError(t, err)
	return cipher
}

func TestTheFirstStartMakesItsKeyTheDatabases(t *testing.T) {
	env := testhelper.Setup(t)
	_, first := newKeyset(t)
	_, other := newKeyset(t)
	beforeAnyStart := instancestates.NewEncryptionKey(env.Unscoped, other).Verify(t.Context())
	require.NoError(t, beforeAnyStart, "a database no server has started on fits any key")

	err := instancestates.NewEncryptionKey(env.Unscoped, first).Claim(t.Context())
	require.NoError(t, err)

	again := instancestates.NewEncryptionKey(env.Unscoped, first).Claim(t.Context())
	require.NoError(t, again)
	wrong := instancestates.NewEncryptionKey(env.Unscoped, other).Claim(t.Context())
	require.ErrorIs(t, wrong, instancestates.ErrEncryptionKeyMismatch)
	still := instancestates.NewEncryptionKey(env.Unscoped, first).Verify(t.Context())
	require.NoError(t, still, "the refused start left the check value alone")
}

func TestARotatedKeysetStillFitsTheDatabase(t *testing.T) {
	env := testhelper.Setup(t)
	keyset, cipher := newKeyset(t)
	require.NoError(t, instancestates.NewEncryptionKey(env.Unscoped, cipher).Claim(t.Context()))
	rotated, err := secrets.Rotate(keyset)
	require.NoError(t, err)

	err = instancestates.NewEncryptionKey(env.Unscoped, cipherOf(t, rotated)).Claim(t.Context())

	require.NoError(t, err)
}

func TestAdoptMakesAnotherKeyTheDatabases(t *testing.T) {
	env := testhelper.Setup(t)
	_, lost := newKeyset(t)
	_, next := newKeyset(t)
	require.NoError(t, instancestates.NewEncryptionKey(env.Unscoped, lost).Claim(t.Context()))
	key := instancestates.NewEncryptionKey(env.Unscoped, next)

	adopted, err := key.Adopt(t.Context())

	require.NoError(t, err)
	assert.True(t, adopted)
	require.NoError(t, key.Claim(t.Context()))
	repeated, err := key.Adopt(t.Context())
	require.NoError(t, err)
	assert.False(t, repeated, "the key fits already")
}
