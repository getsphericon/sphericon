package secrets_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/kernel/secrets"
)

func cipherOf(t *testing.T, ks string) *secrets.Cipher {
	t.Helper()
	c, err := secrets.NewCipher(ks)
	require.NoError(t, err)
	return c
}

func TestRotateKeepsOldCiphertextReadableAndSealsUnderTheNewKey(t *testing.T) {
	oldKS, err := secrets.GenerateKeysetBase64()
	require.NoError(t, err)
	oldCipher := cipherOf(t, oldKS)
	oldSealed, err := oldCipher.Encrypt([]byte("old"))
	require.NoError(t, err)

	newKS, err := secrets.Rotate(oldKS)
	require.NoError(t, err)
	assert.NotEqual(t, oldKS, newKS)
	rotated := cipherOf(t, newKS)

	got, err := rotated.Decrypt(oldSealed)
	require.NoError(t, err)
	assert.Equal(t, "old", string(got))

	newSealed, err := rotated.Encrypt([]byte("new"))
	require.NoError(t, err)
	_, err = oldCipher.Decrypt(newSealed)
	assert.ErrorIs(t, err, secrets.ErrCiphertext, "the new primary key is not in the old keyset")
}

func TestRewrapMovesOldCiphertextToThePrimaryKeyOnce(t *testing.T) {
	oldKS, err := secrets.GenerateKeysetBase64()
	require.NoError(t, err)
	oldSealed, err := cipherOf(t, oldKS).Encrypt([]byte("payload"))
	require.NoError(t, err)
	newKS, err := secrets.Rotate(oldKS)
	require.NoError(t, err)
	c := cipherOf(t, newKS)

	current, err := c.Current(oldSealed)
	require.NoError(t, err)
	assert.False(t, current)

	sealed, changed, err := c.Rewrap(oldSealed)
	require.NoError(t, err)
	assert.True(t, changed)
	current, err = c.Current(sealed)
	require.NoError(t, err)
	assert.True(t, current)

	again, changed, err := c.Rewrap(sealed)
	require.NoError(t, err)
	assert.False(t, changed)
	assert.Equal(t, sealed, again)
}

func TestRetiredKeysetReadsRewrappedValuesAndRefusesTheRest(t *testing.T) {
	oldKS, err := secrets.GenerateKeysetBase64()
	require.NoError(t, err)
	oldSealed, err := cipherOf(t, oldKS).Encrypt([]byte("payload"))
	require.NoError(t, err)
	newKS, err := secrets.Rotate(oldKS)
	require.NoError(t, err)
	rewrapped, _, err := cipherOf(t, newKS).Rewrap(oldSealed)
	require.NoError(t, err)

	retiredKS, err := secrets.Retire(newKS)
	require.NoError(t, err)
	retired := cipherOf(t, retiredKS)

	got, err := retired.Decrypt(rewrapped)
	require.NoError(t, err)
	assert.Equal(t, "payload", string(got))
	_, err = retired.Decrypt(oldSealed)
	assert.ErrorIs(t, err, secrets.ErrCiphertext)
}

// A value sealed at a place opens there alone, through a rotation, a re-seal and the retirement of the
// old key.
func TestAValueSealedAtAPlaceOpensThereAlone(t *testing.T) {
	oldKS, err := secrets.GenerateKeysetBase64()
	require.NoError(t, err)
	old := cipherOf(t, oldKS)
	sealed, err := old.EncryptAt([]byte("payload"), "row:1")
	require.NoError(t, err)
	_, elsewhere := old.DecryptAt(sealed, "row:2")
	require.ErrorIs(t, elsewhere, secrets.ErrCiphertext)

	newKS, err := secrets.Rotate(oldKS)
	require.NoError(t, err)
	rewrapped, changed, err := cipherOf(t, newKS).RewrapAt(sealed, "row:1")
	require.NoError(t, err)
	require.True(t, changed)
	retiredKS, err := secrets.Retire(newKS)
	require.NoError(t, err)
	retired := cipherOf(t, retiredKS)

	got, err := retired.DecryptAt(rewrapped, "row:1")
	require.NoError(t, err)
	assert.Equal(t, "payload", string(got))
	_, elsewhere = retired.DecryptAt(rewrapped, "row:2")
	assert.ErrorIs(t, elsewhere, secrets.ErrCiphertext)
}

func TestCurrentRejectsAValueWithNoKeyId(t *testing.T) {
	_, err := testCipher(t).Current("AAAA")
	assert.ErrorIs(t, err, secrets.ErrCiphertext)
}

func TestAKeysetChangeNeedsAKeyset(t *testing.T) {
	_, rotateErr := secrets.Rotate("")
	_, retireErr := secrets.Retire(" \n")

	require.ErrorIs(t, rotateErr, secrets.ErrNoKeyset)
	require.ErrorIs(t, retireErr, secrets.ErrNoKeyset)
}
