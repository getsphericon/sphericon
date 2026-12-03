package erasures_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ee/domain/insights/erasures"
	"github.com/getsphericon/sphericon/ee/licensekey"
	"github.com/getsphericon/sphericon/ent/erasure"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// The Event retention default (ADR 0019): the fixtures hold one Erasure 500 days old and
// one 3 days old in Acme.
const window = 400 * 24 * time.Hour

// pruneAt is the module under lic, on a clock stopped at now.
func pruneAt(env *testhelper.TestEnv, lic *licensekey.License, now time.Time) *erasures.Module {
	return erasures.New(env.DB, lic, env.Cipher, func() time.Time { return now })
}

func acmeHas(t *testing.T, env *testhelper.TestEnv, id int64) bool {
	t.Helper()
	exists, err := env.DB.Scoped(fixtures.AcmeID).Erasure().Query().Where(erasure.ID(id)).Exist(t.Context())
	require.NoError(t, err)
	return exists
}

// fixtureErasedAt is when the fixtures' old Erasure happened. The fixtures are dated relative to
// the moment they load, so a test names its clock relative to that row instead of the wall clock.
func fixtureErasedAt(t *testing.T, env *testhelper.TestEnv) time.Time {
	t.Helper()
	old, err := env.DB.Scoped(fixtures.AcmeID).Erasure().Get(t.Context(), fixtures.AcmeOldErasureID)
	require.NoError(t, err)
	return old.ErasedAt
}

func TestPruneRemovesErasuresOlderThanTheEventRetentionWindow(t *testing.T) {
	env := testhelper.Setup(t)
	lic := testhelper.License(t, licensekey.FeatureExport)

	// The old row is 500 days old and the recent one 3: a clock 401 days after the old row's
	// Erasure puts the old one just past the window and the recent one well inside it.
	now := fixtureErasedAt(t, env).Add(window + 24*time.Hour)

	removed, err := pruneAt(env, lic, now).Prune(t.Context(), window)

	require.NoError(t, err)
	assert.Equal(t, 1, removed)
	oldKept := acmeHas(t, env, fixtures.AcmeOldErasureID)
	assert.False(t, oldKept, "past the window")
	recentKept := acmeHas(t, env, fixtures.AcmeRecentErasureID)
	assert.True(t, recentKept, "inside the window")
}

func TestPruneKeepsEveryErasureWhenRetentionIsOff(t *testing.T) {
	env := testhelper.Setup(t)
	lic := testhelper.License(t, licensekey.FeatureExport)

	now := fixtureErasedAt(t, env).AddDate(10, 0, 0)

	removed, err := pruneAt(env, lic, now).Prune(t.Context(), 0)

	require.NoError(t, err)
	assert.Zero(t, removed)
	oldKept := acmeHas(t, env, fixtures.AcmeOldErasureID)
	assert.True(t, oldKept)
}

func TestPruneWithoutTheExportLicenseRemovesNothing(t *testing.T) {
	env := testhelper.Setup(t)

	now := fixtureErasedAt(t, env).Add(window + 24*time.Hour)

	removed, err := pruneAt(env, testhelper.License(t, licensekey.FeatureAudit), now).Prune(t.Context(), window)

	require.NoError(t, err)
	assert.Zero(t, removed)
	oldKept := acmeHas(t, env, fixtures.AcmeOldErasureID)
	assert.True(t, oldKept)
}
