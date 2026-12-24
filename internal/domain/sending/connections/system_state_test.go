package connections

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/kernel/secrets"
)

// A release that knows no system state replaces the authorization on the row alone (ADR 0368), so a
// refresh kept beside it serves only the authorization it came from.
func TestARefreshedGrantServesOnlyTheAuthorizationItCameFrom(t *testing.T) {
	keyset, err := secrets.GenerateKeysetBase64()
	require.NoError(t, err)
	cipher, err := secrets.NewCipher(keyset)
	require.NoError(t, err)
	m := &Module{cipher: cipher}
	seal := func(authorization oauthAuthorization) string {
		sealed, err := secrets.SealJSON(cipher, authorization)
		require.NoError(t, err)
		return sealed
	}
	authorized := oauthAuthorization{AccessToken: "access-1", RefreshToken: "refresh-1"}
	refreshed := oauthAuthorization{AccessToken: "access-2", RefreshToken: "refresh-2", RefreshOf: grantDigest(authorized)}
	row := &ent.Connection{AuthorizationEncrypted: seal(authorized)}
	row.Edges.SystemState = &ent.ConnectionSystemState{RefreshedAuthorizationEncrypted: seal(refreshed)}

	serving, err := m.openGrant(row)
	require.NoError(t, err)
	assert.Equal(t, "access-2", serving.AccessToken)

	row.AuthorizationEncrypted = seal(oauthAuthorization{AccessToken: "access-3", RefreshToken: "refresh-3"})
	serving, err = m.openGrant(row)
	require.NoError(t, err)
	assert.Equal(t, "access-3", serving.AccessToken)
}
