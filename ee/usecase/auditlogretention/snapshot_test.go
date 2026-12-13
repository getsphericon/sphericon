package auditlogretention_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ee/licensekey"
	entusage "github.com/getsphericon/sphericon/ent/usage"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

func TestPruneNeverRemovesAClosedUsageSnapshot(t *testing.T) {
	env := testhelper.Setup(t)
	closed := []int64{fixtures.ShredderUsageSnapshotID}

	n, err := retention(env, testhelper.License(t, licensekey.FeatureRetention), func() time.Time { return febFirst.AddDate(5, 0, 0) }).Prune(t.Context(), fixtures.ShredderID)
	require.NoError(t, err)

	assert.Equal(t, 1, n, "the prune ran and removed Shredder's one old Audit entry")
	kept, err := env.DB.Scoped(fixtures.ShredderID).Usage().Query().Where(entusage.FinalizedAtNotNil()).IDs(t.Context())
	require.NoError(t, err)
	assert.ElementsMatch(t, closed, kept, "snapshots outlive the retention window")
}
