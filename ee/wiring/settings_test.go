package wiring_test

import (
	"os"
	"testing"

	"github.com/caarlos0/env/v11"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/config"
	"github.com/getsphericon/sphericon/ee/wiring"
)

func TestTheSettingsComeFromTheEnvironment(t *testing.T) {
	t.Setenv("SPHERICON_LICENSE_KEY", "a-key")
	t.Setenv("SPHERICON_ANALYTICS_STORE_URL", "http://store.example")
	t.Setenv("SPHERICON_ANALYTICS_STORE_TOKEN", "a-token")

	settings, err := wiring.LoadSettings()

	require.NoError(t, err)
	assert.Equal(t, wiring.Environment{
		LicenseKey: "a-key", AnalyticsStoreURL: "http://store.example", AnalyticsStoreToken: "a-token",
	}, settings.Environment)
}

// The names reach the core, which otherwise tells the operator that nothing reads them and prints a secret
// the doctor would redact.
func TestTheCoreKnowsTheEditionsVariables(t *testing.T) {
	t.Setenv("SPHERICON_LICENSE_KEY", "a-key")
	t.Setenv("SPHERICON_ANALYTICS_STORE_TOKEN", "a-token")
	t.Setenv("SPHERICON_ANALYTICS_STORE_URL", "http://store.example")
	t.Setenv("SPHERICON_ANALYTICS_STORE_THREADS", "2")

	unknown := config.UnknownVariables(wiring.Variables()...)
	secrets := config.SecretValues(wiring.Variables()...)

	assert.NotContains(t, unknown, "SPHERICON_LICENSE_KEY")
	assert.NotContains(t, unknown, "SPHERICON_ANALYTICS_STORE_URL")
	assert.NotContains(t, unknown, "SPHERICON_ANALYTICS_STORE_THREADS")
	assert.Subset(t, secrets, []string{"a-key", "a-token"})
}

// A variable missing from the reference means the generation was not rerun.
func TestEveryVariableOfTheEditionIsInTheReference(t *testing.T) {
	params, err := env.GetFieldParams(&wiring.Environment{})
	require.NoError(t, err)
	raw, err := os.ReadFile("../CONFIGURATION.md")
	require.NoError(t, err)
	reference := string(raw)

	for _, p := range params {
		assert.Contains(t, reference, "`"+p.Key+"`", "%s is missing: run `mise run generate:configdoc`", p.Key)
	}
}
