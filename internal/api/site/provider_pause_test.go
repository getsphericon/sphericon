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

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/broadcasts"
	"github.com/getsphericon/sphericon/internal/domain/sending/connections"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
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

func TestABroadcastSentDuringAnOutageIsDeliveredAfterIt(t *testing.T) {
	const providerID = "fixture-failing-email"
	const senderSchema = `{"type":"object","required":["mailbox"],"x-identity":["mailbox"],"x-sender-name":"byline","properties":{"mailbox":{"type":"string"},"byline":{"type":"string"}}}`
	ctx := t.Context()
	unreachable := &v1.SendEmailResponse{Result: &v1.SendResult{Outcome: v1.SendOutcome_SEND_OUTCOME_REFUSED, Diagnostic: v1.Diagnostic_DIAGNOSTIC_TRANSPORT_FAILURE}}
	adapter := &failingEmail{
		Email: integrationstest.NewEmail(providerID, senderSchema, false),
		// The first send's answer never comes, so whether it went is unknown.
		answers: []*v1.SendEmailResponse{{Result: &v1.SendResult{Outcome: v1.SendOutcome_SEND_OUTCOME_UNCONFIRMED}}},
		down:    unreachable,
	}
	clock := testhelper.NewClock(time.Now())
	env := testhelper.Setup(t, testhelper.WithEmbeddedProvider(adapter.Provider()), testhelper.WithClock(clock.Now), testhelper.WorkspaceMailThroughExecutor())
	owner := env.SiteActor(t, fixtures.OwnerJohnEmail)
	input := firstSenderOf(providerID, siteapi.IntegrationChannelEmail, siteapi.SiteSenderValues{"mailbox": "news@mail.acme.com", "byline": "News"})
	input.Value.IsDefault = siteapi.NewOptBool(true)
	// test writes: the account and default sender the Broadcast goes through.
	_, err := owner.SiteConnectionsCreate(ctx, &siteapi.SiteCreateConnectionInput{
		ProviderID: providerID, Name: "News", Authorization: siteapi.ConnectionSettings{"key": "secret"}, Sender: input,
	}, siteapi.SiteConnectionsCreateParams{WorkspaceID: acme()})
	require.NoError(t, err)

	mod := testhelper.Module[*outboundmessages.Module](env)
	broadcast := siteapi.SiteEmailBroadcastsGetParams{WorkspaceID: acme(), BroadcastID: testhelper.EID[siteapi.EntityID](fixtures.BroadcastScheduledID)}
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
	// test writes: the send of a Broadcast during the outage is under test.
	err = deliver(env.SendBroadcastThrough(t, mod, fixtures.BroadcastScheduledID))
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

	sent, err := owner.SiteEmailBroadcastsGet(ctx, broadcast)
	require.NoError(t, err)
	assert.Equal(t, siteapi.BroadcastSendStateSent, sent.SendState)
	calls, accepted := adapter.reached()
	recipients := lo.Uniq(calls)
	unknown := calls[0]
	others := lo.Without(recipients, unknown)
	require.NotEmpty(t, others)
	assert.ElementsMatch(t, others, accepted, "every other message goes out once")
	again := lo.Count(calls, unknown)
	assert.Equal(t, 1, again, "the message whose outcome is unknown is not sent again")
}

func TestAConnectionCheckDuringAPauseAnswersAtOnce(t *testing.T) {
	d := setupDeskImport(t, "embedded")
	d.desk.down.Store(true)
	check := func() *siteapi.ConnectionCheck {
		t.Helper()
		report, err := d.owner.SiteConnectionsCheck(t.Context(), siteapi.SiteConnectionsCheckParams{WorkspaceID: d.workspace, ConnectionID: d.connection})
		require.NoError(t, err)
		return report
	}
	for range 5 {
		check()
	}
	reached := d.desk.checks.Load()
	report := check()
	assert.Equal(t, reached, d.desk.checks.Load(), "the service is not asked")
	assert.Equal(t, siteapi.NewOptConnectionCheckIssue(siteapi.ConnectionCheckIssueTemporarilyUnavailable), report.Issue)
	account, err := d.owner.SiteConnectionsGet(t.Context(), siteapi.SiteConnectionsGetParams{WorkspaceID: d.workspace, ConnectionID: d.connection})
	require.NoError(t, err)
	assert.True(t, account.Standing.RefusedAt.Null, "a service that is down refuses no account")
}

func TestAnImportWaitsOutAPauseWithoutFailing(t *testing.T) {
	inBothModes(t, func(t *testing.T, d *deskImport) {
		t.Helper()
		ctx := t.Context()
		d.desk.betweenPages = func() error { return context.DeadlineExceeded }
		_, err := d.start(ctx, d.owner)
		require.NoError(t, err)
		d.desk.down.Store(true)
		d.work(t)
		// Far more tries than a run may fail, within one pause.
		for range 20 {
			d.env.RunScheduledJobs(t, connections.StreamReadArgs{})
			d.work(t)
		}
		waiting := d.read(t, d.owner)
		assert.Equal(t, siteapi.StreamImportStateRunning, waiting.State)

		d.desk.betweenPages = nil
		d.desk.down.Store(false)
		for range 3 {
			d.clock.Advance(10 * time.Minute)
			d.env.RunScheduledJobs(t, connections.StreamReadArgs{})
			d.work(t)
		}
		done := d.read(t, d.owner)
		assert.Equal(t, siteapi.StreamImportStateComplete, done.State)
	})
}

func TestAReconciliationWaitsOutAPauseWithoutBackingOff(t *testing.T) {
	inBothStoreModes(t, func(t *testing.T, r *reconciledStore) {
		t.Helper()
		r.changed("a", 5*time.Minute)
		r.store.Down.Store(true)
		for range 5 {
			_, err := r.owner.SiteConnectionsCheck(t.Context(), siteapi.SiteConnectionsCheckParams{WorkspaceID: r.workspace, ConnectionID: r.account})
			require.NoError(t, err)
		}
		for range 10 {
			r.clock.Advance(time.Second)
			r.tick(t)
			r.spread(t)
		}
		assert.Empty(t, r.store.Taken(), "no page is asked for during the pause")

		r.store.Down.Store(false)
		r.clock.Advance(30 * time.Second)
		r.tick(t)
		r.spread(t)
		r.assertOrders(t, 1)
	})
}
