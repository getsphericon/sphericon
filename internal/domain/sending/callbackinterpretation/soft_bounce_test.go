package callbackinterpretation_test

import (
	"strconv"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	entsuppression "github.com/getsphericon/sphericon/ent/suppression"
	externalapi "github.com/getsphericon/sphericon/gen/external"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/contacts/suppressions"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/domain/sending/callbackinterpretation"
	"github.com/getsphericon/sphericon/internal/domain/sending/inbound"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/inboundadapter"
)

const day = 24 * time.Hour

type bounceRun struct {
	env         *testhelper.TestEnv
	clock       *testhelper.Clock
	scope       *ent.Scoped
	integration *ent.Integration
	module      *callbackinterpretation.Module
	address     string
	source      inboundadapter.Adapter
	// workspaceID and domain are the Workspace the run reports in and the Sending domain its notices name.
	workspaceID int64
	domain      string
}

func newBounceRun(t *testing.T, address string, opts ...testhelper.Option) *bounceRun {
	t.Helper()
	clock := testhelper.NewClock(time.Now())
	env := testhelper.Setup(t, append(opts, testhelper.WithClock(clock.Now))...)
	clock.Set(env.FixturesNow())
	scope := env.DB.Scoped(fixtures.AcmeID)
	row, err := scope.Integration().Get(t.Context(), fixtures.IntegrationAcmeSesID)
	require.NoError(t, err)
	return &bounceRun{env: env, clock: clock, scope: scope, integration: row, module: testhelper.Module[*callbackinterpretation.Module](env), address: address, source: inboundadapter.SES, workspaceID: fixtures.AcmeID, domain: "news.acme.com"}
}

func (r *bounceRun) report(t *testing.T, id string, kind inbound.Kind, code, providerID string) error {
	t.Helper()
	notice := inbound.DeliveryNotice{ID: id, Channel: "email", Destination: r.address, Kind: kind, StatusCode: code, MessageID: providerID}
	// test writes: the test checks how interpreting this notice changes the bounce run.
	return r.module.Interpret(t.Context(), r.scope, callbackinterpretation.InterpretInput{Integration: r.integration, Adapter: r.source, Result: inbound.Result{Notices: []inbound.DeliveryNotice{notice}}})
}

func (r *bounceRun) mailbox(t *testing.T, id string) {
	t.Helper()
	err := r.report(t, id, inbound.Bounce, "4.2.2", "")
	require.NoError(t, err)
}

func (r *bounceRun) entry(t *testing.T) *siteapi.SiteSuppressionResource {
	t.Helper()
	page, err := r.env.SiteActor(t, fixtures.OwnerJohnEmail).SiteSuppressionsList(t.Context(), siteapi.SiteSuppressionsListParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID)})
	require.NoError(t, err)
	for i := range page.Items {
		if page.Items[i].Destination == r.address {
			return &page.Items[i]
		}
	}
	return nil
}

func TestMailboxFullRunSkipsTransactionalMailToAnAddressWithoutAContact(t *testing.T) {
	r := newBounceRun(t, "unknown-mailbox@example.com")
	start := r.clock.Now()
	for i := range 5 {
		r.clock.Set(start.Add(time.Duration(i) * day))
		r.mailbox(t, strconv.Itoa(i))
	}
	before := r.entry(t)
	require.Nil(t, before)
	r.clock.Set(start.Add(7 * day))
	r.mailbox(t, "sixth")
	entry := r.entry(t)
	require.NotNil(t, entry)
	require.Equal(t, "soft_bounce_run", string(entry.Reason))
	// test writes: the transactional send is the operation under test: the run of soft bounces must skip it
	result, err := testhelper.Module[*outboundmessages.Module](r.env).SendTransactional(t.Context(), r.scope, outboundmessages.TransactionalRequest{TemplateID: fixtures.TemplateWithVariablesID, Destination: r.address})
	require.NoError(t, err)
	require.Equal(t, outboundmessages.TransactionalSuppressed, result.Status)
	// test writes: the suppression create is the operation under test: its answer must be the existing suppression
	existingAnswer, err := r.env.ExternalScoped(t, apitokens.ScopeSuppressionsWrite).SuppressionsCreate(t.Context(), &externalapi.CreateSuppressionInput{Destination: r.address}, externalapi.SuppressionsCreateParams{})
	require.NoError(t, err)
	existing := existingAnswer.Response
	require.Equal(t, "soft_bounce_run", string(existing.Reason))
}

func TestOnlyRecipientBouncesFromASourceReportingDeliveryCount(t *testing.T) {
	for _, tc := range []struct {
		name, code    string
		source        inboundadapter.Adapter
		integrationID int64
	}{
		{"blocked", "4.7.1", inboundadapter.Postmark, fixtures.IntegrationAcmePostmarkID},
		{"message too large", "4.3.4", inboundadapter.SES, fixtures.IntegrationAcmeSesID},
		{"no code", "", inboundadapter.SES, fixtures.IntegrationAcmeSesID},
		{"no delivery reports", "4.2.2", inboundadapter.Generic, fixtures.IntegrationAcmeGenericAID},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := newBounceRun(t, "filtered-run@example.com")
			r.source = tc.source
			row, err := r.scope.Integration().Get(t.Context(), tc.integrationID)
			require.NoError(t, err)
			r.integration = row
			start := r.clock.Now()
			for i := range 5 {
				r.clock.Set(start.Add(time.Duration(i) * 2 * day))
				bounced := r.report(t, strconv.Itoa(i), inbound.Bounce, tc.code, "")
				require.NoError(t, bounced)
			}
			entry := r.entry(t)
			require.Nil(t, entry)
		})
	}
}

func TestLateDeliveryBreaksTheRunInSendingOrderAndNeverLiftsTheEntry(t *testing.T) {
	r := newBounceRun(t, fixtures.ContactAliceEmail)
	message := r.env.Unscoped.OutboundMessage.GetX(t.Context(), fixtures.OutboundMessageSesAliceID)
	sent := *message.SentAt
	// Two reports precede the linked send, two follow it. Its late delivery leaves
	// just those two, even though all four were received before the delivery.
	for i, d := range []int{-10, -9, 1, 2} {
		r.clock.Set(sent.Add(time.Duration(d) * day))
		r.mailbox(t, strconv.Itoa(i))
	}
	r.clock.Set(sent.Add(9 * day))
	delivered := r.report(t, "late-delivery", inbound.Delivery, "", *message.ProviderMessageID)
	require.NoError(t, delivered)
	r.mailbox(t, "third")
	r.mailbox(t, "fourth")
	r.mailbox(t, "fourth")
	before := r.entry(t)
	require.Nil(t, before, "a retry is still only the fourth bounce")
	r.mailbox(t, "fifth")
	suppressed := r.entry(t)
	require.NotNil(t, suppressed)
	redelivered := r.report(t, "later-delivery", inbound.Delivery, "", "")
	require.NoError(t, redelivered)
	after := r.entry(t)
	require.NotNil(t, after)
}

func TestALiftStartsTheRunAfterItsOwnTime(t *testing.T) {
	r := newBounceRun(t, fixtures.ContactAliceEmail)
	msg := r.env.Unscoped.OutboundMessage.GetX(t.Context(), fixtures.OutboundMessageSesAliceID)
	r.clock.Set(msg.SentAt.Add(day))
	for i := range 5 {
		r.clock.Advance(2 * day)
		r.mailbox(t, "original-"+strconv.Itoa(i))
	}
	entry := r.entry(t)
	require.NotNil(t, entry)
	owner := r.env.SiteActor(t, fixtures.OwnerJohnEmail)
	// test writes: the lift of the suppression is the operation under test: the run starts after its own time
	require.NoError(t, owner.SiteSuppressionsDelete(t.Context(), siteapi.SiteSuppressionsDeleteParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID), ID: entry.ID}))
	r.clock.Advance(day)
	bounced := r.report(t, "late-bounce", inbound.Bounce, "4.1.1", *msg.ProviderMessageID)
	require.NoError(t, bounced)
	for i := range 4 {
		r.mailbox(t, "new-"+strconv.Itoa(i))
		r.clock.Advance(2 * day)
	}
	before := r.entry(t)
	require.Nil(t, before)
	r.mailbox(t, "new-fifth")
	after := r.entry(t)
	require.NotNil(t, after)
}

func TestConcurrentMailboxReportsCrossTheThresholdTogether(t *testing.T) {
	r := newBounceRun(t, "concurrent-run@example.com", testhelper.Committed())
	for i := range 3 {
		r.mailbox(t, strconv.Itoa(i))
	}
	r.clock.Advance(7 * day)
	writer := func(name, id string) testhelper.Writer {
		return testhelper.Writer{Name: name, Run: func() error { return r.report(t, id, inbound.Bounce, "4.2.2", "") }}
	}
	results := r.env.QueueBehindKey(t, suppressions.EmailLockKey(r.scope, r.address), writer("fourth", "fourth"), writer("fifth", "fifth"), writer("retry", "fifth"))
	for _, err := range results {
		require.NoError(t, err)
	}
	entry := r.entry(t)
	require.NotNil(t, entry)
	require.Equal(t, "soft_bounce_run", string(entry.Reason))
}

func TestALiftSerializesWithConcurrentBouncesForTheDestination(t *testing.T) {
	r := newBounceRun(t, "racing-lift@example.com", testhelper.Committed())
	for i := range 5 {
		r.mailbox(t, strconv.Itoa(i))
		r.clock.Advance(2 * day)
	}
	entry := r.entry(t)
	require.NotNil(t, entry)
	registry := testhelper.Module[*suppressions.Module](r.env)
	results := r.env.QueueBehindKey(t, suppressions.EmailLockKey(r.scope, r.address),
		// test writes: the lift is the write under test: it must serialize with the concurrent bounces
		testhelper.Writer{Name: "lift", Run: func() error { return registry.Remove(t.Context(), r.scope, testhelper.Key(entry.ID)) }},
		testhelper.Writer{Name: "bounce", Run: func() error { return r.report(t, "after-lift", inbound.Bounce, "4.2.2", "") }},
	)
	require.NoError(t, results["lift"])
	require.NoError(t, results["bounce"])
	after := r.entry(t)
	require.Nil(t, after)
}

// newDeclaredRun is a run of the Complaint rate's kind in Declared, over its generic-adapter Integration id,
// whose source declares the report kinds the row holds.
func newDeclaredRun(t *testing.T, address string, id int64) *bounceRun {
	t.Helper()
	r := newRateRun(t, address)
	r.workspaceID = fixtures.DeclaredID
	r.domain = fixtures.SendingDomainDeclaredDomain
	r.scope = r.env.DB.Scoped(fixtures.DeclaredID)
	r.source = inboundadapter.Generic
	row, err := r.scope.Integration().Get(t.Context(), id)
	require.NoError(t, err)
	r.integration = row
	return r
}

// suppressed is whether the run's address is suppressed in its Workspace.
func (r *bounceRun) suppressed(t *testing.T) bool {
	t.Helper()
	exists, err := r.env.Unscoped.Suppression.Query().
		Where(entsuppression.WorkspaceID(r.workspaceID), entsuppression.Destination(r.address)).Exist(t.Context())
	require.NoError(t, err)
	return exists
}
