package site_test

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// An Automation is not published from a From on no verified Sending domain (ADR 0233): the site
// API refuses with the problem code unverified_from, whose detail names the Integration and its
// From, and the Automation stays as it was.
func TestSitePublishingAnAutomationFromAnUnverifiedFromIsRefused(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.LapsedOwnerEmail)
	ctx := t.Context()

	_, err := c.SiteAutomationsPublish(ctx, &siteapi.RevisionInput{Revision: siteapi.Revision(env.AutomationRevision(ctx, t, int64(fixtures.AutomationLapsedWinBackID)))},
		siteapi.SiteAutomationsPublishParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.LapsedID), ID: idStr(fixtures.AutomationLapsedWinBackID)})

	refused := testhelper.SiteRefusal(t, err, http.StatusConflict)
	assert.Equal(t, siteapi.ProblemCodeUnverifiedFrom, refused.Code)
	assert.Contains(t, refused.Detail.Value, fixtures.IntegrationLapsedDefaultName)
	assert.Contains(t, refused.Detail.Value, "hello@"+fixtures.SendingDomainLapsedDomain)
}
