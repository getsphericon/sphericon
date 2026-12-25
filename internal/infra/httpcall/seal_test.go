package httpcall_test

import (
	"testing"

	"github.com/getsphericon/sphericon/internal/kernel/i18n"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/infra/httpcall"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/httpspec"
)

// storedCall is a call with a secret header and a signing secret, as it is stored.
func storedCall(t *testing.T) httpspec.Call {
	t.Helper()
	stored, err := httpcall.Seal(testhelper.Cipher(t), httpspec.Call{
		URL:     "https://hooks.example.com/a",
		Headers: []httpspec.Header{{Name: "Authorization", Value: "Bearer token"}},
		Secret:  "whsec_c2VjcmV0",
		Body:    `{}`,
	}, httpspec.Call{}, i18n.ReasonsHttpStep)
	require.NoError(t, err)
	return stored
}

// edit saves the stored call again with url and the header's value and the secret as given.
func edit(t *testing.T, url, header, secret string) (httpcall.Opened, error) {
	t.Helper()
	cipher := testhelper.Cipher(t)
	sealed, err := httpcall.Seal(cipher, httpspec.Call{
		URL:     url,
		Headers: []httpspec.Header{{Name: "Authorization", Value: header}},
		Secret:  secret,
		Body:    `{}`,
	}, storedCall(t), i18n.ReasonsHttpStep)
	if err != nil {
		return httpcall.Opened{}, err
	}
	return httpcall.Open(cipher, sealed)
}

func TestSealKeepsSecretsForTheSameOrigin(t *testing.T) {
	got, err := edit(t, "https://HOOKS.example.com:443/b?x=1", "", "")

	require.NoError(t, err)
	assert.Equal(t, map[string]string{"Authorization": "Bearer token"}, got.Headers)
	assert.Equal(t, "whsec_c2VjcmV0", got.Secret)
}

func TestSealAsksForSecretsAgainForAnotherOrigin(t *testing.T) {
	cases := []struct{ name, url, header, secret, field string }{
		{"another host, header blank", "https://other.example.com/a", "", "whsec_bmV3", "headers[0].value"},
		{"another scheme, header blank", "http://hooks.example.com/a", "", "whsec_bmV3", "headers[0].value"},
		{"another port, secret blank", "https://hooks.example.com:8443/a", "Bearer new", "", "secret"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			_, err := edit(t, c.url, c.header, c.secret)

			var refused httpcall.InvalidError
			require.ErrorAs(t, err, &refused)
			assert.Equal(t, c.field, refused.Field)
		})
	}
}
