package site_test

import (
	"net/http"
	"testing"

	"github.com/brianvoe/gofakeit/v7"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/definitionstate"
)

// automationVersionNumbers are the numbers of an Automation's live version and draft, 0 for one it lacks.
type automationVersionNumbers struct{ Live, Draft int32 }

func automationVersionNumbersOf(a *siteapi.SiteAutomationResource) automationVersionNumbers {
	return automationVersionNumbers{Live: a.Live.Value.Number, Draft: a.Draft.Value.Number}
}

// An Automation shows its live version and its draft side by side (ADR 0065), and what Publish would
// do: publish the draft, resume the live version, or nothing.
func TestSiteAutomationsGetShowsTheLiveVersionAndTheDraft(t *testing.T) {
	for name, tc := range map[string]struct {
		id       int64
		versions automationVersionNumbers
		decision siteapi.SitePublicationDecision
	}{
		"never published":     {fixtures.AutomationWinBackID, automationVersionNumbers{Draft: 1}, siteapi.SitePublicationDecisionPublish},
		"live with no edit":   {fixtures.AutomationHoldDemoID, automationVersionNumbers{Live: 1}, siteapi.SitePublicationDecisionNothingToPublish},
		"live with a draft":   {fixtures.AutomationWelcomeSeriesID, automationVersionNumbers{Live: 1, Draft: 2}, siteapi.SitePublicationDecisionPublish},
		"paused with no edit": {fixtures.AutomationNotifySlackID, automationVersionNumbers{Live: 1}, siteapi.SitePublicationDecisionResume},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			john := env.SiteActor(t, fixtures.OwnerJohnEmail)
			params := siteapi.SiteAutomationsGetParams{WorkspaceID: eid(fixtures.AcmeID), AutomationID: eid(tc.id)}

			got, err := john.SiteAutomationsGet(t.Context(), params)

			require.NoError(t, err)
			assert.Equal(t, tc.versions, automationVersionNumbersOf(got))
			assert.Equal(t, tc.decision, got.PublicationDecision)
		})
	}
}

// The review of what Publish would do gives the same decision, with the revision to publish.
func TestSiteAutomationsReviewGivesThePublicationDecision(t *testing.T) {
	for name, tc := range map[string]struct {
		id       int64
		decision siteapi.SitePublicationDecision
	}{
		"a draft":                {fixtures.AutomationWinBackID, siteapi.SitePublicationDecisionPublish},
		"a paused live version":  {fixtures.AutomationRepeatPurchaseID, siteapi.SitePublicationDecisionResume},
		"an active live version": {fixtures.AutomationHoldDemoID, siteapi.SitePublicationDecisionNothingToPublish},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			john := env.SiteActor(t, fixtures.OwnerJohnEmail)
			params := siteapi.SiteAutomationsReviewParams{WorkspaceID: eid(fixtures.AcmeID), AutomationID: eid(tc.id)}

			review, err := john.SiteAutomationsReview(t.Context(), params)

			require.NoError(t, err)
			assert.Equal(t, tc.decision, review.PublicationDecision)
			assert.Equal(t, siteapi.Revision(1), review.Revision)
		})
	}
}

// An update writes the draft only: the live version stays as it was. The name is not versioned.
func TestSiteAutomationsUpdateWritesTheDraft(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteAutomationsUpdateParams{WorkspaceID: eid(fixtures.AcmeID), AutomationID: eid(fixtures.AutomationTagOnEngagementID)}
	form := fakeAutomationForm(gofakeit.New(1))

	updated, err := john.SiteAutomationsUpdate(t.Context(), form, params)

	require.NoError(t, err)
	assert.Equal(t, string(form.Name.Value), updated.Name)
	assert.Equal(t, form.PublicName.Value, updated.PublicName.Value)
	assert.Equal(t, siteapi.SitePublicationDecisionPublish, updated.PublicationDecision)
	require.Equal(t, automationVersionNumbers{Live: 1, Draft: 2}, automationVersionNumbersOf(updated))
	draft, live := updated.Draft.Value, updated.Live.Value
	assert.Equal(t, "trial_started", draft.Trigger.OneOf.EventTrigger.Selection.OneOf.CustomerEventSelection.Action)
	require.Equal(t, []siteapi.AutomationStepSumType{siteapi.WaitStepAutomationStepSum}, stepTypes(draft.Steps.Steps))
	assert.Equal(t, int32(60), draft.Steps.Steps[0].OneOf.WaitStep.Seconds)
	assert.Equal(t, "tag_demo", live.Trigger.OneOf.EventTrigger.Selection.OneOf.CustomerEventSelection.Action)
	assert.Equal(t, []siteapi.AutomationStepSumType{siteapi.ApplyTagStepAutomationStepSum, siteapi.RemoveTagStepAutomationStepSum}, stepTypes(live.Steps.Steps))
}

// Publish makes the draft the live version.
func TestSiteAutomationsPublishMakesTheDraftLive(t *testing.T) {
	env := testhelper.Setup(t)
	dora := env.SiteActor(t, fixtures.DrafteryOwnerDoraEmail)
	params := siteapi.SiteAutomationsPublishParams{WorkspaceID: eid(fixtures.DrafteryID), AutomationID: eid(fixtures.AutomationDrafteryEditedID)}
	form := &siteapi.RevisionInput{Revision: 1}

	published, err := dora.SiteAutomationsPublish(t.Context(), form, params)

	require.NoError(t, err)
	assert.Equal(t, automationVersionNumbers{Live: 2}, automationVersionNumbersOf(published))
	assert.Equal(t, siteapi.SitePublicationDecisionNothingToPublish, published.PublicationDecision)
	live := published.Live.Value
	assert.Equal(t, "order_paid_again", live.Trigger.OneOf.EventTrigger.Selection.OneOf.CustomerEventSelection.Action)
	assert.Equal(t, []siteapi.AutomationStepSumType{siteapi.WaitStepAutomationStepSum}, stepTypes(live.Steps.Steps))
}

// Publish without a draft resumes the live version as it was.
func TestSiteAutomationsPublishResumesThePausedVersion(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteAutomationsPublishParams{WorkspaceID: eid(fixtures.AcmeID), AutomationID: eid(fixtures.AutomationRepeatPurchaseID)}
	form := &siteapi.RevisionInput{Revision: 1}

	resumed, err := john.SiteAutomationsPublish(t.Context(), form, params)

	require.NoError(t, err)
	assert.Equal(t, siteapi.AutomationActivityStateActive, resumed.ActivityState)
	assert.Equal(t, automationVersionNumbers{Live: 1}, automationVersionNumbersOf(resumed))
	assert.Equal(t, "repeat_purchase_made", resumed.Live.Value.Trigger.OneOf.EventTrigger.Selection.OneOf.CustomerEventSelection.Action)
}

// Publish names the revision that was reviewed: one changed since is refused, and the live version
// stays. The fixture's draft is at revision 1, so 2 is any other than the one stored.
func TestSiteAutomationsPublishRefusesAnotherRevision(t *testing.T) {
	env := testhelper.Setup(t)
	dora := env.SiteActor(t, fixtures.DrafteryOwnerDoraEmail)
	params := siteapi.SiteAutomationsPublishParams{WorkspaceID: eid(fixtures.DrafteryID), AutomationID: eid(fixtures.AutomationDrafteryEditedID)}
	form := &siteapi.RevisionInput{Revision: 2}

	_, err := dora.SiteAutomationsPublish(t.Context(), form, params)

	testhelper.SiteRefusal(t, err, http.StatusConflict)
	live := env.Unscoped.AutomationVersion.GetX(t.Context(), fixtures.AutomationDrafteryEditedLiveVersionID)
	draft := env.Unscoped.AutomationVersion.GetX(t.Context(), fixtures.AutomationDrafteryEditedDraftVersionID)
	assert.Equal(t, definitionstate.PublicationStateLive, live.PublicationState)
	assert.Equal(t, definitionstate.PublicationStateDraft, draft.PublicationState)
}

// Revert drops the draft and leaves the live version.
func TestSiteAutomationsRevert(t *testing.T) {
	env := testhelper.Setup(t)
	dora := env.SiteActor(t, fixtures.DrafteryOwnerDoraEmail)
	params := siteapi.SiteAutomationsRevertParams{WorkspaceID: eid(fixtures.DrafteryID), AutomationID: eid(fixtures.AutomationDrafteryEditedID)}

	reverted, err := dora.SiteAutomationsRevert(t.Context(), params)

	require.NoError(t, err)
	assert.Equal(t, automationVersionNumbers{Live: 1}, automationVersionNumbersOf(reverted))
	assert.Equal(t, "order_paid", reverted.Live.Value.Trigger.OneOf.EventTrigger.Selection.OneOf.CustomerEventSelection.Action)
}

func TestSiteAutomationsRevertRefusesALiveVersionWithNoDraft(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteAutomationsRevertParams{WorkspaceID: eid(fixtures.AcmeID), AutomationID: eid(fixtures.AutomationHoldDemoID)}

	_, err := john.SiteAutomationsRevert(t.Context(), params)

	refused := testhelper.SiteRefusal(t, err, http.StatusConflict)
	assert.Equal(t, "no unpublished changes to revert", testhelper.SiteMessage(refused))
}
