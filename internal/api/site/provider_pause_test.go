package site_test

import (
	"context"
	"slices"
	"sync"
	"testing"
	"time"

	providerexec "github.com/getsphericon/integrations"
	v1 "github.com/getsphericon/integrations/gen/integration/v1"
	"github.com/getsphericon/integrations/integrationstest"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/scoped"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/broadcasts"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/jobrun"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/usecase/connectionchecking"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendstate"
)

// failingEmail is an email adapter whose service a test takes down.
type failingEmail struct {
	*integrationstest.Email

	mu sync.Mutex
	// answers is what the next sends are answered with, outcome by outcome, and then every send
	// with down's answer or, with down nil, accepted.
	answers []*v1.SendEmailResponse
	down    *v1.SendEmailResponse
	// calls and accepted are the recipients of the sends that reached the service, and of those it
	// took.
	calls, accepted []string
}

func (p *failingEmail) Provider() providerexec.Provider {
	provider := p.Email.Provider()
	provider.Email = p
	return provider
}

func (p *failingEmail) SendEmail(_ context.Context, req *v1.SendEmailRequest) (*v1.SendEmailResponse, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	to := req.GetEnvelopeTo()[0]
	p.calls = append(p.calls, to)
	if len(p.answers) != 0 {
		answer := p.answers[0]
		p.answers = p.answers[1:]
		return answer, nil
	}
	if p.down != nil {
		return p.down, nil
	}
	p.accepted = append(p.accepted, to)
	return &v1.SendEmailResponse{Result: &v1.SendResult{Outcome: v1.SendOutcome_SEND_OUTCOME_ACCEPTED}, MessageId: to}, nil
}

func (p *failingEmail) reached() (calls, accepted []string) {
	p.mu.Lock()
	defer p.mu.Unlock()
	return slices.Clone(p.calls), slices.Clone(p.accepted)
}

// sends is how many sends reached the service.
func (p *failingEmail) sends() int {
	calls, _ := p.reached()
	return len(calls)
}

// throngSchema is the use schema of the senders of Throng.
const throngSchema = `{"type":"object","required":["mailbox"],"x-identity":["mailbox"],"x-sender-name":"byline","properties":{"mailbox":{"type":"string"},"byline":{"type":"string"}}}`

// What a Provider's failures did to it is held in the server's memory, so this is one sequence: the
// outage, the test call after the pause and the recovery are what the rule is about.
func TestABroadcastSentDuringAnOutageIsDeliveredAfterIt(t *testing.T) {
	unreachable := &v1.SendEmailResponse{Result: &v1.SendResult{Outcome: v1.SendOutcome_SEND_OUTCOME_REFUSED, Diagnostic: v1.Diagnostic_DIAGNOSTIC_TRANSPORT_FAILURE}}
	adapter := &failingEmail{
		Email: integrationstest.NewEmail("fixture-healthy-email", throngSchema, false),
		// The first send's answer never comes, so whether it went is unknown.
		answers: []*v1.SendEmailResponse{{Result: &v1.SendResult{Outcome: v1.SendOutcome_SEND_OUTCOME_UNCONFIRMED}}},
		down:    unreachable,
	}
	clock := testhelper.NewClock(time.Now())
	env := testhelper.Setup(t, testhelper.WithEmbeddedProvider(adapter.Provider()), testhelper.WithClock(clock.Now), testhelper.WorkspaceMailThroughExecutor())
	mod := testhelper.Module[*outboundmessages.Module](env)
	deliver := func(err error) error {
		for range 50 {
			if err == nil {
				return nil
			}
			require.ErrorIs(t, err, testhelper.ErrBroadcastWaits)
			env.RunScheduledJobs(t, broadcasts.SendRecipientArgs{})
			err = env.DeliverQueuedBroadcastsThrough(t, mod)
		}
		return err
	}

	// Far more turns than a send has attempts, within one pause.
	// test writes: the send of a Broadcast during the outage is under test
	err := deliver(env.SendBroadcastThrough(t, mod, fixtures.BroadcastThrongNewsID))

	require.ErrorIs(t, err, testhelper.ErrBroadcastWaits)
	reached := adapter.sends()
	require.Equal(t, 5, reached, "the service is left alone after a series of failures")

	// A test call after the pause finds the service still down and pauses it again.
	clock.Advance(time.Minute)
	err = deliver(testhelper.ErrBroadcastWaits)
	require.ErrorIs(t, err, testhelper.ErrBroadcastWaits)
	reached = adapter.sends()
	require.Equal(t, 6, reached)

	adapter.mu.Lock()
	adapter.down = nil
	adapter.mu.Unlock()
	clock.Advance(10 * time.Minute)
	err = deliver(testhelper.ErrBroadcastWaits)
	require.NoError(t, err)

	sent, err := env.Unscoped.Broadcast.Get(t.Context(), fixtures.BroadcastThrongNewsID)
	require.NoError(t, err)
	assert.Equal(t, sendstate.Sent, sent.SendState)
	calls, accepted := adapter.reached()
	unknown := calls[0]
	readers := []string{
		"reader0@throng.test", "reader1@throng.test", "reader2@throng.test", "reader3@throng.test",
		"reader4@throng.test", "reader5@throng.test", "reader6@throng.test", "reader7@throng.test",
	}
	others := lo.Without(readers, unknown)
	assert.ElementsMatch(t, others, accepted, "every other message goes out once")
	again := lo.Count(calls, unknown)
	assert.Equal(t, 1, again, "the message whose outcome is unknown is not sent again")
}

// After a series of failures, which the server holds in memory, a check answers at once that the
// Provider is unavailable, and asks it nothing.
func TestAConnectionCheckDuringAPauseAnswersAtOnce(t *testing.T) {
	desk := newClosureDesk()
	env := newTideEnv(t, adapterExecution(t, desk.Provider(), "embedded"))
	owner := env.SiteActor(t, fixtures.TidewaterOwnerEmail)
	desk.down.Store(true)
	env.openPause(t, fixtures.ConnectionTidewaterHalfwayDeskID)
	reached := desk.checks.Load()
	params := siteapi.SiteConnectionsCheckParams{WorkspaceID: eid(fixtures.TidewaterID), ConnectionID: eid(fixtures.ConnectionTidewaterHalfwayDeskID)}

	report, err := owner.SiteConnectionsCheck(t.Context(), params)

	require.NoError(t, err)
	asked := desk.checks.Load()
	assert.Equal(t, reached, asked, "the service is not asked")
	assert.Equal(t, siteapi.NewOptConnectionCheckIssue(siteapi.ConnectionCheckIssueTemporarilyUnavailable), report.Issue)
	state := quotaRead(t, env.TestEnv, fixtures.ConnectionTidewaterHalfwayDeskID)
	assert.Nil(t, state.ProviderRefusedAt, "a service that is down refuses no account")
}

// openPause has the service of the Connection fail five checks, which is what opens a pause.
func (e *tideEnv) openPause(t *testing.T, connectionID int64) {
	t.Helper()
	for range 5 {
		// test writes: a state no row can hold, the pause that failed calls open is in the server's memory
		_, err := testhelper.Module[*connectionchecking.UseCase](e.TestEnv).Check(t.Context(), scoped.New(e.DB, fixtures.TidewaterID), connectionID)
		require.NoError(t, err)
	}
}

func TestAnImportWaitsOutAPauseWithoutFailing(t *testing.T) {
	for _, mode := range executionModes {
		t.Run(mode, func(t *testing.T) {
			desk := newClosureDesk()
			env := newTideEnv(t, adapterExecution(t, desk.Provider(), mode))
			desk.down.Store(true)
			env.openPause(t, fixtures.ConnectionTidewaterFailingDeskID)

			outcome := env.work(t.Context(), fixtures.ConnectionTidewaterFailingDeskID, "closures")

			env.assertPutOff(t, outcome, fixtures.ConnectionTidewaterFailingDeskID)
			assert.Empty(t, desk.reads, "no page is asked for during the pause")
		})
	}
}

// The window stays due, so the next sweep after the pause reads it.
func TestAReconciliationWaitsOutAPauseWithoutBackingOff(t *testing.T) {
	for _, mode := range executionModes {
		t.Run(mode, func(t *testing.T) {
			env, feed := newChangingFeedEnv(t, mode)
			feed.down.Store(true)
			env.openPause(t, fixtures.ConnectionTidewaterFeedID)
			before := env.streamRow(t, fixtures.ConnectionTidewaterFeedID, integrationstest.ChangingFeedPeople)

			outcome := env.work(t.Context(), fixtures.ConnectionTidewaterFeedID, integrationstest.ChangingFeedPeople)

			assert.Equal(t, jobrun.Outcome{}, outcome)
			env.assertStillDue(t, before)
			reads := feed.reads.Load()
			assert.Equal(t, int32(0), reads, "no page is asked for during the pause")
		})
	}
}

// assertStillDue fails unless the reconciliation was due before the job and is due as it was, with no failure
// counted.
func (e *tideEnv) assertStillDue(t *testing.T, before *ent.ConnectionImportStream) {
	t.Helper()
	assert.False(t, before.ReconcileAt.After(e.clock.Now()), "the window was due")
	after := e.streamRow(t, before.ConnectionID, before.StreamID)
	assert.Equal(t, before.ReconcileAt, after.ReconcileAt)
	assert.Equal(t, before.Reconciliation, after.Reconciliation)
	runs := e.runsOf(t, before.ConnectionID, before.StreamID)
	assert.Empty(t, runs)
}
