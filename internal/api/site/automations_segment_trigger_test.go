package site_test

import (
	"fmt"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// segmentTriggerOf is the Segment entry Trigger of a version of an Automation.
func segmentTriggerOf(t *testing.T, v *siteapi.NilAutomationVersion) siteapi.SegmentTrigger {
	t.Helper()
	require.False(t, v.Null)
	require.Equal(t, siteapi.SegmentTriggerAutomationTriggerSum, v.Value.Trigger.OneOf.Type)
	return v.Value.Trigger.OneOf.SegmentTrigger
}

// test writes: create and edit the Segment and the draft, publish twice, and archive the Segment.
func TestSiteSegmentTriggerFollowsTheLatestVersionInADraftAndPinsItAtPublish(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ws := testhelper.EID[siteapi.EntityID](fixtures.AcmeID)
	source, err := c.SiteSegmentsCreate(ctx, &siteapi.CreateSegmentInput{
		Name:      "Initial audience",
		Condition: testhelper.ConditionInput[siteapi.SegmentConditionInput](t, `{"kind":"group","combinator":"and","entries":[]}`),
	}, siteapi.SiteSegmentsCreateParams{WorkspaceID: ws})
	require.NoError(t, err)
	selected := testhelper.ConditionInput[siteapi.AutomationTriggerInput](t,
		fmt.Sprintf(`{"kind":"segment","segmentId":%q}`, source.ID))
	created, err := c.SiteAutomationsCreate(ctx, &siteapi.CreateAutomationInput{
		Name: "Buyer follow-up", Trigger: selected,
	}, siteapi.SiteAutomationsCreateParams{WorkspaceID: ws})
	require.NoError(t, err)
	draft := segmentTriggerOf(t, &created.Draft)
	assert.Equal(t, source.ID, draft.Segment.ID)
	assert.Equal(t, "Initial audience", string(draft.Segment.Name))
	assert.True(t, draft.SegmentVersion.Null, "a draft follows the latest version")
	draftJSON := testhelper.JSONOf(t, &created.Draft.Value.Trigger)
	assert.NotContains(t, draftJSON, "condition")

	published, err := c.SiteAutomationsPublish(ctx, &siteapi.RevisionInput{Revision: created.Revision},
		siteapi.SiteAutomationsPublishParams{WorkspaceID: ws, AutomationID: created.ID})
	require.NoError(t, err)
	live := segmentTriggerOf(t, &published.Live)
	assert.Equal(t, siteapi.NewNilVersionNumber(1), live.SegmentVersion)

	// A rename and an edit of the Condition make version 2; the live Trigger names the Segment's
	// current name and stays on version 1.
	_, err = c.SiteSegmentsUpdate(ctx, &siteapi.SiteUpdateSegmentInput{
		Name: siteapi.NewOptName("Updated audience"),
		Condition: siteapi.NewOptSegmentConditionInput(testhelper.ConditionInput[siteapi.SegmentConditionInput](t,
			`{"kind":"group","combinator":"and","entries":[{"kind":"tag","name":"vip","operator":"has"}]}`)),
	}, siteapi.SiteSegmentsUpdateParams{WorkspaceID: ws, SegmentID: source.ID})
	require.NoError(t, err)
	reloaded, err := c.SiteAutomationsGet(ctx, siteapi.SiteAutomationsGetParams{WorkspaceID: ws, AutomationID: created.ID})
	require.NoError(t, err)
	live = segmentTriggerOf(t, &reloaded.Live)
	assert.Equal(t, "Updated audience", string(live.Segment.Name))
	assert.Equal(t, siteapi.NewNilVersionNumber(1), live.SegmentVersion)

	// Saving a draft follows the latest version; publishing it adopts that version.
	edited, err := c.SiteAutomationsUpdate(ctx, &siteapi.SiteUpdateAutomationInput{
		Revision: asRead(reloaded.Revision), Trigger: siteapi.NewOptAutomationTriggerInput(selected),
	}, siteapi.SiteAutomationsUpdateParams{WorkspaceID: ws, AutomationID: created.ID})
	require.NoError(t, err)
	followed := segmentTriggerOf(t, &edited.Draft)
	assert.True(t, followed.SegmentVersion.Null)
	stayed := segmentTriggerOf(t, &edited.Live)
	assert.Equal(t, siteapi.NewNilVersionNumber(1), stayed.SegmentVersion)
	adopted, err := c.SiteAutomationsPublish(ctx, &siteapi.RevisionInput{Revision: edited.Revision},
		siteapi.SiteAutomationsPublishParams{WorkspaceID: ws, AutomationID: created.ID})
	require.NoError(t, err)
	pinned := segmentTriggerOf(t, &adopted.Live)
	assert.Equal(t, siteapi.NewNilVersionNumber(2), pinned.SegmentVersion)

	// An archived Segment cannot be chosen anew, and the Trigger that pinned it keeps naming it.
	_, err = c.SiteSegmentsArchive(ctx, siteapi.SiteSegmentsArchiveParams{WorkspaceID: ws, SegmentID: source.ID})
	require.NoError(t, err)
	_, err = c.SiteAutomationsCreate(ctx, &siteapi.CreateAutomationInput{
		Name: "Cannot select archived audience", Trigger: selected,
	}, siteapi.SiteAutomationsCreateParams{WorkspaceID: ws})
	refused := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	assert.Equal(t, []string{"the Segment is unavailable in this Workspace"}, testhelper.FieldDetails(refused.Errors)["/trigger/segmentId"])
	kept, err := c.SiteAutomationsGet(ctx, siteapi.SiteAutomationsGetParams{WorkspaceID: ws, AutomationID: created.ID})
	require.NoError(t, err)
	live = segmentTriggerOf(t, &kept.Live)
	assert.False(t, live.Segment.ArchivedAt.Null)
	assert.Equal(t, siteapi.NewNilVersionNumber(2), live.SegmentVersion)
	membershipEvents := env.StoredEvents(t, "segment.entered", "segment.exited")
	assert.Empty(t, membershipEvents)
}

// test writes: make a Condition Segment entry cannot observe, which the draft follows and refuses.
func TestSiteSegmentTriggerRefusesAFollowedVersionItCannotObserve(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ws := testhelper.EID[siteapi.EntityID](fixtures.AcmeID)
	source, err := c.SiteSegmentsCreate(ctx, &siteapi.CreateSegmentInput{
		Name:      "Initial audience",
		Condition: testhelper.ConditionInput[siteapi.SegmentConditionInput](t, `{"kind":"group","combinator":"and","entries":[]}`),
	}, siteapi.SiteSegmentsCreateParams{WorkspaceID: ws})
	require.NoError(t, err)
	selected := testhelper.ConditionInput[siteapi.AutomationTriggerInput](t,
		fmt.Sprintf(`{"kind":"segment","segmentId":%q}`, source.ID))
	created, err := c.SiteAutomationsCreate(ctx, &siteapi.CreateAutomationInput{
		Name: "Buyer follow-up", Trigger: selected,
	}, siteapi.SiteAutomationsCreateParams{WorkspaceID: ws})
	require.NoError(t, err)
	_, err = c.SiteSegmentsUpdate(ctx, &siteapi.SiteUpdateSegmentInput{
		Condition: siteapi.NewOptSegmentConditionInput(testhelper.ConditionInput[siteapi.SegmentConditionInput](t,
			`{"kind":"group","combinator":"and","entries":[{"kind":"attribute","attribute":"email","test":{"kind":"text","operator":"eq","value":"no-contact@example.com"}}]}`)),
	}, siteapi.SiteSegmentsUpdateParams{WorkspaceID: ws, SegmentID: source.ID})
	require.NoError(t, err)

	_, err = c.SiteAutomationsUpdate(ctx, &siteapi.SiteUpdateAutomationInput{
		Revision: asRead(created.Revision), Trigger: siteapi.NewOptAutomationTriggerInput(selected),
	}, siteapi.SiteAutomationsUpdateParams{WorkspaceID: ws, AutomationID: created.ID})
	refused := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	assert.Equal(t, []string{`the "attribute" condition is unavailable for Segment entry`},
		testhelper.FieldDetails(refused.Errors)["/trigger/condition/entries/0"])
	_, err = c.SiteAutomationsPublish(ctx, &siteapi.RevisionInput{Revision: created.Revision},
		siteapi.SiteAutomationsPublishParams{WorkspaceID: ws, AutomationID: created.ID})
	refused = testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	assert.Contains(t, testhelper.FieldDetails(refused.Errors), "/trigger/condition/entries/0")
	membershipEvents := env.StoredEvents(t, "segment.entered", "segment.exited")
	assert.Empty(t, membershipEvents)
}

func TestSiteSegmentTriggerRejectsNestedEventThatOnlyPermitsCount(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ws := testhelper.EID[siteapi.EntityID](fixtures.AcmeID)
	source := testhelper.EID[siteapi.EntityID](fixtures.SegmentMessageSentAudienceID)
	_, err := c.SiteAutomationsCreate(ctx, &siteapi.CreateAutomationInput{
		Name: "Cannot start from sends",
		Trigger: testhelper.ConditionInput[siteapi.AutomationTriggerInput](t,
			fmt.Sprintf(`{"kind":"segment","segmentId":%q}`, source)),
	}, siteapi.SiteAutomationsCreateParams{WorkspaceID: ws})

	refused := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	assert.Contains(t, testhelper.FieldDetails(refused.Errors), "/trigger/condition/entries/0/entries/0/selection")
}

// test writes: create a Segment and a draft that chooses it, archive the Segment, and publish.
func TestSiteAutomationPublishRefusesAnArchivedSegmentItWouldPinAnew(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ws := testhelper.EID[siteapi.EntityID](fixtures.AcmeID)
	source, err := c.SiteSegmentsCreate(ctx, &siteapi.CreateSegmentInput{
		Name:      "Initial audience",
		Condition: testhelper.ConditionInput[siteapi.SegmentConditionInput](t, `{"kind":"group","combinator":"and","entries":[]}`),
	}, siteapi.SiteSegmentsCreateParams{WorkspaceID: ws})
	require.NoError(t, err)
	selected := testhelper.ConditionInput[siteapi.AutomationTriggerInput](t,
		fmt.Sprintf(`{"kind":"segment","segmentId":%q}`, source.ID))
	created, err := c.SiteAutomationsCreate(ctx, &siteapi.CreateAutomationInput{
		Name: "Buyer follow-up", Trigger: selected,
	}, siteapi.SiteAutomationsCreateParams{WorkspaceID: ws})
	require.NoError(t, err)
	_, err = c.SiteSegmentsArchive(ctx, siteapi.SiteSegmentsArchiveParams{WorkspaceID: ws, SegmentID: source.ID})
	require.NoError(t, err)

	_, err = c.SiteAutomationsPublish(ctx, &siteapi.RevisionInput{Revision: created.Revision},
		siteapi.SiteAutomationsPublishParams{WorkspaceID: ws, AutomationID: created.ID})
	refused := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	assert.Equal(t, []string{"the Segment is archived"}, testhelper.FieldDetails(refused.Errors)["/trigger/segmentId"])
}

// test writes: publish a draft, archive its Segment, and publish the draft again.
func TestSiteAutomationPublishKeepsTheSegmentVersionTheLiveVersionPins(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ws := testhelper.EID[siteapi.EntityID](fixtures.AcmeID)
	source, err := c.SiteSegmentsCreate(ctx, &siteapi.CreateSegmentInput{
		Name:      "Initial audience",
		Condition: testhelper.ConditionInput[siteapi.SegmentConditionInput](t, `{"kind":"group","combinator":"and","entries":[]}`),
	}, siteapi.SiteSegmentsCreateParams{WorkspaceID: ws})
	require.NoError(t, err)
	selected := testhelper.ConditionInput[siteapi.AutomationTriggerInput](t,
		fmt.Sprintf(`{"kind":"segment","segmentId":%q}`, source.ID))
	created, err := c.SiteAutomationsCreate(ctx, &siteapi.CreateAutomationInput{
		Name: "Buyer follow-up", Trigger: selected,
	}, siteapi.SiteAutomationsCreateParams{WorkspaceID: ws})
	require.NoError(t, err)
	published, err := c.SiteAutomationsPublish(ctx, &siteapi.RevisionInput{Revision: created.Revision},
		siteapi.SiteAutomationsPublishParams{WorkspaceID: ws, AutomationID: created.ID})
	require.NoError(t, err)
	_, err = c.SiteSegmentsArchive(ctx, siteapi.SiteSegmentsArchiveParams{WorkspaceID: ws, SegmentID: source.ID})
	require.NoError(t, err)

	edited, err := c.SiteAutomationsUpdate(ctx, &siteapi.SiteUpdateAutomationInput{
		Revision: asRead(published.Revision), Name: siteapi.NewOptName("Buyer follow-up, renamed"),
	}, siteapi.SiteAutomationsUpdateParams{WorkspaceID: ws, AutomationID: created.ID})
	require.NoError(t, err)
	republished, err := c.SiteAutomationsPublish(ctx, &siteapi.RevisionInput{Revision: edited.Revision},
		siteapi.SiteAutomationsPublishParams{WorkspaceID: ws, AutomationID: created.ID})
	require.NoError(t, err)
	live := segmentTriggerOf(t, &republished.Live)
	assert.Equal(t, siteapi.NewNilVersionNumber(1), live.SegmentVersion)
	assert.False(t, live.Segment.ArchivedAt.Null)
}
