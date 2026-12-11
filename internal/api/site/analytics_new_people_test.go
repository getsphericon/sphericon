package site_test

import (
	"net/http"
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

func TestSiteAnalyticsNewPeopleRequireAuth(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteAnonymous(t)

	_, err := c.SiteAnalyticsNewPeople(t.Context(), siteapi.SiteAnalyticsNewPeopleParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID)})
	require.Error(t, err)
}

func TestSiteAnalyticsNewPeopleIsRefusedForAForeignWorkspace(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)

	_, err := c.SiteAnalyticsNewPeople(t.Context(), siteapi.SiteAnalyticsNewPeopleParams{WorkspaceId: testhelper.EID[siteapi.EntityId](999999)})
	testhelper.SiteRefusal(t, err, http.StatusNotFound)
}

func TestEveryRoleReadsTheNewPeopleReport(t *testing.T) {
	clock := testhelper.NewClock(time.Now())
	env := testhelper.Setup(t, testhelper.WithClock(clock.Now))
	// The report runs on the instant the fixtures count from, so its days are known.
	clock.Set(env.FixturesNow())
	days := testhelper.TrailingDays(env.FixturesNow().UTC(), 7)
	ctx := t.Context()

	for _, email := range []string{fixtures.OwnerJohnEmail, fixtures.AdminAliceEmail, fixtures.MemberMaryEmail} {
		c := env.SiteActor(t, email)
		res, err := c.SiteAnalyticsNewPeople(ctx, siteapi.SiteAnalyticsNewPeopleParams{
			WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID),
			Range:       siteapi.NewOptSiteAnalyticsRange(siteapi.SiteAnalyticsRange7d),
		})
		require.NoError(t, err, email)
		report := res
		dates := lo.Map(report.Timeseries, func(p siteapi.SiteNewPeoplePoint, _ int) string { return p.Date })
		assert.Equal(t, days, dates, email)
	}
}
