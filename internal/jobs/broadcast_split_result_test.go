package jobs_test

import (
	"encoding/json"
	"fmt"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/broadcastrecipient"
	"github.com/getsphericon/sphericon/ent/outboundmessage"
	externalapi "github.com/getsphericon/sphericon/gen/external"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// The Results of a Split test by Variant (ADR 0404). Each Variant of Duet's Testing was sent to 14
// Recipients of the test share, all tracked.

const callBooked = "Call Booked"

// duetResults adds the Results "Trial started" and "Call booked", in that order, to Duet's list.
func (r *splitRun) duetResults() (trials, calls siteapi.EntityID) {
	r.t.Helper()
	trials = addResultFor(r.t, r.env, fixtures.DuetOwnerEmail, fixtures.DuetID, "Trial started", trialStarted)
	calls = addResultFor(r.t, r.env, fixtures.DuetOwnerEmail, fixtures.DuetID, "Call booked", callBooked)
	recount(r.t, r.env)
	return trials, calls
}

// after records the Event of the Contact the message was sent to, a minute after the clock's now,
// and works the credit it asks for.
func (r *splitRun) after(messageID int64, action string) {
	r.t.Helper()
	msg := r.env.Unscoped.OutboundMessage.GetX(r.t.Context(), messageID)
	r.clock.Set(r.clock.Now().Add(time.Minute))
	// test writes: the Event whose credit the callers assert
	publishIn(r.t.Context(), r.t, r.env, &events.CollectedEvent{
		WorkspaceID: fixtures.DuetID, ContactID: lo.FromPtr(msg.ContactID), SubjectID: fmt.Sprintf("reader-%d", messageID),
		Action: action, OccurredAt: r.clock.Now(),
	})
	r.env.PerformEnqueuedJobs(r.t, jobs.ResultCreditEventArgs{})
}

// variantFiguresOf are the figures of the Variants A and B as the report of the Split test shows
// them.
func (r *splitRun) variantFiguresOf() (a, b siteapi.BroadcastVariantFigures) {
	r.t.Helper()
	variants := r.report().Stats.Variants
	ids := lo.Map(variants, func(v siteapi.BroadcastVariantFigures, _ int) siteapi.EntityID { return v.VariantID })
	require.Equal(r.t, []siteapi.EntityID{
		testhelper.EID[siteapi.EntityID](fixtures.BroadcastVariantDuetTestingAID),
		testhelper.EID[siteapi.EntityID](fixtures.BroadcastVariantDuetTestingBID),
	}, ids)
	return variants[0], variants[1]
}

// An Event after a click on a message of one Variant counts for that Variant and no other, three
// after one click as three Events of one message, on the frontend, the external API and MCP alike.
// While the list is empty the report shows nothing of Results.
func TestAResultAfterAClickCountsForTheVariantOfTheClickedMessage(t *testing.T) {
	r := duetTest(t, fixtures.BroadcastDuetTestingID)
	emptyA, emptyB := r.variantFiguresOf()
	trials, calls := r.duetResults()
	a := r.messagesOf(fixtures.BroadcastVariantDuetTestingAID)[0]
	b := r.messagesOf(fixtures.BroadcastVariantDuetTestingBID)[0]
	r.click([]int64{a, b})

	r.after(a, trialStarted)
	r.after(a, trialStarted)
	r.after(a, trialStarted)
	r.after(b, callBooked)

	gotA, gotB := r.variantFiguresOf()
	assert.Empty(t, emptyA.Results)
	assert.Empty(t, emptyB.Results)
	assert.Equal(t, []siteapi.EntityID{trials, calls}, lo.Map(gotA.Results, func(f siteapi.WorkspaceResultNamedFigure, _ int) siteapi.EntityID { return f.ResultID }))
	assert.Equal(t, []int32{3, 0}, resultCounts(gotA.Results))
	assert.Equal(t, []int32{0, 1}, resultCounts(gotB.Results))
	assert.InDeltaSlice(t, []float32{1. / 14, 0}, resultRates(gotA.Results), 1e-6)
	assert.InDeltaSlice(t, []float32{0, 1. / 14}, resultRates(gotB.Results), 1e-6)

	token := r.env.ScopedBearerFor(t, fixtures.DuetID, apitokens.ScopeBroadcastsRead, apitokens.ScopeBroadcastsWrite)
	report, err := r.env.ExternalWithToken(t, token).EmailBroadcastsReport(t.Context(), externalapi.EmailBroadcastsReportParams{
		BroadcastID: testhelper.EID[externalapi.EntityID](r.broadcast),
	})
	require.NoError(t, err)
	called, err := r.env.MCPClient(t, token).CallTool(t.Context(), &mcp.CallToolParams{
		Name: "email_broadcasts_report", Arguments: map[string]any{"broadcastId": testhelper.EID[externalapi.EntityID](r.broadcast)},
	})
	require.NoError(t, err)
	require.False(t, called.IsError, "%v", called.Content)
	want, err := json.Marshal([][]siteapi.WorkspaceResultNamedFigure{gotA.Results, gotB.Results})
	require.NoError(t, err)
	external, err := json.Marshal(lo.Map(report.Variants, func(v externalapi.BroadcastVariantFigures, _ int) []externalapi.WorkspaceResultNamedFigure {
		return v.Results
	}))
	require.NoError(t, err)
	text, ok := called.Content[0].(*mcp.TextContent)
	require.True(t, ok)
	var answered struct {
		Variants []struct {
			Results json.RawMessage `json:"results"`
		} `json:"variants"`
	}
	require.NoError(t, json.Unmarshal([]byte(text.Text), &answered))
	overMCP, err := json.Marshal(lo.Map(answered.Variants, func(v struct {
		Results json.RawMessage `json:"results"`
	}, _ int) json.RawMessage {
		return v.Results
	}))
	require.NoError(t, err)
	assert.JSONEq(t, string(want), string(external))
	assert.JSONEq(t, string(want), string(overMCP))
}

// A Variant's Results are counted over the messages its other figures are, the rest's included once
// the Winner went to them, and they go on moving after the test ended: the Winner and the verdict do
// not.
func TestAResultAfterTheTestsEndMovesItsVariantAndNotTheWinner(t *testing.T) {
	r := duetTest(t, fixtures.BroadcastDuetTestingID)
	r.duetResults()
	bs := r.messagesOf(fixtures.BroadcastVariantDuetTestingBID)
	r.click(bs[:2])
	r.after(bs[0], trialStarted)
	r.endWindow()
	ended := r.report()

	rest := r.env.Unscoped.OutboundMessage.Query().
		Where(outboundmessage.HasBroadcastRecipientWith(
			broadcastrecipient.VariantID(fixtures.BroadcastVariantDuetTestingBID), broadcastrecipient.InTest(false))).
		Order(outboundmessage.ByID()).IDsX(t.Context())
	require.NotEmpty(t, rest)
	r.click(rest[:1])
	r.after(rest[0], trialStarted)
	r.after(bs[1], callBooked)

	after := r.report()
	a, b := r.variantFiguresOf()
	assert.Equal(t, []int32{0, 0}, resultCounts(a.Results))
	assert.Equal(t, []int32{2, 1}, resultCounts(b.Results))
	assert.EqualValues(t, 26, b.SentCount, "14 of the test share and the 12 of the rest")
	assert.InDeltaSlice(t, []float32{2. / 26, 1. / 26}, resultRates(b.Results), 1e-6)
	assert.Equal(t, verdict(siteapi.WinnerVerdictNoSignificantWinner), ended.WinnerVerdict)
	assert.Equal(t, ended.WinnerVariantID, after.WinnerVariantID)
	assert.Equal(t, ended.WinnerVerdict, after.WinnerVerdict)
}

// An untracked message is in neither part of its Variant's rate. A refusal of tracking takes the
// person's message out of both and their Events out of the count; a Workspace default turned to no
// tracking keeps the count and leaves no tracked message for a rate.
func TestAnUntrackedMessageIsInNeitherPartOfAVariantsRate(t *testing.T) {
	r := duetTest(t, fixtures.BroadcastDuetTestingID)
	r.duetResults()
	as := r.messagesOf(fixtures.BroadcastVariantDuetTestingAID)
	r.click(as[:2])
	r.after(as[0], trialStarted)
	r.after(as[1], trialStarted)
	before, _ := r.variantFiguresOf()
	refuser := r.env.Unscoped.OutboundMessage.GetX(t.Context(), as[0])

	// test writes: the refusal of tracking is what makes the message untracked
	_, err := testhelper.RecordSiteTracking(t.Context(), r.site, siteapi.EngagementTrackingStateDenied, &siteapi.SiteRecordEngagementTrackingInput{
		Channel: siteapi.EngagementTrackingChannelEmail, Destination: refuser.Destination,
	}, duet, testhelper.EID[siteapi.EntityID](lo.FromPtr(refuser.ContactID)))
	require.NoError(t, err)
	r.env.PerformEnqueuedJobs(t, jobs.TrackingWithdrawalArgs{})
	refused, _ := r.variantFiguresOf()
	// test writes: the default turned to no tracking is the write whose reach-back is asserted
	r.env.TurnTrackingDefaultOff(t, fixtures.DuetOwnerEmail, fixtures.DuetID)
	off, _ := r.variantFiguresOf()

	assert.Equal(t, []int32{2, 0}, resultCounts(before.Results))
	assert.InDeltaSlice(t, []float32{2. / 14, 0}, resultRates(before.Results), 1e-6)
	assert.Equal(t, []int32{1, 0}, resultCounts(refused.Results))
	assert.InDeltaSlice(t, []float32{1. / 13, 0}, resultRates(refused.Results), 1e-6)
	assert.Equal(t, []int32{1, 0}, resultCounts(off.Results))
	assert.InDeltaSlice(t, []float32{0, 0}, resultRates(off.Results), 1e-6)
}
