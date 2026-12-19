package config_test

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/config"
)

func FuzzProviderOAuthApps(f *testing.F) {
	f.Add([]byte(`{}`))
	f.Add([]byte(`{"fixture-store":{"clientId":"fixture-client","clientSecret":"fixture-secret"}}`))
	f.Add([]byte(`{"fixture-store":{"clientId":"fixture-client"}}`))
	f.Add([]byte(`{} {}`))
	f.Fuzz(checkProviderOAuthApps)
}

func checkProviderOAuthApps(t *testing.T, raw []byte) {
	t.Helper()
	var apps config.ProviderOAuthApps
	if err := apps.UnmarshalText(raw); err != nil {
		require.Nil(t, apps)
		return
	}
	for id, app := range apps {
		require.NotEmpty(t, id)
		require.NotEmpty(t, app.ClientID)
		require.NotEmpty(t, app.ClientSecret)
	}
	encoded, err := json.Marshal(apps)
	require.NoError(t, err)
	var roundTrip config.ProviderOAuthApps
	require.NoError(t, roundTrip.UnmarshalText(encoded))
	require.Equal(t, apps, roundTrip)
}
