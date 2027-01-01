package site_test

import (
	"context"
	"sync/atomic"
	"testing"
	"time"

	providerexec "github.com/getsphericon/integrations"
	v1 "github.com/getsphericon/integrations/gen/integration/v1"
	"github.com/getsphericon/integrations/integrationstest"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/sending/connections"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/jobrun"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendstate"
)

// hangingEmail is an email adapter whose service takes a send and never answers.
type hangingEmail struct {
	*integrationstest.Email

	waiting atomic.Int32
	release chan struct{}
}

func (p *hangingEmail) Provider() providerexec.Provider {
	provider := p.Email.Provider()
	provider.Email = p
	return provider
}

func (p *hangingEmail) SendEmail(ctx context.Context, _ *v1.SendEmailRequest) (*v1.SendEmailResponse, error) {
	p.waiting.Add(1)
	defer p.waiting.Add(-1)
	select {
	case <-p.release:
	case <-ctx.Done():
	}
	return &v1.SendEmailResponse{Result: &v1.SendResult{Outcome: v1.SendOutcome_SEND_OUTCOME_UNCONFIRMED}}, nil
}

// Thirteen accounts, two calls at once each, ask for more than half of the fifty Broadcast workers, the
// share one Provider may hold. Each of their Broadcasts goes to eight readers: every send the full share
// turns away comes back in less than a second, ahead of the healthy one, so the healthy Broadcast waits
// for as long as the backlog takes to be tried, which is not what is under test (ADR 0351).
//
// The healthy one goes through the Workspace's default sender to one Contact, so it needs one place only.
// A longer Broadcast shares the workers with the hanging backlog, which a full share sends back about
// every poll (ADR 0351), and does not finish within this wait on every run.
//
// request sequence: the Broadcasts compete for the workers in the order they were sent.
func TestAHangingProviderLeavesWorkersForABroadcastThroughAnother(t *testing.T) {
	adapter := &hangingEmail{Email: integrationstest.NewEmail("fixture-hanging-email", throngSchema, false), release: make(chan struct{})}
	healthy := &failingEmail{Email: integrationstest.NewEmail("fixture-healthy-email", throngSchema, false)}
	env := testhelper.Setup(t, testhelper.Committed(), testhelper.WithEmbeddedProvider(adapter.Provider()),
		testhelper.WithEmbeddedProvider(healthy.Provider()), testhelper.WorkspaceMailThroughExecutor())
	thea := env.SiteActor(t, fixtures.ThrongOwnerEmail)
	send := func(id int64) {
		t.Helper()
		params := siteapi.SiteBroadcastsSendParams{WorkspaceID: eid(fixtures.ThrongID), BroadcastID: eid(id)}
		// test writes: the Sends compete for the workers, in the order the rule is about
		_, err := thea.SiteBroadcastsSend(t.Context(), &siteapi.RevisionInput{Revision: 1}, params)
		require.NoError(t, err)
	}
	env.StartBroadcastWorkers(t)
	t.Cleanup(func() { close(adapter.release) })
	for id := int64(fixtures.BroadcastThrongHanging0ID); id <= fixtures.BroadcastThrongHanging12ID; id++ {
		send(id)
	}
	require.Eventually(t, func() bool { return adapter.waiting.Load() >= 25 }, 10*time.Second, 20*time.Millisecond)

	send(fixtures.BroadcastThrongLoneID)

	// A call to the hanging Provider is given up after 15 seconds, which frees its worker.
	require.Eventually(t, func() bool {
		sent, err := env.Unscoped.Broadcast.Get(t.Context(), fixtures.BroadcastThrongLoneID)
		return err == nil && sent.SendState == sendstate.Sent
	}, 10*time.Second, 100*time.Millisecond, "the Broadcast is sent while the other Provider hangs")
	sends := healthy.sends()
	assert.Equal(t, 1, sends, "it is sent through the healthy Provider")
	held := adapter.waiting.Load()
	assert.Equal(t, int32(25), held, "the hanging Provider holds half of the fifty workers")
}

func TestAnImportOverTheShareWaitsAndCountsNoFailure(t *testing.T) {
	desk := newClosureDesk()
	env := newTideEnv(t, testhelper.WithEmbeddedProvider(desk.Provider()))
	env.OccupyProvider(t, integrationstest.SupportDeskProviderID, connections.StreamReadArgs{})

	outcome := env.work(t.Context(), fixtures.ConnectionTidewaterFailingDeskID, "closures")

	env.assertPutOff(t, outcome, fixtures.ConnectionTidewaterFailingDeskID)
	assert.Empty(t, desk.reads)
}

// A Member's start takes none of the share, which is that of the workers.
func TestAnImportStartsWhileTheShareIsTaken(t *testing.T) {
	env := newTideEnv(t, testhelper.WithEmbeddedProvider(newClosureDesk().Provider()))
	env.OccupyProvider(t, integrationstest.SupportDeskProviderID, connections.StreamReadArgs{})
	owner := env.SiteActor(t, fixtures.TidewaterOwnerEmail)

	started, err := owner.SiteStreamImportsStart(t.Context(), siteapi.SiteStreamImportsStartParams(closuresOf(fixtures.ConnectionTidewaterIdleDeskID)))

	require.NoError(t, err)
	assert.Equal(t, siteapi.StreamImportStateRunning, started.State)
}

// The window stays due, so the next sweep reads it: no pause of a failure is waited out.
func TestAReconciliationOverTheShareWaitsAndCountsNoFailure(t *testing.T) {
	env, feed := newChangingFeedEnv(t, "embedded")
	env.OccupyProvider(t, integrationstest.ChangingFeedID, connections.StreamReadArgs{})
	before := env.streamRow(t, fixtures.ConnectionTidewaterFeedID, integrationstest.ChangingFeedPeople)

	outcome := env.work(t.Context(), fixtures.ConnectionTidewaterFeedID, integrationstest.ChangingFeedPeople)

	assert.Equal(t, jobrun.Outcome{}, outcome)
	env.assertStillDue(t, before)
	reads := feed.reads.Load()
	assert.Equal(t, int32(0), reads)
}
