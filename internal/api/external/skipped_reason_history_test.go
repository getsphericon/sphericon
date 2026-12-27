package external_test

import (
	"testing"
	"uuid"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// A row an earlier release skipped keeps a reason the closed list no longer has, since nothing
// carries it over (ADR 0200): every read of it answers, without a reason. Fixture: Historic.
func TestExternalReadsOfARowWithAnUnlistedSkippedReasonAnswerWithoutAReason(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	c := env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.HistoricID,
		apitokens.ScopeAutomationsRead, apitokens.ScopeContactsExport, apitokens.ScopeContactsRead, apitokens.ScopeEnrollmentsRead, apitokens.ScopeMessagesRead))

	messages, err := c.MessagesList(ctx, externalapi.MessagesListParams{})
	require.NoError(t, err)
	message, found := lo.Find(messages.Items, func(m externalapi.MessageResource) bool {
		return m.ID == entityIDString(fixtures.OutboundMessageHistoricSkippedID)
	})
	require.True(t, found)
	assert.Equal(t, externalapi.MessageDeliveryStateSkipped, message.DeliveryState)
	assert.True(t, message.SkippedReason.Null)

	res, err := c.ContactDataExportsCreate(ctx, externalapi.ContactDataExportsCreateParams{ContactID: entityIDString(fixtures.ContactHistoricSkippedID)})
	require.NoError(t, err)
	doc, _, _ := readExport(t, res)
	exported, found := lo.Find(doc.OutboundMessages, func(m externalapi.ContactExportOutboundMessage) bool {
		return m.ID == entityIDString(fixtures.OutboundMessageHistoricSkippedID)
	})
	require.True(t, found)
	assert.True(t, exported.SkippedReason.Null)

	stepID := externalapi.StepID(uuid.MustParse(historicEmailStepID))
	enrollment, err := c.EnrollmentsGet(ctx, externalapi.EnrollmentsGetParams{EnrollmentID: entityIDString(fixtures.AutomationRunHistoricSkippedID)})
	require.NoError(t, err)
	reached, found := lo.Find(enrollment.Timeline, func(s externalapi.EnrollmentTimelineStep) bool { return s.StepID == stepID })
	require.True(t, found)
	assert.False(t, reached.SkipReason.Set)

	// The report still counts the send as Skipped, under none of the reasons.
	report := automationReport(t, c, externalapi.AutomationsReportParams{AutomationID: entityIDString(fixtures.AutomationHistoricWelcomeID)})
	figures, found := lo.Find(report.Steps, func(s externalapi.AutomationStepFigures) bool { return s.StepID == stepID })
	require.True(t, found)
	assert.EqualValues(t, 1, figures.Skipped)
	assert.Equal(t, skippedBy(nil), figures.SkippedByReason)
}

// historicEmailStepID is the id of the email Step of AutomationHistoricWelcome's version (fixtures/automation_versions.yml).
const historicEmailStepID = "94790000-0000-4000-8000-000000000002"
