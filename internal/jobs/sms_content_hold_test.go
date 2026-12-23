package jobs_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"testing"

	integrationv1 "github.com/getsphericon/integrations/gen/integration/v1"
	"github.com/riverqueue/river"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/broadcast"
	externalapi "github.com/getsphericon/sphericon/gen/external"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/broadcasts"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// contentRefused is the report of a text the carrier filtered for its content.
var contentRefused = testhelper.TextUndelivered(integrationv1.FailureKind_FAILURE_KIND_CONTENT, "30007")

type contentHoldRun struct {
	t                        *testing.T
	env                      *testhelper.TestEnv
	account                  testhelper.SMSSender
	owner                    *siteapi.Client
	broadcastID, firstTextID int
}

func newContentHoldRun(t *testing.T, broadcastID, firstTextID, immediate, refused, sent int) *contentHoldRun {
	t.Helper()
	env := testhelper.Setup(t)
	r := &contentHoldRun{
		t: t, env: env, account: env.SMSSender(fixtures.IntegrationSmsContentHoldID, fixtures.IntegrationSmsContentHoldIngestKey), owner: env.SiteActor(t, fixtures.SmsContentHoldOwnerLenaEmail),
		broadcastID: broadcastID, firstTextID: firstTextID,
	}
	// The immediate refusal is final. Replays and an unrelated code do not add a refusal.
	env.SMS.RefuseNext(integrationv1.FailureKind_FAILURE_KIND_CONTENT, 30007)
	err := r.send(immediate)
	require.NoError(t, err)
	err = r.send(immediate)
	require.NoError(t, err)
	for i := range refused - 1 {
		r.report(i, contentRefused)
	}
	r.report(0, contentRefused)
	r.report(0, testhelper.TextUndelivered(integrationv1.FailureKind_FAILURE_KIND_DEAD_NUMBER, "30005"))
	r.report(refused, testhelper.TextUndelivered(integrationv1.FailureKind_FAILURE_KIND_AMBIGUOUS, "30003"))
	got := r.read()
	assert.EqualValues(t, sent, got.Stats.SentCount)
	assert.EqualValues(t, refused, got.Stats.ContentRefusedCount)
	assert.EqualValues(t, refused, got.Stats.UndeliveredCount)
	assert.EqualValues(t, 1, got.Stats.FailedCount)
	assert.EqualValues(t, 2, got.Stats.PendingCount)
	assert.Equal(t, siteapi.BroadcastSendStateSending, got.SendState)
	return r
}

func (r *contentHoldRun) ids() (workspaceID, broadcastID siteapi.EntityID) {
	return testhelper.EID[siteapi.EntityID](fixtures.SmsContentHoldID), testhelper.EID[siteapi.EntityID](int64(r.broadcastID))
}

func (r *contentHoldRun) read() *siteapi.SiteSMSBroadcastResource {
	r.t.Helper()
	ws, id := r.ids()
	got, err := r.owner.SiteSMSBroadcastsGet(r.t.Context(), siteapi.SiteSMSBroadcastsGetParams{WorkspaceID: ws, BroadcastID: id})
	require.NoError(r.t, err)
	return got
}

func (r *contentHoldRun) send(recipient int) error {
	work := jobs.NewSendRecipientWorker(r.env.Unscoped, testhelper.Module[*broadcasts.Delivery](r.env))
	return work.Work(r.t.Context(), job(jobs.SendRecipientArgs{
		WorkspaceID: fixtures.SmsContentHoldID, BroadcastID: int64(r.broadcastID), RecipientID: int64(recipient),
	}))
}

func (r *contentHoldRun) report(offset int, reported testhelper.TextReport) {
	r.t.Helper()
	text := acceptedText(r.account, r.firstTextID+offset, fmt.Sprintf("+1202555%d", 1000+offset))
	reportStatus(r.t, r.env, text, reported)
}

func (r *contentHoldRun) texted() []string {
	return lo.Map(r.env.SMS.Texts(), func(msg testhelper.Text, _ int) string { return msg.To })
}

func TestSMSContentHoldRequiresBothThresholds(t *testing.T) {
	for _, scenario := range []struct {
		name                                         string
		broadcastID, firstTextID, immediate, pending int
		refused, sent                                int
	}{
		{"9 of 100", fixtures.BroadcastSmsContentHoldBelowCountID, fixtures.OutboundSmsContentHoldBelowCountFirstID, fixtures.BroadcastRecipientSmsContentHoldBelowCountImmediateID, fixtures.BroadcastRecipientSmsContentHoldBelowCountWaitingID, 9, 100},
		{"10 of 201", fixtures.BroadcastSmsContentHoldBelowShareID, fixtures.OutboundSmsContentHoldBelowShareFirstID, fixtures.BroadcastRecipientSmsContentHoldBelowShareImmediateID, fixtures.BroadcastRecipientSmsContentHoldBelowShareWaitingID, 10, 201},
	} {
		t.Run(scenario.name, func(t *testing.T) {
			r := newContentHoldRun(t, scenario.broadcastID, scenario.firstTextID, scenario.immediate, scenario.refused, scenario.sent)
			got := r.read()
			require.True(t, got.HoldReason.Null)
			err := r.send(scenario.pending)
			require.NoError(t, err)
			texted := r.texted()
			assert.Equal(t, []string{fixtures.ContactSmsContentHoldBeaPhone}, texted)
		})
	}
}

func newExactContentHoldRun(t *testing.T) *contentHoldRun {
	t.Helper()
	return newContentHoldRun(t, fixtures.BroadcastSmsContentHoldExactShareID, fixtures.OutboundSmsContentHoldExactShareFirstID, fixtures.BroadcastRecipientSmsContentHoldExactShareImmediateID, 10, 200)
}

func TestTenOfTwoHundredAreHeldAndContinueWakesOnlyPendingRecipients(t *testing.T) {
	r := newExactContentHoldRun(t)
	got := r.read()
	assert.Equal(t, siteapi.HoldReasonContentRefused, got.HoldReason.Value)
	assert.True(t, got.ContentHeldAt.IsSet())
	var snoozed *river.JobSnoozeError
	err := r.send(fixtures.BroadcastRecipientSmsContentHoldExactShareWaitingID)
	require.ErrorAs(t, err, &snoozed)
	texted := r.texted()
	assert.Empty(t, texted)

	ws, id := r.ids()
	attention, err := r.owner.SiteAttentionGet(t.Context(), siteapi.SiteAttentionGetParams{WorkspaceID: ws})
	require.NoError(t, err)
	item, ok := testhelper.AttentionItemAbout(attention.Items, siteapi.AttentionKindBroadcastHeld, fixtures.BroadcastSmsContentHoldExactShareID)
	require.True(t, ok)
	assert.Equal(t, siteapi.HoldReasonContentRefused, item.HoldReason.Value)
	assert.Equal(t, siteapi.AttentionContentRefusals{Refused: 10, Sent: 200, Left: 2}, item.ContentRefusals.Value)
	assert.Equal(t, got.ContentHeldAt.Value, item.Since.Value)

	params := siteapi.SiteBroadcastsContinueParams{WorkspaceID: ws, BroadcastID: id}
	// test writes: a stale Continue must leave the Broadcast held.
	_, err = r.owner.SiteBroadcastsContinue(t.Context(), &siteapi.RevisionInput{Revision: got.Revision - 1}, params)
	testhelper.SiteRefusal(t, err, http.StatusConflict)
	// test writes: Continue lifts the Hold and wakes the pending Recipients.
	_, err = r.owner.SiteBroadcastsContinue(t.Context(), &siteapi.RevisionInput{Revision: got.Revision}, params)
	require.NoError(t, err)
	r.report(11, contentRefused)
	got = r.read()
	assert.True(t, got.HoldReason.Null, "a later content refusal cannot reinstate the hold")

	r.env.PerformEnqueuedJobs(t, testhelper.EditionJobs...)
	audit, err := r.owner.SiteAuditList(t.Context(), siteapi.SiteAuditListParams{WorkspaceID: ws})
	require.NoError(t, err)
	entry, ok := lo.Find(audit.Items, func(entry siteapi.AuditEntryResource) bool {
		diff, err := json.Marshal(entry.Diff.Value)
		require.NoError(t, err)
		return string(entry.Action) == "broadcast.update" && strings.Contains(string(diff), "content_accepted_at")
	})
	require.True(t, ok)
	assert.Equal(t, "Lena", entry.Actor.Name.Value)

	out := testhelper.Module[*outboundmessages.Module](r.env)
	r.env.PlanQueuedBroadcastsThrough(t, out)
	err = r.env.DeliverQueuedBroadcastsThrough(t, out)
	require.NoError(t, err)
	texted = r.texted()
	assert.ElementsMatch(t, []string{fixtures.ContactSmsContentHoldBeaPhone, fixtures.ContactSmsContentHoldCydPhone}, texted)
	got = r.read()
	assert.Equal(t, siteapi.BroadcastSendStateSent, got.SendState)
	assert.EqualValues(t, 202, got.Stats.SentCount)
	assert.EqualValues(t, 1, got.Stats.FailedCount, "Continue does not retry the failed text")
}

func TestTheExternalAPIReadsTheContentHoldAndCancelsItsBroadcast(t *testing.T) {
	r := newExactContentHoldRun(t)
	token := r.env.ScopedBearerFor(t, fixtures.SmsContentHoldID, apitokens.ScopeBroadcastsRead, apitokens.ScopeBroadcastsWrite)
	client := r.env.ExternalWithToken(t, token)
	id := testhelper.EID[externalapi.EntityID](fixtures.BroadcastSmsContentHoldExactShareID)
	reported, err := client.SMSBroadcastsReport(t.Context(), externalapi.SMSBroadcastsReportParams{BroadcastID: id})
	require.NoError(t, err)
	assert.Equal(t, externalapi.HoldReasonContentRefused, reported.HoldReason.Value)

	// test writes: Cancel ends the held Broadcast and leaves its pending Recipients unsent.
	cancelled, err := client.SMSBroadcastsCancel(t.Context(), externalapi.SMSBroadcastsCancelParams{BroadcastID: id})
	require.NoError(t, err)
	assert.EqualValues(t, 2, cancelled.Response.Unsent.Value)
	r.report(11, contentRefused)
	err = r.send(fixtures.BroadcastRecipientSmsContentHoldExactShareWaitingID)
	require.NoError(t, err)
	got := r.read()
	assert.True(t, got.HoldReason.Null)
	assert.Equal(t, siteapi.BroadcastSendStateCancelled, got.SendState)
	texted := r.texted()
	assert.Empty(t, texted)
}

func TestConcurrentDeliveryReportsCanTogetherTriggerTheContentHold(t *testing.T) {
	env := testhelper.Setup(t, testhelper.Committed())
	account := env.SMSSender(fixtures.IntegrationSmsContentHoldID, fixtures.IntegrationSmsContentHoldIngestKey)
	ctx := t.Context()
	id := int64(fixtures.BroadcastSmsContentHoldExactShareID)
	text := func(offset int) testhelper.Text {
		return acceptedText(account, fixtures.OutboundSmsContentHoldExactShareFirstID+offset, fmt.Sprintf("+1202555%d", 1000+offset))
	}
	for i := range 8 {
		reportStatus(t, env, text(i), contentRefused)
	}

	release := env.HoldOpen(t, env.DB.Scoped(fixtures.SmsContentHoldID), func(ts *ent.Scoped, _ events.Publisher) error {
		_, err := ts.Broadcast().Query().Where(broadcast.ID(id)).ForUpdate().OnlyID(ctx)
		return err
	})
	report := func(offset int) testhelper.Writer {
		return testhelper.Writer{Name: fmt.Sprintf("report %d", offset), Run: func() error {
			answer := env.ReportText(t, text(offset), contentRefused)
			if answer.Code != http.StatusOK {
				return fmt.Errorf("the report returned %d: %s", answer.Code, answer.Body)
			}
			return nil
		}}
	}
	results := env.QueueBehind(t, release, report(8), report(9))
	require.NoError(t, results["report 8"])
	require.NoError(t, results["report 9"])

	owner := env.SiteActor(t, fixtures.SmsContentHoldOwnerLenaEmail)
	got, err := owner.SiteSMSBroadcastsGet(ctx, siteapi.SiteSMSBroadcastsGetParams{
		WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.SmsContentHoldID),
		BroadcastID: testhelper.EID[siteapi.EntityID](id),
	})
	require.NoError(t, err)
	assert.Equal(t, siteapi.HoldReasonContentRefused, got.HoldReason.Value)
	assert.EqualValues(t, 10, got.Stats.ContentRefusedCount)
	assert.EqualValues(t, 3, got.Stats.PendingCount)
}
