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
	closed, err := env.DB.Scoped(fixtures.AcmeID).Usage().Query().Where(entusage.FinalizedAtNotNil()).IDs(t.Context())
	require.NoError(t, err)
	require.Equal(t, []int64{fixtures.AcmeUsageSnapshotID}, closed, "the fixture snapshot of December 2025 is closed")
	env.DB.Workspace.Update().SetRetentionDays(1).ExecX(t.Context())

	n := pruneEach(t, retention(env, testhelper.License(t, licensekey.FeatureRetention), func() time.Time { return febFirst.AddDate(5, 0, 0) }))

	assert.Positive(t, n, "the prune ran and removed the old Audit entries")
	kept, err := env.DB.Scoped(fixtures.AcmeID).Usage().Query().Where(entusage.FinalizedAtNotNil()).IDs(t.Context())
	require.NoError(t, err)
	assert.Equal(t, []int64{fixtures.AcmeUsageSnapshotID}, kept, "snapshots outlive the retention window")
}
