package messagetoken_test

import (
	"strconv"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/domain/sending/messagetoken"
	"github.com/getsphericon/sphericon/internal/kernel/linktarget"
	"github.com/getsphericon/sphericon/internal/kernel/secrets"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendingsource"
)

const forgeSecret = "secret"

// signed returns a token validly signed with the tracker's secret but carrying
// arbitrary claims, so Decode* must reject it on content, not signature.
func signed(t *testing.T, claims jwt.MapClaims) string {
	t.Helper()
	tok, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString([]byte(forgeSecret))
	require.NoError(t, err)
	return tok
}

func testCipher(t *testing.T) *secrets.Cipher {
	t.Helper()
	keyset, err := secrets.GenerateKeysetBase64()
	require.NoError(t, err)
	cipher, err := secrets.NewCipher(keyset)
	require.NoError(t, err)
	return cipher
}

func newTracker(t *testing.T) *messagetoken.Tracker {
	t.Helper()
	return messagetoken.New(testCipher(t), forgeSecret, "https://app.test", time.Now)
}

func TestDecodeRejectsMalformedClaims(t *testing.T) {
	tr := newTracker(t)
	for name, c := range map[string]struct {
		claims jwt.MapClaims
		want   string
	}{
		"missing mid": {jwt.MapClaims{"ws": strconv.FormatInt(1, 10)}, "missing mid or ws claim"},
		"missing ws":  {jwt.MapClaims{"mid": strconv.FormatInt(5, 10)}, "missing mid or ws claim"},
		"numeric mid": {jwt.MapClaims{"mid": 5, "ws": strconv.FormatInt(1, 10)}, "Claims.mid of type int64"},
		"non-int mid": {jwt.MapClaims{"mid": "five", "ws": strconv.FormatInt(1, 10)}, "Claims.mid of type int64"},
	} {
		t.Run(name, func(t *testing.T) {
			_, err := tr.Decode(signed(t, c.claims))
			assert.ErrorContains(t, err, c.want)
		})
	}
	_, err := tr.Decode("garbage")
	assert.ErrorIs(t, err, jwt.ErrTokenMalformed)
}

func TestURLsCarryDecodableTokens(t *testing.T) {
	tr := messagetoken.New(testCipher(t), forgeSecret, "https://app.test", time.Now)

	u, err := tr.UnsubscribeURL(linktarget.Unsubscribe{Channel: channels.Email, Source: sendingsource.Broadcasts(), Destination: "a@b.com", WorkspaceID: 1})
	require.NoError(t, err)
	require.Contains(t, u, "https://app.test/e/u/")
	target, err := tr.DecodeUnsub(u[len("https://app.test/e/u/"):])
	require.NoError(t, err)
	assert.Equal(t, "a@b.com", target.Destination)

	c, err := tr.ConfirmURL(linktarget.Confirmation{Destination: "a@b.com", WorkspaceID: 1, ContactID: 2})
	require.NoError(t, err)
	require.Contains(t, c, "https://app.test/e/confirm/")
	ct, err := tr.DecodeConfirm(c[len("https://app.test/e/confirm/"):])
	require.NoError(t, err)
	assert.Equal(t, int64(2), ct.ContactID)
}
