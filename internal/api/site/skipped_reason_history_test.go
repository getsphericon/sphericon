package site_test

import (
	"testing"
	"uuid"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// The frontend reads a row whose Skipped reason the closed list no longer has without a reason, as
// /api does (TestExternalReadsOfARowWithAnUnlistedSkippedReasonAnswerWithoutAReason).
func TestSiteReadsOfARowWithAnUnlistedSkippedReasonAnswerWithoutAReason(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	c := env.SiteActor(t, fixtures.HistoricOwnerEmail)
	ws := testhelper.EID[siteapi.EntityID](fixtures.HistoricID)

	messages, err := c.SiteMessagesList(ctx, siteapi.SiteMessagesListParams{WorkspaceID: ws})
	require.NoError(t, err)
	message, found := lo.Find(messages.Items, func(m siteapi.SiteMessageResource) bool {
		return testhelper.Key(m.ID) == fixtures.OutboundMessageHistoricSkippedID
	})
	require.True(t, found)
	assert.True(t, message.SkippedReason.Null)

	res, err := c.SiteContactDataExportsCreate(ctx, siteapi.SiteContactDataExportsCreateParams{
		WorkspaceID: ws, ContactID: testhelper.EID[siteapi.EntityID](fixtures.ContactHistoricSkippedID),
	})
	require.NoError(t, err)
	doc := readSiteExport(t, res)
	exported, found := lo.Find(doc.OutboundMessages, func(m siteapi.ContactExportOutboundMessage) bool {
		return testhelper.Key(m.ID) == fixtures.OutboundMessageHistoricSkippedID
	})
	require.True(t, found)
	assert.True(t, exported.SkippedReason.Null)

	stepID := siteapi.StepID(uuid.MustParse(historicEmailStepID))
	enrollment, err := c.SiteEnrollmentsGet(ctx, siteapi.SiteEnrollmentsGetParams{
		WorkspaceID: ws, EnrollmentID: testhelper.EID[siteapi.EntityID](fixtures.AutomationRunHistoricSkippedID),
	})
	require.NoError(t, err)
	reached, found := lo.Find(enrollment.Timeline, func(s siteapi.EnrollmentTimelineStep) bool { return s.StepID == stepID })
	require.True(t, found)
	assert.False(t, reached.SkipReason.Set)

	report, err := c.SiteAutomationReportsGet(ctx, siteapi.SiteAutomationReportsGetParams{
		WorkspaceID: ws, AutomationID: testhelper.EID[siteapi.EntityID](fixtures.AutomationHistoricWelcomeID),
	})
	require.NoError(t, err)
	figures, found := lo.Find(report.Steps, func(s siteapi.AutomationStepFigures) bool { return s.StepID == stepID })
	require.True(t, found)
	assert.EqualValues(t, 1, figures.Skipped)

	// The server validates an Event's typed variant against the contract's closed list.
	events, err := c.SiteEventsList(ctx, siteapi.SiteEventsListParams{WorkspaceID: ws})
	require.NoError(t, err)
	event, found := lo.Find(events.Items, func(e siteapi.SiteEventResource) bool {
		return testhelper.Key(e.ID) == fixtures.EventHistoricSkippedID
	})
	require.True(t, found)
	assert.True(t, event.System.Set)
}

// historicEmailStepID is the id of the email Step of AutomationHistoricWelcome's version (fixtures/automation_versions.yml).
const historicEmailStepID = "94790000-0000-4000-8000-000000000002"
