package site_test

import (
	"context"
	"fmt"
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

func TestAHangingProviderLeavesWorkersForABroadcastThroughAnother(t *testing.T) {
	const providerID, healthyID = "fixture-hanging-email", "fixture-healthy-email"
	const senderSchema = `{"type":"object","required":["mailbox"],"x-identity":["mailbox"],"x-sender-name":"byline","properties":{"mailbox":{"type":"string"},"byline":{"type":"string"}}}`
	ctx := t.Context()
	adapter := &hangingEmail{Email: integrationstest.NewEmail(providerID, senderSchema, false), release: make(chan struct{})}
	healthyAdapter := &failingEmail{Email: integrationstest.NewEmail(healthyID, senderSchema, false)}
	env := testhelper.Setup(t, testhelper.Committed(), testhelper.WithEmbeddedProvider(adapter.Provider()),
		testhelper.WithEmbeddedProvider(healthyAdapter.Provider()), testhelper.WorkspaceMailThroughExecutor())
	owner := env.SiteActor(t, fixtures.OwnerJohnEmail)
	send := func(id siteapi.EntityID) {
		t.Helper()
		// test writes: the Send of the Broadcasts whose delivery is under test.
		_, err := owner.SiteBroadcastsSend(ctx, &siteapi.RevisionInput{Revision: siteapi.Revision(env.BroadcastRevision(ctx, t, testhelper.Key(id)))},
			siteapi.SiteBroadcastsSendParams{WorkspaceID: acme(), BroadcastID: id})
		require.NoError(t, err)
	}

	connect := func(provider, mailbox string, isDefault bool) siteapi.EntityID {
		t.Helper()
		sender := firstSenderOf(provider, siteapi.IntegrationChannelEmail, siteapi.SiteSenderValues{"mailbox": mailbox, "byline": "News"})
		sender.Value.IsDefault = siteapi.NewOptBool(isDefault)
		// test writes: an account with its sender, which a Broadcast goes through.
		account, err := owner.SiteConnectionsCreate(ctx, &siteapi.SiteCreateConnectionInput{
			ProviderID: provider, Name: siteapi.Name(mailbox), Authorization: siteapi.ConnectionSettings{"key": mailbox}, Sender: sender,
		}, siteapi.SiteConnectionsCreateParams{WorkspaceID: acme()})
		require.NoError(t, err)
		return senderOfAccount(ctx, t, owner, acme(), account.ID).ID
	}

	draft := func(name string, sender siteapi.OptNilEntityID, segment int64) siteapi.EntityID {
		t.Helper()
		// test writes: a Broadcast through that sender.
		created, err := owner.SiteEmailBroadcastsCreate(ctx, &siteapi.SiteCreateEmailBroadcastInput{
			Name: siteapi.Name(name), IntegrationID: sender,
			Variants: testhelper.SiteEmailVariants(siteapi.EmailBroadcastVariantInput{
				Subject: siteapi.NewOptString("Hello"), Doc: testhelper.ParagraphDocument[[]siteapi.EmailBlock]("Hello"),
			}),
			SegmentID: siteapi.NewOptEntityID(testhelper.EID[siteapi.EntityID](segment)),
		}, siteapi.SiteEmailBroadcastsCreateParams{WorkspaceID: acme()})
		require.NoError(t, err)
		return created.ID
	}

	// Thirteen accounts, two calls at once each, ask for more than half of the fifty Broadcast workers,
	// the share one Provider may hold. Their
	// Segment is a small one, still several recipients for each worker: every send the full share turns
	// away comes back in less than a second, ahead of the healthy one, so the healthy Broadcast waits for
	// as long as the backlog takes to be tried, which is not what is under test (ADR 0351).
	hanging := make([]siteapi.EntityID, 13)
	for i := range hanging {
		mailbox := fmt.Sprintf("news%d@mail.acme.com", i)
		hanging[i] = draft(mailbox, siteapi.NewOptNilEntityID(connect(providerID, mailbox, false)), fixtures.SegmentProPlanID)
	}

	connect(healthyID, "healthy@mail.acme.com", true)
	// It goes through the Workspace's default sender, the healthy account's, to one Contact, so it
	// needs one place only. A longer Broadcast shares the workers with the hanging backlog, which a
	// full share sends back about every poll (ADR 0351), and does not finish within this wait on
	// every run.
	healthy := draft("healthy", siteapi.OptNilEntityID{}, fixtures.SegmentNewsletterReadersID)

	env.StartBroadcastWorkers(t)
	t.Cleanup(func() { close(adapter.release) })
	for _, id := range hanging {
		send(id)
	}
	require.Eventually(t, func() bool { return adapter.waiting.Load() >= 25 }, 10*time.Second, 20*time.Millisecond)

	send(healthy)

	// A call to the hanging Provider is given up after 15 seconds, which frees its worker.
	require.Eventually(t, func() bool {
		sent, err := owner.SiteEmailBroadcastsGet(ctx, siteapi.SiteEmailBroadcastsGetParams{WorkspaceID: acme(), BroadcastID: healthy})
		return err == nil && sent.SendState == siteapi.BroadcastSendStateSent
	}, 10*time.Second, 100*time.Millisecond, "the Broadcast is sent while the other Provider hangs")
	assert.Equal(t, 1, healthyAdapter.sends(), "it is sent through the healthy Provider")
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
