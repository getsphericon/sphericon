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

// skippedBy is every Skipped reason of the contract at zero but the ones counted.
func skippedBy(counted map[siteapi.SkippedReason]int32) []siteapi.SkippedReasonCount {
	return lo.Map(siteapi.SkippedReason("").AllValues(), func(r siteapi.SkippedReason, _ int) siteapi.SkippedReasonCount {
		return siteapi.SkippedReasonCount{Reason: r, Count: counted[r]}
	})
}

// waitingFor is every Deferral cause of the contract at zero but the ones counted.
func waitingFor(counted map[siteapi.DeferralCause]int32) []siteapi.DeferralCauseCount {
	return lo.Map(siteapi.DeferralCause("").AllValues(), func(c siteapi.DeferralCause, _ int) siteapi.DeferralCauseCount {
		return siteapi.DeferralCauseCount{Cause: c, Count: counted[c]}
	})
}

// A sending Broadcast's figures count its Recipients Skipped by reason and its pending ones waiting
// now by cause (ADR 0178): Alice is suppressed in the Capped Workspace, so Send-eligibility skipped
// her; Carol found the Send cap spent and waits for it (fixtures). Every other reason and cause reads zero.
func TestTheBroadcastFiguresCountTheSkippedByReasonAndTheWaitingByCause(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()

	got, err := env.SiteActor(t, fixtures.CeilingMemberEmail).SiteBroadcastsGet(ctx, siteapi.SiteBroadcastsGetParams{
		WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.CeilingID), BroadcastID: testhelper.EID[siteapi.EntityID](fixtures.BroadcastCeilingACID),
	})
	require.NoError(t, err)

	assert.Equal(t, skippedBy(map[siteapi.SkippedReason]int32{siteapi.SkippedReasonSuppressed: 1}), got.Stats.SkippedByReason)
	assert.Equal(t, waitingFor(map[siteapi.DeferralCause]int32{siteapi.DeferralCauseSendCap: 1}), got.Stats.WaitingByCause)
}

// The sends a Sending window judged by a single zone (ADR 0134): Pennant's offer went to its four
// texters, each judged by one zone. Only SMS has a window, so only SMS's figures count them.
func TestAnSMSBroadcastsFiguresCountTheSendsJudgedByASingleZone(t *testing.T) {
	env := testhelper.Setup(t)

	figures := pennantFigures(t, env, fixtures.PennantID, fixtures.BroadcastPennantOfferID)

	assert.EqualValues(t, 4, figures.SingleZoneCount)
}

// A Broadcast no longer sending has no Recipient waiting: one deferred when it failed waits for
// nothing, and every cause reads zero.
func TestAFinishedBroadcastHasNoneWaiting(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	// Carol of BroadcastCeilingC waits for the Send cap (fixtures).
	c := env.SiteActor(t, fixtures.CeilingOwnerEmail)
	// test writes: the cancellation is the operation under test.
	_, err := c.SiteBroadcastsCancel(ctx, siteapi.SiteBroadcastsCancelParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.CeilingID), BroadcastID: testhelper.EID[siteapi.EntityID](fixtures.BroadcastCeilingCID)})
	require.NoError(t, err)

	got, err := c.SiteBroadcastsGet(ctx, siteapi.SiteBroadcastsGetParams{
		WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.CeilingID), BroadcastID: testhelper.EID[siteapi.EntityID](fixtures.BroadcastCeilingCID),
	})
	require.NoError(t, err)

	assert.Equal(t, waitingFor(nil), got.Stats.WaitingByCause)
}

// An Automation's send Step counts its messages Skipped by reason and the active Enrollments whose
// send waits there now by cause (ADR 0178). Holding's default Integration lets one email out a day and
// its limiter holds no token left: the Hold demo's Contact waits at the email Step on the Provider limit, while
// Ethan, suppressed, is Skipped there by Send-eligibility and moves on.
func TestTheAutomationReportCountsEachStepsSkippedByReasonAndItsWaitingByCause(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()

	report, err := env.SiteActor(t, fixtures.HoldingOwnerEmail).SiteAutomationReportsGet(ctx, siteapi.SiteAutomationReportsGetParams{
		WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.HoldingID), AutomationID: idStr(fixtures.AutomationHoldingID),
	})
	require.NoError(t, err)

	// Nothing went out, and Holding has no Reporting currency: no Revenue per recipient.
	none := siteapi.RevenuePerRecipient{
		ReportingCurrency: siteapi.NilCurrencyCode{Null: true}, Amount: "0", Value: siteapi.NilFloat64{Null: true}, CreditClosesAt: siteapi.NilTimestamp{Null: true},
	}
	noOpens := siteapi.OpenCount{Confidence: siteapi.FigureConfidenceLow}
	figures := siteapi.AutomationStepFigures{
		StepID: siteapi.StepID(uuid.MustParse(holdingEmailStepID)), Skipped: 1,
		Figures: siteapi.AutomationChannelFigures{OneOf: siteapi.NewAutomationEmailFiguresAutomationChannelFiguresSum(siteapi.AutomationEmailFigures{
			Channel: siteapi.AutomationEmailFiguresChannelEmail, Opens: noOpens, MachineOpens: noOpens,
		})},
		SkippedByReason:     skippedBy(map[siteapi.SkippedReason]int32{siteapi.SkippedReasonSuppressed: 1}),
		WaitingByCause:      waitingFor(map[siteapi.DeferralCause]int32{siteapi.DeferralCauseProviderLimit: 1}),
		RevenuePerRecipient: none,
		// Holding's Results list is empty.
		WorkspaceResults: []siteapi.WorkspaceResultNamedFigure{},
	}
	assert.Equal(t, []siteapi.AutomationStepFigures{figures}, report.Steps)
	assert.Equal(t, []siteapi.AutomationVersionStepFigures{{
		Version: 1, StepID: figures.StepID, Figures: figures.Figures, Skipped: 1,
		SkippedByReason: figures.SkippedByReason, WaitingByCause: figures.WaitingByCause, RevenuePerRecipient: none,
		WorkspaceResults: figures.WorkspaceResults,
	}}, report.VersionSteps)
}

// holdingEmailStepID is the id of the email Step of AutomationHolding's version (fixtures/automation_versions.yml).
const holdingEmailStepID = "1c7f087b-436d-5b5a-b11e-da4433bba846"
