package wiring_test

import (
	"testing"
	"time"

	"github.com/samber/do/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/config"
	"github.com/getsphericon/sphericon/ee/licensekey"
	"github.com/getsphericon/sphericon/ee/wiring"
	"github.com/getsphericon/sphericon/internal/app"
	"github.com/getsphericon/sphericon/internal/domain/instance/instancestates"
)

// grantOf is what the Edition grants an Instance of the Mode with this License key.
func grantOf(t *testing.T, mode config.Mode, key string) (app.EditionGrant, error) {
	t.Helper()
	t.Setenv("SPHERICON_LICENSE_KEY", key)
	injector := app.Container(&config.Config{IsDev: true, Mode: mode})
	wiring.Edition(injector)
	return do.Invoke[app.EditionGrant](injector)
}

// keyWith is a License key with these features, signed by the development key the test profile trusts.
func keyWith(t *testing.T, features ...licensekey.Feature) string {
	t.Helper()
	key, err := licensekey.Issue(licensekey.DevPrivateKey(), nil, features...)
	require.NoError(t, err)
	return key
}

func TestASaaSInstanceNeedsAKeyWithStaff(t *testing.T) {
	_, without := grantOf(t, config.ModeSaaS, "")
	_, lacking := grantOf(t, config.ModeSaaS, keyWith(t, licensekey.FeatureAudit))
	granted, err := grantOf(t, config.ModeSaaS, keyWith(t, licensekey.FeatureStaff))

	require.ErrorContains(t, without, "SPHERICON_LICENSE_KEY")
	require.ErrorContains(t, lacking, "staff")
	require.NoError(t, err)
	assert.Equal(t, []instancestates.LicenseFeature{instancestates.LicenseStaff}, granted.Features)
}

func TestASelfHostedInstanceRunsWithoutAKey(t *testing.T) {
	granted, err := grantOf(t, config.ModeSelfHosted, "")

	require.NoError(t, err)
	assert.False(t, granted.Licensed)
	assert.Empty(t, granted.Features)
}

// The Staff console shows when the key expired, and a gauge counts it (ADR 0035).
func TestAnExpiredKeyGrantsNothingAndSaysWhenItLapsed(t *testing.T) {
	expiredOn := time.Now().Add(-24 * time.Hour).Truncate(time.Second)
	key, err := licensekey.Issue(licensekey.DevPrivateKey(), &expiredOn, licensekey.FeatureStaff)
	require.NoError(t, err)

	granted, err := grantOf(t, config.ModeSelfHosted, key)

	require.NoError(t, err)
	assert.False(t, granted.Licensed)
	assert.Empty(t, granted.Features)
	assert.True(t, granted.LapsedAt.Equal(expiredOn), "lapsed at %s", granted.LapsedAt)
}
