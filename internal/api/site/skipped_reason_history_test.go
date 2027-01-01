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

// historicEmailStepID is the id of the email Step of AutomationHistoricWelcome's version (fixtures/automation_versions.yml).
const historicEmailStepID = "94790000-0000-4000-8000-000000000002"

func TestSiteMessagesListReadsAnUnlistedSkippedReasonAsNone(t *testing.T) {
	env := testhelper.Setup(t)
	owner := env.SiteActor(t, fixtures.HistoricOwnerEmail)
	params := siteapi.SiteMessagesListParams{WorkspaceID: eid(fixtures.HistoricID)}

	messages, err := owner.SiteMessagesList(t.Context(), params)

	require.NoError(t, err)
	message, ok := lo.Find(messages.Items, func(m siteapi.SiteMessageResource) bool {
		return m.ID == eid(fixtures.OutboundMessageHistoricSkippedID)
	})
	require.True(t, ok)
	assert.True(t, message.SkippedReason.Null)
}

func TestSiteDataExportReadsAnUnlistedSkippedReasonAsNone(t *testing.T) {
	env := testhelper.Setup(t)
	owner := env.SiteActor(t, fixtures.HistoricOwnerEmail)
	params := siteapi.SiteContactDataExportsCreateParams{WorkspaceID: eid(fixtures.HistoricID), ContactID: eid(fixtures.ContactHistoricSkippedID)}

	export, err := owner.SiteContactDataExportsCreate(t.Context(), params)

	require.NoError(t, err)
	document := readSiteExport(t, export)
	message, ok := lo.Find(document.OutboundMessages, func(m siteapi.ContactExportOutboundMessage) bool {
		return testhelper.Key(m.ID) == fixtures.OutboundMessageHistoricSkippedID
	})
	require.True(t, ok)
	assert.True(t, message.SkippedReason.Null)
}

func TestSiteEnrollmentReadsAnUnlistedSkippedReasonAsNone(t *testing.T) {
	env := testhelper.Setup(t)
	owner := env.SiteActor(t, fixtures.HistoricOwnerEmail)
	params := siteapi.SiteEnrollmentsGetParams{WorkspaceID: eid(fixtures.HistoricID), EnrollmentID: eid(fixtures.AutomationRunHistoricSkippedID)}

	enrollment, err := owner.SiteEnrollmentsGet(t.Context(), params)

	require.NoError(t, err)
	stepID := siteapi.StepID(uuid.MustParse(historicEmailStepID))
	step, ok := lo.Find(enrollment.Timeline, func(s siteapi.EnrollmentTimelineStep) bool { return s.StepID == stepID })
	require.True(t, ok)
	assert.False(t, step.SkipReason.Set)
}

func TestSiteAutomationReportCountsAnUnlistedSkippedReason(t *testing.T) {
	env := testhelper.Setup(t)
	owner := env.SiteActor(t, fixtures.HistoricOwnerEmail)
	params := siteapi.SiteAutomationReportsGetParams{WorkspaceID: eid(fixtures.HistoricID), AutomationID: eid(fixtures.AutomationHistoricWelcomeID)}

	report, err := owner.SiteAutomationReportsGet(t.Context(), params)

	require.NoError(t, err)
	stepID := siteapi.StepID(uuid.MustParse(historicEmailStepID))
	figures, ok := lo.Find(report.Steps, func(s siteapi.AutomationStepFigures) bool { return s.StepID == stepID })
	require.True(t, ok)
	assert.Equal(t, int32(1), figures.Skipped)
}

// The server validates an Event's typed variant against the contract's closed list.
func TestSiteEventsListReadsAnUnlistedSkippedReason(t *testing.T) {
	env := testhelper.Setup(t)
	owner := env.SiteActor(t, fixtures.HistoricOwnerEmail)
	params := siteapi.SiteEventsListParams{WorkspaceID: eid(fixtures.HistoricID)}

	events, err := owner.SiteEventsList(t.Context(), params)

	require.NoError(t, err)
	event, ok := lo.Find(events.Items, func(e siteapi.SiteEventResource) bool { return e.ID == eid(fixtures.EventHistoricSkippedID) })
	require.True(t, ok)
	assert.True(t, event.System.Set)
}
