package external_test

import (
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// The Results of the Control group's report (ADR 0404) over Holdout's 2,000 Contacts, 185 of them
// in March's group, and the Events of fixtures/events.yml.

// marchPeriod is Holdout's one period of the report.
func marchPeriod(t *testing.T, c *externalapi.Client) externalapi.ControlGroupPeriodReport {
	t.Helper()
	got, err := c.WorkspaceControlGroupReport(t.Context())
	require.NoError(t, err)
	starts := lo.Map(got.Periods, func(p externalapi.ControlGroupPeriodReport, _ int) string {
		return time.Time(p.StartedAt).UTC().Format(time.DateOnly)
	})
	require.Equal(t, []string{"2026-03-01"}, starts, "the Holdout's one period, of March")
	return got.Periods[0]
}

func TestTheControlGroupReportSharesEachResultByHand(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.HoldoutID, apitokens.ScopeResultsWrite))
	before := marchPeriod(t, c)

	for _, in := range []*externalapi.CreateWorkspaceResultInput{resultInput("Trial", "Trial Started"), resultInput("Call", "Call Booked")} {
		_, err := c.WorkspaceResultsCreate(t.Context(), in, externalapi.WorkspaceResultsCreateParams{})
		require.NoError(t, err)
	}
	march := marchPeriod(t, c)

	names := lo.Map(march.Results, func(r externalapi.ControlGroupResultComparison, _ int) string { return string(r.Name) })
	require.Equal(t, []string{"Trial", "Call"}, names)
	// 300013's three trials count once in the group; 300000's at the period's first instant and
	// 300001's outside it. 300017's before the period and at its end, 300002's after it and the
	// anonymous one count nowhere.
	trial := march.Results[0].ContactShare
	assert.InDelta(t, 1.0/185, trial.ControlGroup, 1e-12)
	assert.InDelta(t, 2.0/1815, trial.Rest, 1e-12)
	assert.InDelta(t, -0.0043034770, trial.Difference, 1e-9)
	assert.InDelta(t, -0.0150073204, trial.Lower.Value, 1e-9)
	assert.InDelta(t, 0.0064003663, trial.Upper.Value, 1e-9)
	call := march.Results[1].ContactShare
	assert.InDelta(t, 1.0/185, call.ControlGroup, 1e-12)
	assert.InDelta(t, 1.0/1815, call.Rest, 1e-12)
	assert.InDelta(t, -0.0048544412, call.Difference, 1e-9)

	march.Results = before.Results
	assert.Equal(t, before, march, "the Results change no figure of Orders")
}
