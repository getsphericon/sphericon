package site_test

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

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

	workspace := testhelper.EID[siteapi.EntityID](fixtures.LapsedID)
	id := idStr(fixtures.AutomationLapsedWinBackID)
	draft, err := c.SiteAutomationsUpdate(ctx, &siteapi.SiteUpdateAutomationInput{
		Trigger: siteapi.NewOptAutomationTriggerInput(testhelper.SiteTrigger("Checkout Started")),
	}, siteapi.SiteAutomationsUpdateParams{WorkspaceID: workspace, AutomationID: id})
	require.NoError(t, err)
	require.NotEmpty(t, draft.Draft.Value.StructuralWarnings)
	assert.Equal(t, "purchase_ending_missing", string(draft.Draft.Value.StructuralWarnings[0].Code))

	_, err = c.SiteAutomationsPublish(ctx, &siteapi.RevisionInput{Revision: draft.Revision},
		siteapi.SiteAutomationsPublishParams{WorkspaceID: workspace, AutomationID: id})

	refused := testhelper.SiteRefusal(t, err, http.StatusConflict)
	assert.Equal(t, siteapi.SiteErrorCodeUnverifiedFrom, refused.Code.Value)
	assert.Contains(t, testhelper.SiteMessage(refused), fixtures.IntegrationLapsedDefaultName)
	assert.Contains(t, testhelper.SiteMessage(refused), "hello@"+fixtures.SendingDomainLapsedDomain)
}
