package connections_test

import (
	"net/http"
	"testing"

	"github.com/getsphericon/integrations/providers/vonage"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/domain/sending/connections"
	"github.com/getsphericon/sphericon/internal/domain/sending/providercatalog"
)

func vonageAccount(t *testing.T, authorization map[string]string) connections.SMSAccount {
	t.Helper()
	setup, status := providercatalog.ManifestSetup(vonage.New(http.DefaultClient, "https://api.example.com").Manifest())
	require.Equal(t, providercatalog.SetupSMS, status)
	return connections.SMSAccount{Provider: setup.ProviderID, Version: setup.Version, Setup: setup, Authorization: authorization}
}

func TestSMSCallbackCredentialsAreTheManifestsCallbackFields(t *testing.T) {
	account := vonageAccount(t, map[string]string{"apiKey": "key", "apiSecret": "secret", "signatureSecret": "signing"})

	assert.Equal(t, map[string]string{"apiKey": "key", "signatureSecret": "signing"}, account.CallbackCredentials())
}

func TestSMSCallbackCredentialsNeedEveryCallbackOnlyField(t *testing.T) {
	account := vonageAccount(t, map[string]string{"apiKey": "key", "apiSecret": "secret"})

	assert.Empty(t, account.CallbackCredentials())
}
