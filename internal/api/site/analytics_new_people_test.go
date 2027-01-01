package site_test

import (
	"net/http"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

func TestSiteAnalyticsNewPeopleIsRefusedForAForeignWorkspace(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteAnalyticsNewPeopleParams{WorkspaceID: eid(fixtures.GlobexID)}

	_, err := john.SiteAnalyticsNewPeople(t.Context(), params)

	testhelper.SiteRefusal(t, err, http.StatusNotFound)
}

func TestEveryRoleReadsTheNewPeopleReport(t *testing.T) {
	for role, email := range analyticsReaders {
		t.Run(role, func(t *testing.T) {
			// The report runs on the instant the fixtures count from, so its days are known.
			env := testhelper.SetupAtFixturesNow(t)
			reader := env.SiteActor(t, email)
			params := siteapi.SiteAnalyticsNewPeopleParams{
				WorkspaceID: eid(fixtures.AcmeID), Range: siteapi.NewOptSiteAnalyticsRange(siteapi.SiteAnalyticsRange7d),
			}

			report, err := reader.SiteAnalyticsNewPeople(t.Context(), params)

			require.NoError(t, err)
			dates := lo.Map(report.Timeseries, func(p siteapi.SiteNewPeoplePoint, _ int) string { return p.From })
			assert.Equal(t, testhelper.TrailingDays(env.FixturesNow().UTC(), 7), dates)
		})
	}
}
