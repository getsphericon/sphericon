package whatsapp_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/libs/whatsapp"
)

func TestTokenUser(t *testing.T) {
	api, received := graphAPI(t, ok(`{"id": "122100000000000001"}`))

	user, err := api.TokenUser(t.Context(), "token-1")

	require.NoError(t, err)
	assert.Equal(t, "122100000000000001", user)
	assert.Equal(t, []request{{Method: "GET", Path: "/v27.0/me", Authorization: "Bearer token-1"}}, *received)
}

func TestTokenUserMissing(t *testing.T) {
	api, _ := graphAPI(t, ok(`{}`))

	_, err := api.TokenUser(t.Context(), "token-1")

	var unusable *whatsapp.ResponseError
	require.ErrorAs(t, err, &unusable)
}
