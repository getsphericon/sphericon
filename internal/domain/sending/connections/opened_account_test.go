package connections_test

import (
	"net/http"
	"testing"

	"github.com/getsphericon/integrations/providers/vonage"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"pgregory.net/rapid"

	"github.com/getsphericon/sphericon/internal/domain/sending/connections"
	"github.com/getsphericon/sphericon/internal/domain/sending/providercatalog"
)

func vonageAccount(t require.TestingT, authorization map[string]string) connections.OpenedAccount {
	manifest := vonage.New(http.DefaultClient, "https://api.example.com").Manifest
	setup, status := providercatalog.ManifestSetup(manifest)
	require.Equal(t, providercatalog.SetupAccountSchema, status)
	return connections.OpenedAccount{Provider: setup.ProviderID, Version: setup.Version, Setup: setup, Authorization: authorization}
}

func TestSMSCallbackCredentialsAreTheManifestsCallbackFields(t *testing.T) {
	account := vonageAccount(t, map[string]string{"apiKey": "key", "apiSecret": "secret", "signatureSecret": "signing"})

	credentials := account.ForCallbacks().GetCredentials().GetValues()

	assert.Equal(t, map[string]string{"apiKey": "key", "signatureSecret": "signing"}, credentials)
}

func TestSMSCallbackCredentialsNeedEveryCallbackOnlyField(t *testing.T) {
	account := vonageAccount(t, map[string]string{"apiKey": "key", "apiSecret": "secret"})

	verifying := account.ForCallbacks()

	assert.Nil(t, verifying)
}

// Whatever the account holds, no account verifies its callbacks exactly when the signature secret
// (Vonage's one x-callback-only field) is, and otherwise it has the account's own x-callback values.
func TestSMSCallbackCredentialsFollowTheManifest(t *testing.T) {
	rapid.Check(t, func(rt *rapid.T) {
		value := rapid.SampledFrom([]string{"", "value"})
		authorization := map[string]string{
			"apiKey":          value.Draw(rt, "apiKey"),
			"apiSecret":       value.Draw(rt, "apiSecret"),
			"signatureSecret": value.Draw(rt, "signatureSecret"),
		}
		account := vonageAccount(rt, authorization)

		verifying := account.ForCallbacks()

		credentials := verifying.GetCredentials().GetValues()
		assert.Equal(rt, authorization["signatureSecret"] == "", verifying == nil)
		assert.Equal(rt, authorization["signatureSecret"], credentials["signatureSecret"])
		for name, got := range credentials {
			assert.True(rt, account.Setup.Account.Properties[name].Callback, name)
			assert.Equal(rt, authorization[name], got, name)
		}
	})
}
