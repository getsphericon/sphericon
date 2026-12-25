package wiring_test

import (
	"os"
	"testing"

	"github.com/caarlos0/env/v11"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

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

// A variable the Edition reads and does not name is reported to the operator as read by nothing, and one
// missing from the reference means the generation was not rerun.
func TestEveryVariableOfTheEditionIsNamedAndInTheReference(t *testing.T) {
	params, err := env.GetFieldParams(&wiring.Environment{})
	require.NoError(t, err)
	read := lo.Map(params, func(p env.FieldParams, _ int) string { return p.Key })
	raw, err := os.ReadFile("../CONFIGURATION.md")
	require.NoError(t, err)
	reference := string(raw)

	assert.Subset(t, wiring.Variables, read)
	for _, name := range read {
		assert.Contains(t, reference, "`"+name+"`", "%s is missing: run `mise run generate:configdoc`", name)
	}
}
