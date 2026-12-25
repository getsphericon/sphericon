package auditentries_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ee/eetest"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/usecase/marketingarmingupgrade"
)

// The stored Audit log is the only proof that a Broadcast now back in draft was once scheduled, so
// the upgrade of marketing email arming reads it.
func TestTheArmingUpgradeReadsARetainedUnscheduling(t *testing.T) {
	at := time.Date(2026, time.December, 16, 15, 0, 0, 0, time.UTC)
	env := eetest.Setup(t, testhelper.WithClock(func() time.Time { return at }))
	before := env.DB.Workspace.GetX(t.Context(), fixtures.UnscheduledArmingID)
	require.Nil(t, before.MarketingEmailArmedAt)

	// test writes: the upgrade is the operation under test
	require.NoError(t, testhelper.Module[*marketingarmingupgrade.UseCase](env).Apply(t.Context()))

	after := env.DB.Workspace.GetX(t.Context(), fixtures.UnscheduledArmingID)
	require.NotNil(t, after.MarketingEmailArmedAt)
	require.NotNil(t, after.SecondFactorRequiredAt)
	assert.Equal(t, at, after.MarketingEmailArmedAt.UTC())
	assert.Equal(t, at, after.SecondFactorRequiredAt.UTC())
}
