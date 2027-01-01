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
	d := setupDeskImport(t, "embedded")
	free := d.env.OccupyProvider(t, integrationstest.SupportDeskProviderID, connections.StreamReadArgs{})
	_, err := d.start(t.Context(), d.owner)
	require.NoError(t, err, "a Member's start takes none of the share")

	// More tries than a run has failures to spend.
	for range 10 {
		d.work(t)
		d.env.RunScheduledJobs(t, connections.StreamReadArgs{})
	}
	waiting := d.read(t, d.owner)
	assert.Equal(t, siteapi.StreamImportStateRunning, waiting.State)

	free()
	d.work(t)
	done := d.read(t, d.owner)
	assert.Equal(t, siteapi.StreamImportStateComplete, done.State)
	d.assertRecordedOnce(t)
}

func TestAReconciliationOverTheShareWaitsAndCountsNoFailure(t *testing.T) {
	f := setupFeed(t, "embedded", time.Hour)
	people := f.stream(integrationstest.ChangingFeedPeople)
	f.importAll(t, integrationstest.ChangingFeedPeople)
	f.changed(&v1.Customer{ExternalId: "person-1", Email: feedCustomer}, -50*time.Minute)
	before := syncRuns(t, f.owner, people)

	free := f.env.OccupyProvider(t, integrationstest.ChangingFeedID, connections.StreamReadArgs{})
	for range 3 {
		f.later(t, time.Hour)
	}
	waiting := syncRuns(t, f.owner, people)
	assert.Equal(t, before, waiting)

	free()
	// The window stayed due, so the next sweep reads it: no pause of a failure is waited out.
	f.later(t, time.Second)
	f.assertContact(t, feedCustomer)
	read := syncRuns(t, f.owner, people)
	assert.Equal(t, reconciliationRun(siteapi.SyncRunStateSucceeded, siteapi.StreamImportProgress{Created: 1}), ranOf(read)[0])
}
