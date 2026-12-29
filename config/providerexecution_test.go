package config_test

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/config"
)

func FuzzProviderExecution(f *testing.F) {
	f.Add([]byte(`{}`))
	f.Add([]byte(`{"services":{"sms":{"address":"executor.example.com:8443"}},"routes":{"vonage":"sms"},"allowed":[],"experimental":["plivo"]}`))
	f.Add([]byte(`{"unknown":true}`))
	f.Add([]byte(`{} {}`))
	f.Fuzz(checkProviderExecution)
}

func checkProviderExecution(t *testing.T, raw []byte) {
	t.Helper()
	var execution config.ProviderExecution
	if err := execution.UnmarshalText(raw); err != nil {
		require.Equal(t, config.ProviderExecution{}, execution)
		return
	}
	encoded, err := json.Marshal(execution)
	require.NoError(t, err)
	var roundTrip config.ProviderExecution
	require.NoError(t, roundTrip.UnmarshalText(encoded))
	require.Equal(t, execution, roundTrip)
}
