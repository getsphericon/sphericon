package site_test

import (
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// The Instance is no way a Contact comes to be (ADR 0231): what it creates is a Data source's.
func TestNeitherContractListsTheInstanceAsCreatedVia(t *testing.T) {
	site := lo.Map(siteapi.ContactCreatedVia("").AllValues(), func(v siteapi.ContactCreatedVia, _ int) string { return string(v) })
	external := lo.Map(externalapi.ContactCreatedVia("").AllValues(), func(v externalapi.ContactCreatedVia, _ int) string { return string(v) })

	want := []string{"manual", "api", "tracker", "import", "event_source", "onsite_form", "data_source"}
	assert.ElementsMatch(t, want, site)
	assert.ElementsMatch(t, want, external)
}

// A User's new Contact is shown in the Data source series and is no sign-up of the window (ADR 0138). The fixture
// Contacts of the Activity Workspace are older than the window.
func TestTheNewPeopleReportShowsAUsersContactAsADataSources(t *testing.T) {
	env := testhelper.Setup(t)
	reader := env.SiteActor(t, fixtures.ActivityDestinationOwnerEmail)
	recordFactOf(t, env, fixtures.OwnerJohnID)
	params := siteapi.SiteAnalyticsNewPeopleParams{
		WorkspaceID: eid(fixtures.ActivityDestinationID), Range: siteapi.NewOptSiteAnalyticsRange(siteapi.SiteAnalyticsRange7d),
	}

	report, err := reader.SiteAnalyticsNewPeople(t.Context(), params)

	require.NoError(t, err)
	shown := lo.SumBy(report.Timeseries, func(p siteapi.SiteNewPeoplePoint) int { return int(p.DataSource) })
	assert.Equal(t, 1, shown)
	assert.Zero(t, report.Total)
}
