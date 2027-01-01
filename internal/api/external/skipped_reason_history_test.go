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

// historicReader is a client of Historic that reads with the scope.
func historicReader(t *testing.T, env *testhelper.TestEnv) *externalapi.Client {
	t.Helper()
	return env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.HistoricID,
		apitokens.ScopeAutomationsRead, apitokens.ScopeContactsExport, apitokens.ScopeContactsRead, apitokens.ScopeEnrollmentsRead, apitokens.ScopeMessagesRead))
}

func TestExternalMessagesOfAnUnlistedSkippedReasonHaveNoReason(t *testing.T) {
	env := testhelper.Setup(t)
	c := historicReader(t, env)

	messages, err := c.MessagesList(t.Context(), externalapi.MessagesListParams{})

	require.NoError(t, err)
	message, found := lo.Find(messages.Items, func(m externalapi.MessageResource) bool {
		return m.ID == entityIDString(fixtures.OutboundMessageHistoricSkippedID)
	})
	require.True(t, found)
	assert.Equal(t, externalapi.MessageDeliveryStateSkipped, message.DeliveryState)
	assert.True(t, message.SkippedReason.Null)
}

func TestExternalADataExportOfAnUnlistedSkippedReasonHasNoReason(t *testing.T) {
	env := testhelper.Setup(t)
	c := historicReader(t, env)

	// test writes: the Data export is the operation under test
	res, err := c.ContactDataExportsCreate(t.Context(), externalapi.ContactDataExportsCreateParams{ContactID: entityIDString(fixtures.ContactHistoricSkippedID)})

	require.NoError(t, err)
	doc, _, _ := readExport(t, res)
	exported, found := lo.Find(doc.OutboundMessages, func(m externalapi.ContactExportOutboundMessage) bool {
		return m.ID == entityIDString(fixtures.OutboundMessageHistoricSkippedID)
	})
	require.True(t, found)
	assert.True(t, exported.SkippedReason.Null)
}

func TestExternalAnEnrollmentOfAnUnlistedSkippedReasonHasNoReason(t *testing.T) {
	env := testhelper.Setup(t)
	c := historicReader(t, env)

	enrollment, err := c.EnrollmentsGet(t.Context(), externalapi.EnrollmentsGetParams{EnrollmentID: entityIDString(fixtures.AutomationRunHistoricSkippedID)})

	require.NoError(t, err)
	stepID := externalapi.StepID(uuid.MustParse(historicEmailStepID))
	reached, found := lo.Find(enrollment.Timeline, func(s externalapi.EnrollmentTimelineStep) bool { return s.StepID == stepID })
	require.True(t, found)
	assert.False(t, reached.SkipReason.Set)
}

// The report still counts the send as Skipped, under none of the reasons.
func TestExternalAReportCountsAnUnlistedSkippedReasonUnderNone(t *testing.T) {
	env := testhelper.Setup(t)
	c := historicReader(t, env)

	report := automationReport(t, c, externalapi.AutomationsReportParams{AutomationID: entityIDString(fixtures.AutomationHistoricWelcomeID)})

	stepID := externalapi.StepID(uuid.MustParse(historicEmailStepID))
	figures, found := lo.Find(report.Steps, func(s externalapi.AutomationStepFigures) bool { return s.StepID == stepID })
	require.True(t, found)
	assert.Equal(t, int32(1), figures.Skipped)
	assert.Equal(t, skippedBy(nil), figures.SkippedByReason)
}

// historicEmailStepID is the id of the email Step of AutomationHistoricWelcome's version (fixtures/automation_versions.yml).
const historicEmailStepID = "94790000-0000-4000-8000-000000000002"
