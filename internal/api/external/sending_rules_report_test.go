package external_test

import (
	"testing"
	"time"
	"uuid"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// skippedBy is every Skipped reason of the contract at zero but the ones counted.
func skippedBy(counted map[externalapi.SkippedReason]int32) []externalapi.SkippedReasonCount {
	return lo.Map(externalapi.SkippedReason("").AllValues(), func(r externalapi.SkippedReason, _ int) externalapi.SkippedReasonCount {
		return externalapi.SkippedReasonCount{Reason: r, Count: counted[r]}
	})
}

// waitingFor is every Deferral cause of the contract at zero but the ones counted.
func waitingFor(counted map[externalapi.DeferralCause]int32) []externalapi.DeferralCauseCount {
	return lo.Map(externalapi.DeferralCause("").AllValues(), func(c externalapi.DeferralCause, _ int) externalapi.DeferralCauseCount {
		return externalapi.DeferralCauseCount{Cause: c, Count: counted[c]}
	})
}

// A sending Broadcast's report counts its Recipients Skipped by reason and its pending ones waiting
// now by cause (ADR 0178): Alice is suppressed in the Capped Workspace, so Send-eligibility skipped
// her; Carol found the Send cap spent and waits for it (fixtures). Every other reason and cause reads zero.
// The report says when sending goes on (ADR 0406): when the message that spent the cap comes back.
func TestExternalBroadcastReportCountsTheSkippedByReasonAndTheWaitingByCause(t *testing.T) {
	env := testhelper.SetupAtFixturesNow(t)
	ctx := t.Context()

	reader := env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.CeilingID, apitokens.ScopeBroadcastsRead))
	report, err := reader.EmailBroadcastsReport(ctx, externalapi.EmailBroadcastsReportParams{BroadcastID: entityIDString(fixtures.BroadcastCeilingACID)})
	require.NoError(t, err)

	assert.Equal(t, skippedBy(map[externalapi.SkippedReason]int32{externalapi.SkippedReasonSuppressed: 1}), report.SkippedByReason)
	assert.Equal(t, waitingFor(map[externalapi.DeferralCause]int32{externalapi.DeferralCauseSendCap: 1}), report.WaitingByCause)
	resumesAt, ok := report.ResumesAt.Get()
	require.True(t, ok)
	assert.WithinDuration(t, env.FixturesNow().Truncate(time.Hour).Add(25*time.Hour), time.Time(resumesAt), time.Second)
}

// An Automation's send Step counts its messages Skipped by reason and the active Enrollments whose
// send waits there now by cause (ADR 0178): the Hold demo's Contact waits on the Provider limit a
// receipt spent, Ethan, suppressed, is Skipped by Send-eligibility.
func TestExternalAutomationReportCountsEachStepsSkippedByReasonAndItsWaitingByCause(t *testing.T) {
	env := testhelper.Setup(t)

	report := automationReport(t, env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.HoldingID, apitokens.ScopeAutomationsRead)), externalapi.AutomationsReportParams{AutomationID: entityIDString(fixtures.AutomationHoldingID)})
	noOpens := externalapi.OpenCount{Confidence: externalapi.FigureConfidenceLow}

	assert.Equal(t, []externalapi.AutomationStepFigures{{
		StepID: externalapi.StepID(uuid.MustParse(holdingEmailStepID)), Skipped: 1,
		Figures: externalapi.AutomationChannelFigures{OneOf: externalapi.NewAutomationEmailFiguresAutomationChannelFiguresSum(externalapi.AutomationEmailFigures{
			Channel: externalapi.AutomationEmailFiguresChannelEmail, Opens: noOpens, MachineOpens: noOpens,
		})},
		SkippedByReason: skippedBy(map[externalapi.SkippedReason]int32{externalapi.SkippedReasonSuppressed: 1}),
		WaitingByCause:  waitingFor(map[externalapi.DeferralCause]int32{externalapi.DeferralCauseProviderLimit: 1}),
		// Holding's Results list is empty.
		WorkspaceResults: []externalapi.WorkspaceResultNamedFigure{},
		// Nothing went out, and Holding has no Reporting currency: no Revenue per recipient.
		RevenuePerRecipient: externalapi.RevenuePerRecipient{
			ReportingCurrency: externalapi.NilCurrencyCode{Null: true}, Amount: "0", Value: externalapi.NilFloat64{Null: true}, CreditClosesAt: externalapi.NilTimestamp{Null: true},
		},
	}}, report.Steps)
}

// holdingEmailStepID is the id of the email Step of AutomationHolding's version (fixtures/automation_versions.yml).
const holdingEmailStepID = "1c7f087b-436d-5b5a-b11e-da4433bba846"

// Two machine opens of Engaged's Automation are rows (fixtures/events.yml).
func TestExternalAutomationReportCountsMachineOpens(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.EngagedID, apitokens.ScopeAutomationsRead))
	params := externalapi.AutomationsReportParams{AutomationID: testhelper.EID[externalapi.EntityID](fixtures.AutomationEngagedSeparateID)}

	report, err := c.AutomationsReport(t.Context(), params)

	require.NoError(t, err)
	require.NotEmpty(t, report.Channels)
	assert.Equal(t, int32(2), report.Channels[0].OneOf.AutomationEmailFigures.MachineOpens.Value)
}
