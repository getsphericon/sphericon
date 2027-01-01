package site_test

import (
	"net/http"
	"testing"

	"github.com/brianvoe/gofakeit/v7"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/definitionstate"
)

// An Automation is not published from a From on no verified Sending domain (ADR 0233): the refusal has
// the problem code unverified_from and names the Integration and its From, and the draft stays a draft.
func TestSiteAutomationsPublishRefusesAnUnverifiedFrom(t *testing.T) {
	env := testhelper.Setup(t)
	owner := env.SiteActor(t, fixtures.LapsedOwnerEmail)
	params := siteapi.SiteAutomationsPublishParams{WorkspaceID: eid(fixtures.LapsedID), AutomationID: eid(fixtures.AutomationLapsedWinBackID)}
	form := &siteapi.RevisionInput{Revision: 1}

	_, err := owner.SiteAutomationsPublish(t.Context(), form, params)

	refused := testhelper.SiteRefusal(t, err, http.StatusConflict)
	assert.Equal(t, siteapi.SiteErrorCodeUnverifiedFrom, refused.Code.Value)
	assert.Contains(t, testhelper.SiteMessage(refused), fixtures.IntegrationLapsedDefaultName)
	assert.Contains(t, testhelper.SiteMessage(refused), "hello@"+fixtures.SendingDomainLapsedDomain)
	draft := env.Unscoped.AutomationVersion.GetX(t.Context(), fixtures.AutomationLapsedWinBackVersionID)
	assert.Equal(t, definitionstate.PublicationStateDraft, draft.PublicationState)
}

// A draft started by a checkout that no purchase ends is saved with a warning.
func TestSiteAutomationsUpdateWarnsOfACheckoutNoPurchaseEnds(t *testing.T) {
	env := testhelper.Setup(t)
	owner := env.SiteActor(t, fixtures.LapsedOwnerEmail)
	params := siteapi.SiteAutomationsUpdateParams{WorkspaceID: eid(fixtures.LapsedID), AutomationID: eid(fixtures.AutomationLapsedWinBackID)}
	form := fakeAutomationForm(gofakeit.New(1))
	form.Trigger = siteapi.NewOptAutomationTriggerInput(testhelper.SiteTrigger("Checkout Started"))

	updated, err := owner.SiteAutomationsUpdate(t.Context(), form, params)

	require.NoError(t, err)
	codes := lo.Map(updated.Draft.Value.StructuralWarnings, func(w siteapi.AutomationStructuralWarning, _ int) string { return string(w.Code) })
	assert.Equal(t, []string{"purchase_ending_missing"}, codes)
}
