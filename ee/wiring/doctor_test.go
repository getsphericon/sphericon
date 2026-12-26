package wiring_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/config"
	"github.com/getsphericon/sphericon/ee/licensekey"
	"github.com/getsphericon/sphericon/ee/wiring"
	"github.com/getsphericon/sphericon/internal/doctor"
)

func TestTheDoctorReportsTheLicenseKeysState(t *testing.T) {
	now := time.Date(2026, time.October, 19, 12, 0, 0, 0, time.UTC)
	// The test profile trusts the development key.
	cfg, err := config.Load(config.EnvTest)
	require.NoError(t, err)
	issue := func(expires time.Time) string {
		key, err := licensekey.Issue(licensekey.DevPrivateKey(), &expires, licensekey.FeatureAudit)
		require.NoError(t, err)
		return key
	}

	for name, tc := range map[string]struct {
		key    string
		status doctor.Status
		detail string
	}{
		"none":    {key: "", status: doctor.Pass, detail: "none"},
		"valid":   {key: issue(now.Add(24 * time.Hour)), status: doctor.Pass, detail: "audit"},
		"expired": {key: issue(now.Add(-24 * time.Hour)), status: doctor.Warn, detail: "expired on 2026-10-18"},
		"invalid": {key: "not.a.key", status: doctor.Fail, detail: "not valid"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Setenv("SPHERICON_LICENSE_KEY", tc.key)

			c := wiring.CheckLicense(cfg, now)

			assert.Equal(t, "license key", c.Name)
			assert.Equal(t, tc.status, c.Status)
			assert.Contains(t, c.Detail, tc.detail)
		})
	}
}
