package secrets_test

import (
	"bytes"
	"encoding/base64"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/tink-crypto/tink-go/v2/aead"
	"github.com/tink-crypto/tink-go/v2/insecurecleartextkeyset"
	"github.com/tink-crypto/tink-go/v2/keyset"

	"github.com/getsphericon/sphericon/internal/kernel/secrets"
)

func testCipher(t *testing.T) *secrets.Cipher {
	t.Helper()
	ks, err := secrets.GenerateKeysetBase64()
	require.NoError(t, err)
	c, err := secrets.NewCipher(ks)
	require.NoError(t, err)
	return c
}

func TestCipherRoundTrip(t *testing.T) {
	c := testCipher(t)

	plaintext := []byte(`{"host":"smtp.example.com","password":"s3cret"}`)
	enc, err := c.Encrypt(plaintext)
	require.NoError(t, err)
	assert.NotContains(t, enc, "s3cret", "secret is not stored in cleartext")

	dec, err := c.Decrypt(enc)
	require.NoError(t, err)
	assert.Equal(t, plaintext, dec)
}

func TestJSONRoundTrip(t *testing.T) {
	c := testCipher(t)
	settings := map[string]string{"host": "smtp.example.com", "password": "s3cret"}

	sealed, err := secrets.SealJSON(c, settings)
	require.NoError(t, err)
	opened, err := secrets.OpenJSON[map[string]string](c, sealed)
	require.NoError(t, err)
	assert.Equal(t, settings, opened)

	// The password decodes although the host does not: nothing of it comes back.
	type numericHost struct {
		Password string `json:"password"`
		Host     int    `json:"host"`
	}
	partial, err := secrets.OpenJSON[numericHost](c, sealed)
	require.ErrorContains(t, err, "cannot unmarshal string")
	require.NotErrorIs(t, err, secrets.ErrCiphertext)
	assert.NotContains(t, err.Error(), "s3cret")
	assert.Zero(t, partial)

	_, err = secrets.OpenJSON[map[string]string](testCipher(t), sealed)
	require.ErrorIs(t, err, secrets.ErrCiphertext)
}

func TestSealedTokenAuthenticatesItsPurpose(t *testing.T) {
	c := testCipher(t)
	plaintext := []byte("payload")
	token, err := c.SealToken(plaintext, "test:one")
	require.NoError(t, err)

	got, err := c.OpenToken(token, "test:one")
	require.NoError(t, err)
	assert.Equal(t, plaintext, got)

	_, err = c.OpenToken(token, "test:two")
	require.ErrorIs(t, err, secrets.ErrCiphertext)
	_, err = c.OpenToken(token+"\n", "test:one")
	require.ErrorIs(t, err, secrets.ErrCiphertext)

	stored, err := c.Encrypt(plaintext)
	require.NoError(t, err)
	raw, err := base64.StdEncoding.DecodeString(stored)
	require.NoError(t, err)
	_, err = c.OpenToken(base64.RawURLEncoding.EncodeToString(raw), "test:one")
	require.ErrorIs(t, err, secrets.ErrCiphertext)
}

func TestNewCipherRejectsBadKeyset(t *testing.T) {
	_, err := secrets.NewCipher("")
	require.ErrorContains(t, err, "there is no encryption keyset")

	_, err = secrets.NewCipher("not-base64!!!")
	require.ErrorContains(t, err, "decode encryption keyset")

	_, err = secrets.NewCipher("aGVsbG8td29ybGQ=") // valid base64, not a keyset
	require.ErrorContains(t, err, "invalid keyset")
}

func TestDecryptRejectsTamperedOrForeign(t *testing.T) {
	c := testCipher(t)

	_, err := c.Decrypt("not-base64!!!")
	require.ErrorIs(t, err, secrets.ErrCiphertext)

	enc, err := c.Encrypt([]byte("payload"))
	require.NoError(t, err)
	_, err = c.Decrypt(enc + "tampered")
	require.ErrorIs(t, err, secrets.ErrCiphertext)

	// Ciphertext from a different keyset must not decrypt.
	other := testCipher(t)
	foreign, err := other.Encrypt([]byte("payload"))
	require.NoError(t, err)
	_, err = c.Decrypt(foreign)
	assert.ErrorIs(t, err, secrets.ErrCiphertext)
}

// A RAW primary key writes no key id into its ciphertext: its empty prefix would match every stored
// value, so Current could never tell an old value from a current one.
func TestNewCipherRefusesAPrimaryKeyWithoutTheTinkPrefix(t *testing.T) {
	kh, err := keyset.NewHandle(aead.AES256GCMNoPrefixKeyTemplate())
	require.NoError(t, err)
	buf := new(bytes.Buffer)
	require.NoError(t, insecurecleartextkeyset.Write(kh, keyset.NewBinaryWriter(buf)))

	_, err = secrets.NewCipher(base64.StdEncoding.EncodeToString(buf.Bytes()))

	assert.ErrorContains(t, err, "TINK output prefix")
}
