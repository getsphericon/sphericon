package jobs_test

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/riverqueue/river"
	"github.com/riverqueue/river/rivertype"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/outboundmessage"
	"github.com/getsphericon/sphericon/internal/domain/contacts/bindings"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contacts"
	"github.com/getsphericon/sphericon/internal/domain/sending/callbackinterpretation"
	"github.com/getsphericon/sphericon/internal/domain/sending/integrations"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

// A final delivery report can reach the hook before the send's transaction has recorded the text's
// id, and the Provider does not post it again (#1044): it is read again shortly instead of being lost.

// lateNotices are the deferred readings of delivery notices on the queue, oldest first.
func lateNotices(t *testing.T, env *testhelper.TestEnv) []callbackinterpretation.LateNoticeArgs {
	t.Helper()
	rows := env.JobRowsOf(t, callbackinterpretation.LateNoticeArgs{}.Kind())
	return lo.Map(rows, func(r *rivertype.JobRow, _ int) callbackinterpretation.LateNoticeArgs {
		var args callbackinterpretation.LateNoticeArgs
		require.NoError(t, json.Unmarshal(r.EncodedArgs, &args))
		return args
	})
}

// workLate reads the deferred notice again, as its job does.
func workLate(t *testing.T, env *testhelper.TestEnv, args callbackinterpretation.LateNoticeArgs) {
	t.Helper()
	w := jobs.NewLateNoticeWorker(env.Unscoped, callbackinterpretation.New(env.Bus, testhelper.Module[*integrations.Ingest](env), testhelper.Module[*outboundmessages.Module](env), bindings.NewChats(env.Bus, time.Now), testhelper.Module[*contacts.Module](env), time.Now))
	require.NoError(t, w.Work(t.Context(), &river.Job[callbackinterpretation.LateNoticeArgs]{Args: args}))
}

func TestADeliveryReportThatComesBeforeItsTextIsCommittedIsReadAgainLater(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	runID := int64(fixtures.AutomationRunJobsSMSHelloConfirmedID)
	queueStep(t, env, runID)
	runSteps(t, env)
	text := textOf(t, env, fixtures.ContactTexterConfirmedPhone)
	msg := env.Unscoped.OutboundMessage.Query().Where(outboundmessage.AutomationRunID(runID)).OnlyX(ctx)
	// test writes: the send's transaction not having recorded the SID yet when the report comes is the race
	// the late notice exists for, simulated against the report's handling.
	env.Unscoped.OutboundMessage.UpdateOneID(msg.ID).ClearProviderMessageID().ExecX(ctx)
	reportStatus(t, env, text, testhelper.TextDelivered)
	early := env.Unscoped.OutboundMessage.GetX(ctx, msg.ID)
	deferred := lateNotices(t, env)
	deferredSIDs := lo.Map(deferred, func(a callbackinterpretation.LateNoticeArgs, _ int) string { return a.Notice.MessageID })
	require.Equal(t, []string{text.ID}, deferredSIDs)
	// test writes: the send's transaction recording the SID after the report was deferred is the other half
	// of that race, and what the late notice finds when it runs again.
	env.Unscoped.OutboundMessage.UpdateOneID(msg.ID).SetProviderMessageID(text.ID).ExecX(ctx)

	workLate(t, env, deferred[0])

	assert.Nil(t, early.DeliveredAt, "nothing matched the report when it came")
	assert.Equal(t, 1, deferred[0].Attempt)
	assert.Equal(t, text.ID, deferred[0].Notice.MessageID)
	assert.Empty(t, deferred[0].Notice.Destination, "the job holds no number")
	settled := env.Unscoped.OutboundMessage.GetX(ctx, msg.ID)
	assert.NotNil(t, settled.DeliveredAt, "the report stamps the text once it is there")
	env.QueuedOne(t, systemevent.MessageDelivered, map[string]any{"contactId": fixtures.ContactTexterConfirmedID})
}

// A report that never finds its text (one sphericon did not send) is read again a bounded number of
// times, each reading queueing the next, the last queueing none.
func TestADeliveryReportOfNoTextIsReadAgainABoundedNumberOfTimes(t *testing.T) {
	env := testhelper.Setup(t)
	account := env.SMSSender(fixtures.IntegrationAcmeSmsID, fixtures.IntegrationAcmeSmsIngestKey)
	queueStep(t, env, fixtures.AutomationRunJobsSMSHelloConfirmedID)
	runSteps(t, env)
	stranger := textOf(t, env, fixtures.ContactTexterConfirmedPhone)
	stranger.ID = "SM00000000000000000000000000000000"
	reportStatus(t, env, stranger, testhelper.TextDelivered)
	atTheHook := lateNotices(t, env)
	hookSIDs := lo.Map(atTheHook, func(a callbackinterpretation.LateNoticeArgs, _ int) string { return a.Notice.MessageID })
	require.Equal(t, []string{stranger.ID}, hookSIDs)
	last := atTheHook[0]
	last.Attempt = len(callbackinterpretation.LateNoticeDelays)

	workLate(t, env, atTheHook[0])
	workLate(t, env, last)

	queued := lateNotices(t, env)
	attempts := lo.Map(queued, func(a callbackinterpretation.LateNoticeArgs, _ int) int { return a.Attempt })
	assert.Equal(t, []int{1, 2}, attempts, "the first reading again queues the second; the last queues none")
	env.QueuedOne(t, systemevent.MessageDelivered, map[string]any{"channel": "sms", "integrationId": testhelper.Key(account.ID)})
}
