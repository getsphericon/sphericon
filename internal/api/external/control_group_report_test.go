package external_test

import (
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// Any token of a Workspace reads its Control group report (ADR 0163), as it reads the Workspace:
// Holdout's March period, its groups and their revenue per Contact in cents.
func TestATokenReadsTheControlGroupReport(t *testing.T) {
	env := testhelper.Setup(t)

	got, err := env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.HoldoutID)).WorkspaceControlGroupReport(t.Context())
	require.NoError(t, err)

	starts := lo.Map(got.Response.Periods, func(p externalapi.ControlGroupPeriodReport, _ int) string {
		return time.Time(p.StartedAt).UTC().Format(time.DateOnly)
	})
	require.Equal(t, []string{"2026-03-01"}, starts, "the Holdout's one period, of March")
	march := got.Response.Periods[0]
	assert.False(t, march.EndedAt.Null)
	assert.Equal(t, "USD", string(march.ReportingCurrency.Value))
	assert.Equal(t, []int32{185, 1815}, []int32{march.ControlGroupContacts, march.RestContacts})
	assert.InDelta(t, 1300.0/185, march.RevenuePerContact.ControlGroup, 1e-9)
	assert.False(t, march.RevenuePerContact.Lower.Null, "both groups hold two Contacts or more")
}
