package site_test

import (
	"fmt"
	"net/http"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// test writes: create and edit the source and draft under review, and archive the source to exercise retained copies.
func TestSiteSegmentTriggerPreservesReviewedSourceUntilRefresh(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ws := testhelper.EID[siteapi.EntityId](fixtures.AcmeID)
	source, err := c.SiteSegmentsCreate(ctx, &siteapi.CreateSegmentInput{
		Name:      "Initial audience",
		Condition: testhelper.ConditionInput[siteapi.SegmentConditionInput](t, `{"kind":"group","combinator":"and","entries":[]}`),
	}, siteapi.SiteSegmentsCreateParams{WorkspaceId: ws})
	require.NoError(t, err)
	existing := testhelper.ConditionInput[siteapi.AutomationTriggerInput](t,
		fmt.Sprintf(`{"kind":"segment","segmentId":%q}`, source.ID))
	created, err := c.SiteAutomationsCreate(ctx, &siteapi.CreateAutomationInput{
		Name: "Buyer follow-up", Trigger: existing,
	}, siteapi.SiteAutomationsCreateParams{WorkspaceId: ws})
	require.NoError(t, err)
	initialCopy := testhelper.JSONOf(t, &created.Draft.Value.Trigger)
	assert.Contains(t, initialCopy, "Initial audience")

	membership := siteapi.SiteSegmentContactsListParams{
		WorkspaceId: ws, SegmentId: source.ID, Search: siteapi.NewOptString(fixtures.ContactAliceEmail),
	}
	before, err := c.SiteSegmentContactsList(ctx, membership)
	require.NoError(t, err)
	alice := testhelper.EID[siteapi.EntityId](fixtures.ContactAliceID)
	_, matched := lo.Find(before.Items, func(c siteapi.SiteContactResource) bool { return c.ID == alice })
	assert.True(t, matched)

	_, err = c.SiteSegmentsUpdate(ctx, &siteapi.SiteUpdateSegmentInput{
		Name: siteapi.NewOptName("Updated audience"),
		Condition: siteapi.NewOptSegmentConditionInput(testhelper.ConditionInput[siteapi.SegmentConditionInput](t,
			`{"kind":"group","combinator":"and","entries":[{"kind":"attribute","attribute":"email","test":{"kind":"text","operator":"eq","value":"no-contact@example.com"}}]}`)),
	}, siteapi.SiteSegmentsUpdateParams{WorkspaceId: ws, ID: source.ID})
	require.NoError(t, err)

	current, err := c.SiteSegmentsGet(ctx, siteapi.SiteSegmentsGetParams{WorkspaceId: ws, ID: source.ID})
	require.NoError(t, err)
	initialCondition := testhelper.JSONOf(t, &source.Condition)
	currentCondition := testhelper.JSONOf(t, &current.Condition)
	assert.NotEqual(t, initialCondition, currentCondition)
	after, err := c.SiteSegmentContactsList(ctx, membership)
	require.NoError(t, err)
	_, matched = lo.Find(after.Items, func(c siteapi.SiteContactResource) bool { return c.ID == alice })
	assert.False(t, matched)

	params := siteapi.SiteAutomationsUpdateParams{WorkspaceId: ws, ID: created.ID}
	kept, err := c.SiteAutomationsUpdate(ctx, &siteapi.SiteUpdateAutomationInput{
		Revision: asRead(created.Revision), Trigger: siteapi.NewOptAutomationTriggerInput(existing),
	}, params)
	require.NoError(t, err)
	keptCopy := testhelper.JSONOf(t, &kept.Draft.Value.Trigger)
	assert.JSONEq(t, initialCopy, keptCopy)

	refresh := testhelper.ConditionInput[siteapi.AutomationTriggerInput](t,
		fmt.Sprintf(`{"kind":"segment","segmentId":%q,"refresh":true}`, source.ID))
	refreshed, err := c.SiteAutomationsUpdate(ctx, &siteapi.SiteUpdateAutomationInput{
		Revision: asRead(kept.Revision), Trigger: siteapi.NewOptAutomationTriggerInput(refresh),
	}, params)
	require.NoError(t, err)
	refreshedCopy := testhelper.JSONOf(t, &refreshed.Draft.Value.Trigger)
	assert.Contains(t, refreshedCopy, "Updated audience")
	reloaded, err := c.SiteAutomationsGet(ctx, siteapi.SiteAutomationsGetParams{WorkspaceId: ws, ID: created.ID})
	require.NoError(t, err)
	reloadedCopy := testhelper.JSONOf(t, &reloaded.Draft.Value.Trigger)
	assert.JSONEq(t, refreshedCopy, reloadedCopy)

	_, err = c.SiteSegmentsArchive(ctx, siteapi.SiteSegmentsArchiveParams{WorkspaceId: ws, ID: source.ID})
	require.NoError(t, err)
	_, err = c.SiteAutomationsUpdate(ctx, &siteapi.SiteUpdateAutomationInput{
		Revision: asRead(refreshed.Revision), Trigger: siteapi.NewOptAutomationTriggerInput(existing),
	}, params)
	require.NoError(t, err)
	_, err = c.SiteAutomationsCreate(ctx, &siteapi.CreateAutomationInput{
		Name: "Cannot select archived audience", Trigger: existing,
	}, siteapi.SiteAutomationsCreateParams{WorkspaceId: ws})
	refused := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	assert.Equal(t, []string{"the Segment is unavailable in this Workspace"}, testhelper.FieldDetails(refused.Errors)["/trigger/segmentId"])
	_, err = c.SiteAutomationsPublish(ctx, &siteapi.RevisionInput{Revision: refreshed.Revision},
		siteapi.SiteAutomationsPublishParams{WorkspaceId: ws, ID: created.ID})
	refused = testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	assert.Equal(t, []string{`the "attribute" condition is unavailable for Segment entry observation`},
		testhelper.FieldDetails(refused.Errors)["/trigger/condition/entries/0"])
	enrollments, err := c.SiteEnrollmentsList(ctx, siteapi.SiteEnrollmentsListParams{WorkspaceId: ws, AutomationId: created.ID})
	require.NoError(t, err)
	assert.Empty(t, enrollments.Items)
	membershipEvents := env.StoredEvents(t, "segment.entered", "segment.exited")
	assert.Empty(t, membershipEvents)
}

// test writes: create a Segment that legitimately counts an Event the Trigger must refuse.
func TestSiteSegmentTriggerRejectsNestedEventThatOnlyPermitsCount(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ws := testhelper.EID[siteapi.EntityId](fixtures.AcmeID)
	const condition = `{"kind":"group","combinator":"and","entries":[{"kind":"group","combinator":"or","entries":[{"kind":"event","selection":{"kind":"system","action":"message.sent","channels":["email"]},"operator":"atLeast","times":1}]}]}`
	source, err := c.SiteSegmentsCreate(ctx, &siteapi.CreateSegmentInput{
		Name:      "Delivery audience",
		Condition: testhelper.ConditionInput[siteapi.SegmentConditionInput](t, condition),
	}, siteapi.SiteSegmentsCreateParams{WorkspaceId: ws})
	require.NoError(t, err)

	_, err = c.SiteAutomationsCreate(ctx, &siteapi.CreateAutomationInput{
		Name: "Cannot start from sends",
		Trigger: testhelper.ConditionInput[siteapi.AutomationTriggerInput](t,
			fmt.Sprintf(`{"kind":"segment","segmentId":%q}`, source.ID)),
	}, siteapi.SiteAutomationsCreateParams{WorkspaceId: ws})

	refused := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	assert.Contains(t, testhelper.FieldDetails(refused.Errors), "/trigger/condition/entries/0/entries/0/selection")
}
